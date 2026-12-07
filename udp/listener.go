// SPDX-FileCopyrightText: 2026 The Pion community <https://pion.ly>
// SPDX-License-Identifier: MIT

//nolint:varnamelen,nlreturn
package udp

import (
	"errors"
	"net"
	"runtime"
	"sync"
	"sync/atomic"

	"github.com/pion/transport/v5/deadline"
	"github.com/pion/transport/v5/internal/third_party/gitlab.com/CoiaPrant/lib/net/netip"
	"github.com/pion/transport/v5/internal/third_party/gitlab.com/CoiaPrant/lib/net/reuseaddr"
	libsync "github.com/pion/transport/v5/internal/third_party/gitlab.com/CoiaPrant/lib/sync"
)

var _ net.Listener = (*listener)(nil)

// Typed errors.
var (
	ErrClosedListener = errors.New("udp: listener closed")
)

type listener struct {
	config listenConfig
	conn   *net.UDPConn

	acceptCh    chan *Conn
	connections connectionManagerImpl

	port    uint16
	closed  atomic.Bool
	readErr error

	activeCall *libsync.Quit
	activeConn sync.WaitGroup
}

// Accept waits for and returns the next connection to the listener.
func (l *listener) Accept() (net.Conn, error) {
	if l.closed.Load() {
		return nil, ErrClosedListener
	}

	if !l.activeCall.Add(1) {
		return nil, ErrClosedListener
	}
	defer l.activeCall.Done()

	select {
	case <-l.activeCall.Signal():
		return nil, ErrClosedListener
	case c, ok := <-l.acceptCh:
		if !ok {
			return nil, l.readErr
		}
		return c, nil
	}
}

// Close closes the listener.
// Any blocked Accept operations will be unblocked and return errors.
func (l *listener) Close() error {
	l.closed.Store(true)

	// Ensure that no other caller accesses c.acceptCh, and wait for any in-progress calls to finish.
	if !l.activeCall.Wait() {
		return ErrClosedListener
	}

closeUnaccepted:
	for {
		select {
		case c, ok := <-l.acceptCh:
			if !ok {
				break closeUnaccepted
			}

			_ = c.Close()
		default:
			break closeUnaccepted
		}
	}

	// No new connection will be inserted into the map
	if l.connections.Count() == 0 {
		return l.conn.Close()
	}

	go l.close()
	return nil
}

func (l *listener) close() {
	l.activeConn.Wait()
	_ = l.conn.Close()
}

// Addr returns the listener's network address.
func (l *listener) Addr() net.Addr {
	return l.conn.LocalAddr()
}

// Conn returns the underlying *net.UDPConn of the listener.
func (l *listener) Conn() *net.UDPConn {
	return l.conn
}

func (l *listener) dispatch(remoteAddr *net.UDPAddr, data *[]byte) {
	conn, loaded := l.getConn(netip.AddrInterface{}, nil, remoteAddr)
	if conn == nil {
		free(data)
		return
	}

	if loaded {
		conn.dispatch(data)
		return
	}

	l.setupConn(conn, data)
}

func (l *listener) dispatchUnspecified(laddr netip.AddrInterface, remoteAddr *net.UDPAddr, data *[]byte) {
	if !isUnicast(laddr.Addr()) {
		free(data)
		return
	}

	localAddr := reuseaddr.ResolveUDPAddr(laddr, l.port)
	conn, loaded := l.getConn(laddr, localAddr, remoteAddr)
	if conn == nil {
		free(data)
		return
	}

	if loaded {
		conn.dispatch(data)
		return
	}

	l.setupConn(conn, data)
}

func (l *listener) setupConn(conn *Conn, data *[]byte) {
	if !l.activeCall.Add(1) {
		free(data)
		_ = conn.Close()
		return
	}
	defer l.activeCall.Done()

	if l.config.AcceptFilter != nil && !l.config.AcceptFilter(*data) {
		free(data)
		_ = conn.Close()
		return
	}

	conn.accepted = true
	conn.incoming <- data

	l.activeConn.Add(1)
	l.acceptCh <- conn
}

func (l *listener) newConn(ifindex uint32, localAddr, remoteAddr *net.UDPAddr) *Conn {
	conn := &Conn{
		listener:        l,
		ifindex:         ifindex,
		localAddr:       localAddr,
		remoteAddr:      remoteAddr,
		incoming:        make(chan *[]byte, l.config.Queue),
		doneCh:          make(chan struct{}),
		readDeadline:    deadline.New(),
		writeDeadline:   deadline.New(),
		sessionDeadline: deadline.New(),
	}

	// Stop pending timers so closed sessions do not retain deadline resources
	// until their deadlines expire.
	runtime.AddCleanup(conn, freeDeadline, conn.readDeadline)
	runtime.AddCleanup(conn, freeDeadline, conn.writeDeadline)
	runtime.AddCleanup(conn, freeDeadline, conn.sessionDeadline)

	return conn
}

func (l *listener) getConn(laddr netip.AddrInterface, localAddr, remoteAddr *net.UDPAddr) (*Conn, bool) {
	conn, loaded := l.connections.Load(laddr, remoteAddr)
	if loaded {
		return conn, true
	}

	return l.connections.LoadOrCompute(laddr, remoteAddr, func() (*Conn, bool) {
		if l.closed.Load() {
			return nil, true
		}

		if len(l.acceptCh) >= cap(l.acceptCh) {
			return nil, true
		}

		conn := l.newConn(laddr.IfIndex(), localAddr, remoteAddr)
		if localAddr != nil {
			conn.cmsg = acquireControlMessage(laddr)
		}
		return conn, false
	})
}

func (l *listener) removeConn(conn *Conn) {
	if conn.accepted {
		l.activeConn.Done()
	}

	if conn.localAddr == nil {
		l.connections.Delete(netip.AddrInterface{}, conn.remoteAddr)
		return
	}

	ip, _ := netip.AddrFromSlice(conn.localAddr.IP)
	laddr := netip.AddrInterfaceFrom(ip, conn.ifindex)
	l.connections.Delete(laddr, conn.remoteAddr)
}
