// Copyright 2017 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build aix || darwin || linux || netbsd || openbsd

package socket

import (
	"encoding/binary"
	"errors"
	"net"
	"runtime"

	"github.com/pion/transport/v5/internal/third_party/gitlab.com/CoiaPrant/lib/net/netip"
	"github.com/pion/transport/v5/internal/third_party/gitlab.com/CoiaPrant/lib/net/reuseaddr"
	libzone "github.com/pion/transport/v5/internal/third_party/gitlab.com/CoiaPrant/lib/net/zone"
	"golang.org/x/sys/unix"
)

func parseInetAddr(b []byte, network string) (net.Addr, error) {
	if len(b) < 2 {
		return nil, errors.New("invalid address")
	}
	var af int
	switch runtime.GOOS {
	case "android", "illumos", "linux", "solaris", "windows":
		af = int(binary.NativeEndian.Uint16(b[:2]))
	default:
		af = int(b[1])
	}

	var ip netip.Addr
	var ifindex uint32
	switch af {
	case unix.AF_INET:
		if len(b) < unix.SizeofSockaddrInet4 {
			return nil, errors.New("short address")
		}

		ip, _ = netip.AddrFromSlice(b[4:8])
	case unix.AF_INET6:
		if len(b) < unix.SizeofSockaddrInet6 {
			return nil, errors.New("short address")
		}

		ip, _ = netip.AddrFromSlice(b[8:24])
		ifindex = binary.NativeEndian.Uint32(b[24:28])
	default:
		return nil, errors.New("unsupported address family")
	}

	switch network {
	case "tcp", "tcp4", "tcp6":
		return reuseaddr.ResolveTCPAddr(netip.AddrInterfaceFrom(ip, ifindex), binary.BigEndian.Uint16(b[2:4])), nil
	case "udp", "udp4", "udp6":
		return reuseaddr.ResolveUDPAddr(netip.AddrInterfaceFrom(ip, ifindex), binary.BigEndian.Uint16(b[2:4])), nil
	default:
		return reuseaddr.ResolveIPAddr(netip.AddrInterfaceFrom(ip, ifindex)), nil
	}
}

// marshalInetAddr writes a in sockaddr format into the buffer b.
// The buffer must be sufficiently large (sizeofSockaddrInet4).
// Returns the number of bytes written.
func marshalInetAddr(a net.Addr, b []byte) int {
	switch a := a.(type) {
	case *net.TCPAddr:
		return marshalSockaddrInet(a.IP, a.Port, b)
	case *net.UDPAddr:
		return marshalSockaddrInet(a.IP, a.Port, b)
	case *net.IPAddr:
		return marshalSockaddrInet(a.IP, 0, b)
	default:
		return 0
	}
}

func marshalSockaddrInet(ip net.IP, port int, b []byte) int {
	if ip4 := ip.To4(); ip4 != nil {
		switch runtime.GOOS {
		case "android", "illumos", "linux", "solaris", "windows":
			binary.NativeEndian.PutUint16(b[:2], uint16(unix.AF_INET))
		default:
			b[0] = unix.SizeofSockaddrInet4
			b[1] = unix.AF_INET
		}
		binary.BigEndian.PutUint16(b[2:4], uint16(port))
		copy(b[4:8], ip4)
		return unix.SizeofSockaddrInet4
	}
	return 0
}

// marshalInet6Addr writes a in sockaddr format into the buffer b.
// The buffer must be sufficiently large (sizeofSockaddrInet6).
// Returns the number of bytes written.
func marshalInet6Addr(a net.Addr, b []byte) int {
	switch a := a.(type) {
	case *net.TCPAddr:
		return marshalSockaddrInet6(a.IP, a.Port, a.Zone, b)
	case *net.UDPAddr:
		return marshalSockaddrInet6(a.IP, a.Port, a.Zone, b)
	case *net.IPAddr:
		return marshalSockaddrInet6(a.IP, 0, a.Zone, b)
	default:
		return 0
	}
}

func marshalSockaddrInet6(ip net.IP, port int, zone string, b []byte) int {
	if ip6 := ip.To16(); ip6 != nil {
		switch runtime.GOOS {
		case "android", "illumos", "linux", "solaris", "windows":
			binary.NativeEndian.PutUint16(b[:2], uint16(unix.AF_INET6))
		default:
			b[0] = unix.SizeofSockaddrInet6
			b[1] = unix.AF_INET6
		}
		binary.BigEndian.PutUint16(b[2:4], uint16(port))
		copy(b[8:24], ip6)
		if zone != "" {
			binary.NativeEndian.PutUint32(b[24:28], uint32(libzone.Index(zone)))
		}
		return unix.SizeofSockaddrInet6
	}
	return 0
}
