// SPDX-FileCopyrightText: 2026 The Pion community <https://pion.ly>
// SPDX-License-Identifier: MIT

//nolint:varnamelen,nlreturn
package udp

import (
	"net"
	"testing"

	libnetip "github.com/pion/transport/v5/internal/third_party/gitlab.com/CoiaPrant/lib/net/netip"
)

func BenchmarkListenerGetConn(b *testing.B) {
	l := new(listener)
	l.acceptCh = make(chan *Conn, 1)
	l.connections.connectionManager = newConnectionManagerUnspecified()

	laddr := libnetip.AddrInterface{}
	localAddr := &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 12345}
	remoteAddr := &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 54321}

	_, ok := l.getConn(laddr, localAddr, remoteAddr)
	if ok {
		b.Fatal("unexpected found")
	}

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		if _, ok := l.getConn(laddr, localAddr, remoteAddr); !ok {
			b.Fatal("unexpected miss")
		}
	}
}
