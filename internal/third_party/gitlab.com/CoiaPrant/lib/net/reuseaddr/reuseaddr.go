package reuseaddr

import (
	"net"
	"sync/atomic"
	"time"
	"weak"

	"github.com/pion/transport/v5/internal/third_party/github.com/puzpuzpuz/xsync/v4"
	"github.com/pion/transport/v5/internal/third_party/gitlab.com/CoiaPrant/lib/net/netip"
	"github.com/pion/transport/v5/internal/third_party/gitlab.com/CoiaPrant/lib/net/zone"
)

var (
	initialized  atomic.Bool
	cacheTCPAddr = xsync.NewMap[netip.AddrInterfacePort, weak.Pointer[net.TCPAddr]]()
	cacheUDPAddr = xsync.NewMap[netip.AddrInterfacePort, weak.Pointer[net.UDPAddr]]()
	cacheIPAddr  = xsync.NewMap[netip.AddrInterface, weak.Pointer[net.IPAddr]]()
)

func lazyinit() {
	if initialized.Swap(true) {
		return
	}
	go cacheCleanup()
}

func cacheCleanup() {
	for range time.Tick(10 * time.Minute) {
		cacheTCPAddr.DeleteMatching(func(_ netip.AddrInterfacePort, v weak.Pointer[net.TCPAddr]) (bool, bool) {
			return v.Value() == nil, false
		})
		cacheUDPAddr.DeleteMatching(func(_ netip.AddrInterfacePort, v weak.Pointer[net.UDPAddr]) (bool, bool) {
			return v.Value() == nil, false
		})
		cacheIPAddr.DeleteMatching(func(_ netip.AddrInterface, v weak.Pointer[net.IPAddr]) (bool, bool) {
			return v.Value() == nil, false
		})
	}
}

func ResolveTCPAddr(laddr netip.AddrInterface, port uint16) (ret *net.TCPAddr) {
	lazyinit()
	key := netip.AddrInterfacePortFrom(laddr, port)

	v, _ := cacheTCPAddr.Load(key)
	if ret = v.Value(); ret != nil {
		return ret
	}

	cacheTCPAddr.Compute(key, func(v weak.Pointer[net.TCPAddr], _ bool) (weak.Pointer[net.TCPAddr], xsync.ComputeOp) {
		if ret = v.Value(); ret != nil {
			return v, xsync.CancelOp
		}

		ret = &net.TCPAddr{
			IP:   net.IP(laddr.Addr().AsSlice()),
			Port: int(port),
		}
		if laddr.Addr().Is6() && laddr.Addr().IsLinkLocalUnicast() {
			ret.Zone = zone.Name(int(laddr.IfIndex()))
		}

		return weak.Make(ret), xsync.UpdateOp
	})
	return
}

func ResolveUDPAddr(laddr netip.AddrInterface, port uint16) (ret *net.UDPAddr) {
	lazyinit()
	key := netip.AddrInterfacePortFrom(laddr, port)

	v, _ := cacheUDPAddr.Load(key)
	if ret = v.Value(); ret != nil {
		return ret
	}

	cacheUDPAddr.Compute(key, func(v weak.Pointer[net.UDPAddr], _ bool) (weak.Pointer[net.UDPAddr], xsync.ComputeOp) {
		if ret = v.Value(); ret != nil {
			return v, xsync.CancelOp
		}

		ret = &net.UDPAddr{
			IP:   net.IP(laddr.Addr().AsSlice()),
			Port: int(port),
		}
		if laddr.Addr().Is6() && laddr.Addr().IsLinkLocalUnicast() {
			ret.Zone = zone.Name(int(laddr.IfIndex()))
		}

		return weak.Make(ret), xsync.UpdateOp
	})
	return
}

func ResolveIPAddr(laddr netip.AddrInterface) (ret *net.IPAddr) {
	lazyinit()

	v, _ := cacheIPAddr.Load(laddr)
	if ret = v.Value(); ret != nil {
		return ret
	}

	cacheIPAddr.Compute(laddr, func(v weak.Pointer[net.IPAddr], _ bool) (weak.Pointer[net.IPAddr], xsync.ComputeOp) {
		if ret = v.Value(); ret != nil {
			return v, xsync.CancelOp
		}

		ret = &net.IPAddr{
			IP: net.IP(laddr.Addr().AsSlice()),
		}
		if laddr.Addr().Is6() && laddr.Addr().IsLinkLocalUnicast() {
			ret.Zone = zone.Name(int(laddr.IfIndex()))
		}

		return weak.Make(ret), xsync.UpdateOp
	})
	return
}
