// SPDX-FileCopyrightText: 2026 The Pion community <https://pion.ly>
// SPDX-License-Identifier: MIT

//nolint:varnamelen,nlreturn
package udp

import (
	"io"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"github.com/pion/transport/v5/deadline"
	liberrors "github.com/pion/transport/v5/internal/third_party/gitlab.com/CoiaPrant/lib/net/errors"
	"github.com/pion/transport/v5/packetio"
)

var (
	_ net.Conn    = (*Conn)(nil)
	_ io.WriterTo = (*Conn)(nil)
)

// Typed errors for UDP connections.
var errTimeout = &netError{packetio.ErrTimeout, true, true}

type Conn struct {
	mutex sync.RWMutex

	listener *listener

	ifindex    uint32
	localAddr  *net.UDPAddr
	remoteAddr *net.UDPAddr

	cmsg *[]byte

	incoming chan *[]byte
	doneCh   chan struct{}

	accepted        bool
	closed          atomic.Bool
	readDeadline    *deadline.Deadline
	writeDeadline   *deadline.Deadline
	sessionDeadline *deadline.Deadline
}

func (c *Conn) dispatch(data *[]byte) {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	select {
	case <-c.doneCh:
		free(data)
		return
	default:
	}

	select {
	case c.incoming <- data:
	default:
		free(data)
		return
	}
}

func (c *Conn) refreshSessionDeadline() {
	if c.listener.config.Timeout <= 0 {
		return
	}

	c.sessionDeadline.Set(time.Now().Add(c.listener.config.Timeout))
}

func (c *Conn) Read(p []byte) (int, error) {
	if c.closed.Load() {
		return 0, io.EOF
	}

	if c.readDeadline.Err() != nil {
		return 0, errTimeout
	}

	c.refreshSessionDeadline()
	select {
	case <-c.doneCh:
		return 0, io.EOF
	case <-c.readDeadline.Done():
		return 0, errTimeout
	case <-c.sessionDeadline.Done():
		return 0, errTimeout
	case data := <-c.incoming:
		defer free(data)

		return copy(p, *data), nil
	}
}

func writeRetry(w io.Writer, data []byte) (int, error) {
retry:
	n, err := w.Write(data)
	if liberrors.WriteRetryable(err) {
		goto retry
	}

	return n, err
}

func writeData(w io.Writer, data *[]byte) (int, error) {
	defer free(data)

	return writeRetry(w, *data)
}

func (c *Conn) WriteTo(w io.Writer) (int64, error) {
	var written int64
	for {
		if c.closed.Load() {
			return written, net.ErrClosed
		}

		if c.readDeadline.Err() != nil {
			return written, errTimeout
		}

		c.refreshSessionDeadline()
		select {
		case <-c.doneCh:
			return written, nil
		case <-c.readDeadline.Done():
			return written, errTimeout
		case <-c.sessionDeadline.Done():
			return written, errTimeout
		case data := <-c.incoming:
			n, err := writeData(w, data)
			written += int64(n)
			if err != nil {
				return written, err
			}
		}
	}
}

// Write implements net.Conn.Write.
//
// It writes p to the underlying UDP connection and returns the result
// verbatim, matching *net.UDPConn semantics: transient errors such as
// ENOBUFS or WSAEMSGSIZE are surfaced to the caller rather than retried
// here. Callers that want to absorb them can use
// liberrors.WriteRetryable / WriteIgnoreable.
func (c *Conn) Write(p []byte) (n int, err error) {
	if c.closed.Load() {
		return 0, net.ErrClosed
	}

	if c.writeDeadline.Err() != nil {
		return 0, errTimeout
	}

	select {
	case <-c.doneCh:
		return 0, net.ErrClosed
	case <-c.writeDeadline.Done():
		return 0, errTimeout
	default:
		c.refreshSessionDeadline()

		if c.cmsg != nil {
			n, _, err = c.listener.conn.WriteMsgUDP(p, *c.cmsg, c.remoteAddr)
			return n, err
		}
		return c.listener.conn.WriteTo(p, c.remoteAddr)
	}
}

func (c *Conn) clearDeadline() {
	c.readDeadline.Set(time.Time{})
	c.writeDeadline.Set(time.Time{})
	c.sessionDeadline.Set(time.Time{})
}

func (c *Conn) Close() error {
	if c.closed.Swap(true) {
		return net.ErrClosed
	}

	c.listener.removeConn(c)

	c.mutex.Lock()
	defer c.mutex.Unlock()

	close(c.doneCh)

Loop:
	for {
		select {
		case data := <-c.incoming:
			free(data)
		default:
			break Loop
		}
	}

	c.clearDeadline()
	return nil
}

// LocalAddr implements net.Conn.LocalAddr.
func (c *Conn) LocalAddr() net.Addr {
	if c.localAddr != nil {
		return c.localAddr
	}

	return c.listener.conn.LocalAddr()
}

// RemoteAddr implements net.Conn.RemoteAddr.
func (c *Conn) RemoteAddr() net.Addr {
	return c.remoteAddr
}

// Addr returns the actual source address of the UDP datagram.
func (c *Conn) Addr() net.Addr {
	return c.remoteAddr
}

// SetDeadline implements net.Conn.SetDeadline.
func (c *Conn) SetDeadline(t time.Time) error {
	_ = c.SetReadDeadline(t)
	_ = c.SetWriteDeadline(t)
	return nil
}

// SetReadDeadline implements net.Conn.SetDeadline.
func (c *Conn) SetReadDeadline(t time.Time) error {
	c.readDeadline.Set(t)
	// Read deadline of underlying connection should not be changed
	// since the connection can be shared.
	return nil
}

// SetWriteDeadline implements net.Conn.SetDeadline.
func (c *Conn) SetWriteDeadline(t time.Time) error {
	c.writeDeadline.Set(t)
	// Write deadline of underlying connection should not be changed
	// since the connection can be shared.
	return nil
}
