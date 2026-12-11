// SPDX-FileCopyrightText: 2026 The Pion community <https://pion.ly>
// SPDX-License-Identifier: MIT

//nolint:cyclop,forcetypeassert,godox,gosec,gochecknoglobals,nlreturn
package udp

import (
	"net"
	"time"

	"github.com/pion/transport/v5/internal/third_party/gitlab.com/CoiaPrant/lib/net/sockopt"
	libsync "github.com/pion/transport/v5/internal/third_party/gitlab.com/CoiaPrant/lib/sync"
)

const (
	defaultMTU           = 8192
	defaultListenBacklog = 128 // same as Linux default
	defaultQueue         = 4096
)

var defaultListenConfig = &ListenConfig{}

type listenConfig struct {
	// MTU defines the maximum length of the udp payload.
	// Default: 8192
	// Suggested: 1472 (maximum udp payload for generic MTU 1500)
	MTU int

	// Queue defines the maximum length of the queue of pending
	// packets.
	// Default: 4096
	Queue int

	// Timeout sets the session timeout of the peer connection.
	Timeout time.Duration

	// BatchSize indicates the maximum number of packets to be read in one batch, a batch size equal to 1 means
	// disable read batch.
	BatchSize int

	// AcceptFilter determines whether the new conn should be made for
	// the incoming packet. If not set, any packet creates new conn.
	AcceptFilter func([]byte) bool
}

// BatchIOConfig indicates config to batch read/write packets,
// it will use ReadBatch/WriteBatch to improve throughput for UDP.
type BatchIOConfig struct {
	Enable bool

	// ReadBatchSize indicates the maximum number of packets to be read in one batch, a batch size less than 2 means
	// disable read batch.
	ReadBatchSize int

	// Deprecated: Unused
	//
	// WriteBatchSize indicates the maximum number of packets to be written in one batch
	//
	// TODO: remove in future.
	WriteBatchSize int

	// Deprecated: Unused
	//
	// WriteBatchInterval indicates the maximum interval to wait before writing packets in one batch
	// small interval will reduce latency/jitter, but increase the io count.
	//
	// TODO: remove in future.
	WriteBatchInterval time.Duration
}

// ListenConfig stores options for listening to an address.
type ListenConfig struct {
	// AcceptFilter determines whether the new conn should be made for
	// the incoming packet. If not set, any packet creates new conn.
	AcceptFilter func([]byte) bool

	// MTU defines the maximum length of the udp payload.
	// Default: 8192
	// Suggested: 1472 (maximum udp payload for generic MTU 1500)
	MTU int

	// Backlog defines the maximum length of the queue of pending
	// connections. It is equivalent of the backlog argument of
	// POSIX listen function.
	// If a connection request arrives when the queue is full,
	// the request will be silently discarded, unlike TCP.
	// Set zero to use default value 128 which is same as Linux default.
	Backlog int

	// Queue defines the maximum length of the queue of pending
	// packets.
	// Default: 4096
	Queue int

	// Timeout sets the session timeout of the peer connection.
	Timeout time.Duration

	// ReadBufferSize sets the size of the operating system's
	// receive buffer associated with the listener.
	ReadBufferSize int

	// WriteBufferSize sets the size of the operating system's
	// send buffer associated with the connection.
	WriteBufferSize int

	Batch BatchIOConfig
}

func listenUDP(network string, laddr *net.UDPAddr) (*net.UDPAddr, *net.UDPConn, error) {
	conn, err := net.ListenUDP(network, laddr)
	if err != nil {
		return nil, nil, err
	}

	rawConn, err := conn.SyscallConn()
	if err != nil {
		_ = conn.Close()
		return nil, nil, err
	}

	localAddr := conn.LocalAddr().(*net.UDPAddr)
	err = sockopt.ListenControl(localAddr.Network(), localAddr.String(), rawConn)
	if err != nil {
		_ = conn.Close()
		return nil, nil, err
	}

	if !localAddr.IP.IsUnspecified() {
		return localAddr, conn, nil
	}

	err = setupControlMessage(rawConn)
	if err != nil {
		_ = conn.Close()
		return nil, nil, err
	}

	return localAddr, conn, nil
}

// Listen creates a new listener based on the ListenConfig.
func (lc *ListenConfig) Listen(network string, laddr *net.UDPAddr) (net.Listener, error) {
	localAddr, conn, err := listenUDP(network, laddr)
	if err != nil {
		return nil, err
	}

	if lc.ReadBufferSize > 0 {
		_ = conn.SetReadBuffer(lc.ReadBufferSize)
	}
	if lc.WriteBufferSize > 0 {
		_ = conn.SetWriteBuffer(lc.WriteBufferSize)
	}

	config := listenConfig{
		MTU:          defaultMTU,
		Queue:        defaultQueue,
		Timeout:      lc.Timeout,
		AcceptFilter: lc.AcceptFilter,
	}
	if lc.MTU > 0 {
		config.MTU = lc.MTU
	}
	if lc.Queue > 0 {
		config.Queue = lc.Queue
	}
	if lc.Batch.Enable {
		config.BatchSize = lc.Batch.ReadBatchSize
	}

	backlog := defaultListenBacklog
	if lc.Backlog > 0 {
		backlog = lc.Backlog
	}

	listener := &listener{
		config:     config,
		conn:       conn,
		acceptCh:   make(chan *Conn, backlog),
		activeCall: libsync.NewQuit(),
	}

	if !localAddr.IP.IsUnspecified() || !supportsControlMessage {
		listener.connections.connectionManager = newConnectionManager()
		go listener.readLoop()
		return listener, nil
	}

	listener.port = uint16(localAddr.Port) // dynamic port
	listener.connections.connectionManager = newConnectionManagerUnspecified()
	go listener.readLoopUnspecified()
	return listener, nil
}

// Listen creates a new listener using default ListenConfig.
func Listen(network string, laddr *net.UDPAddr) (net.Listener, error) {
	return defaultListenConfig.Listen(network, laddr)
}
