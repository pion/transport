// SPDX-FileCopyrightText: 2026 The Pion community <https://pion.ly>
// SPDX-License-Identifier: MIT

//nolint:varnamelen,nlreturn,gochecknoglobals
package udp

import (
	"net"
	"net/netip"
	"sync/atomic"
	"time"
	"weak"

	"github.com/pion/transport/v5/internal/third_party/github.com/puzpuzpuz/xsync/v4"
	libnetip "github.com/pion/transport/v5/internal/third_party/gitlab.com/CoiaPrant/lib/net/netip"
)

var (
	initialized         atomic.Bool
	cacheControlMessage = xsync.NewMap[libnetip.AddrInterface, weak.Pointer[[]byte]]()
	cacheUDPAddr        = xsync.NewMap[netip.AddrPort, weak.Pointer[net.UDPAddr]]()
)

func lazyinit() {
	if initialized.Swap(true) {
		return
	}

	go cacheCleanup()
}

func cacheCleanup() {
	for range time.Tick(10 * time.Minute) {
		cacheControlMessage.DeleteMatching(func(_ libnetip.AddrInterface, v weak.Pointer[[]byte]) (bool, bool) {
			return v.Value() == nil, false
		})
		cacheUDPAddr.DeleteMatching(func(_ netip.AddrPort, v weak.Pointer[net.UDPAddr]) (bool, bool) {
			return v.Value() == nil, false
		})
	}
}

func resolveUDPAddr(addr netip.AddrPort) (ret *net.UDPAddr) {
	lazyinit()

	v, _ := cacheUDPAddr.Load(addr)
	if ret = v.Value(); ret != nil {
		return
	}

	cacheUDPAddr.Compute(addr, func(v weak.Pointer[net.UDPAddr], _ bool) (weak.Pointer[net.UDPAddr], xsync.ComputeOp) {
		if ret = v.Value(); ret != nil {
			return v, xsync.CancelOp
		}

		ret = net.UDPAddrFromAddrPort(addr)
		return weak.Make(ret), xsync.UpdateOp
	})
	return
}

func acquireControlMessage(laddr libnetip.AddrInterface) (ret *[]byte) {
	lazyinit()

	v, _ := cacheControlMessage.Load(laddr)
	if ret = v.Value(); ret != nil {
		return
	}

	cacheControlMessage.Compute(laddr, func(v weak.Pointer[[]byte], _ bool) (weak.Pointer[[]byte], xsync.ComputeOp) {
		if ret = v.Value(); ret != nil {
			return v, xsync.CancelOp
		}

		ret = buildControlMessage(laddr)
		return weak.Make(ret), xsync.UpdateOp
	})
	return
}
