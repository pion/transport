// SPDX-FileCopyrightText: 2026 The Pion community <https://pion.ly>
// SPDX-License-Identifier: MIT

//nolint:forbidigo,nlreturn
package udp

import (
	"net"
	"net/netip"

	"github.com/pion/transport/v5/internal/third_party/github.com/puzpuzpuz/xsync/v4"
	libnetip "github.com/pion/transport/v5/internal/third_party/gitlab.com/CoiaPrant/lib/net/netip"
)

type connectionManager interface {
	Load(laddr libnetip.AddrInterface, remoteAddr *net.UDPAddr) (*Conn, bool)
	LoadOrCompute(laddr libnetip.AddrInterface, remoteAddr *net.UDPAddr, valueFn func() (*Conn, bool)) (*Conn, bool)
	Delete(laddr libnetip.AddrInterface, remoteAddr *net.UDPAddr)
	Count() int
}

type connectionKeyDefault = netip.AddrPort

type connectionManagerImplDefault struct {
	connections *xsync.Map[connectionKeyDefault, *Conn]
}

func (*connectionManagerImplDefault) connectionKey(remoteAddr *net.UDPAddr) connectionKeyDefault {
	return remoteAddr.AddrPort()
}

func (manager *connectionManagerImplDefault) Load(laddr libnetip.AddrInterface, remoteAddr *net.UDPAddr) (*Conn, bool) {
	key := manager.connectionKey(remoteAddr)
	return manager.connections.Load(key)
}

func (manager *connectionManagerImplDefault) LoadOrCompute(_ libnetip.AddrInterface, remoteAddr *net.UDPAddr, valueFn func() (*Conn, bool)) (*Conn, bool) {
	key := manager.connectionKey(remoteAddr)
	return manager.connections.LoadOrCompute(key, valueFn)
}

func (manager *connectionManagerImplDefault) Delete(_ libnetip.AddrInterface, remoteAddr *net.UDPAddr) {
	key := manager.connectionKey(remoteAddr)
	manager.connections.Delete(key)
}

func (manager *connectionManagerImplDefault) Count() int {
	return manager.connections.Size()
}

func newConnectionManager() connectionManager {
	return &connectionManagerImplDefault{
		connections: xsync.NewMap[connectionKeyDefault, *Conn](),
	}
}

type connectionKeyUnspecified struct {
	local  libnetip.AddrInterface
	remote netip.AddrPort
}

type connectionManagerImplUnspecified struct {
	connections *xsync.Map[connectionKeyUnspecified, *Conn]
}

func (*connectionManagerImplUnspecified) connectionKey(laddr libnetip.AddrInterface, remoteAddr *net.UDPAddr) connectionKeyUnspecified {
	return connectionKeyUnspecified{
		local:  laddr,
		remote: remoteAddr.AddrPort(),
	}
}

func (manager *connectionManagerImplUnspecified) Load(laddr libnetip.AddrInterface, remoteAddr *net.UDPAddr) (*Conn, bool) {
	key := manager.connectionKey(laddr, remoteAddr)
	return manager.connections.Load(key)
}

func (manager *connectionManagerImplUnspecified) LoadOrCompute(laddr libnetip.AddrInterface, remoteAddr *net.UDPAddr, valueFn func() (*Conn, bool)) (*Conn, bool) {
	key := manager.connectionKey(laddr, remoteAddr)
	return manager.connections.LoadOrCompute(key, valueFn)
}

func (manager *connectionManagerImplUnspecified) Delete(laddr libnetip.AddrInterface, remoteAddr *net.UDPAddr) {
	key := manager.connectionKey(laddr, remoteAddr)
	manager.connections.Delete(key)
}

func (manager *connectionManagerImplUnspecified) Count() int {
	return manager.connections.Size()
}

func newConnectionManagerUnspecified() connectionManager {
	return &connectionManagerImplUnspecified{
		connections: xsync.NewMap[connectionKeyUnspecified, *Conn](),
	}
}

// connectionManagerImpl is a wrapper around the two implementations of connectionManager, which allows for dynamic dispatch based on the underlying type.
// It's used to avoid escape to heap and allow compiler to inline the methods of the underlying type, which can improve performance.
type connectionManagerImpl struct {
	connectionManager
}

func (manager *connectionManagerImpl) Load(laddr libnetip.AddrInterface, remoteAddr *net.UDPAddr) (*Conn, bool) {
	switch manager := manager.connectionManager.(type) {
	case *connectionManagerImplDefault:
		return manager.Load(laddr, remoteAddr)
	case *connectionManagerImplUnspecified:
		return manager.Load(laddr, remoteAddr)
	default:
		panic("unreachable")
	}
}

func (manager *connectionManagerImpl) LoadOrCompute(laddr libnetip.AddrInterface, remoteAddr *net.UDPAddr, valueFn func() (*Conn, bool)) (*Conn, bool) {
	switch manager := manager.connectionManager.(type) {
	case *connectionManagerImplDefault:
		return manager.LoadOrCompute(laddr, remoteAddr, valueFn)
	case *connectionManagerImplUnspecified:
		return manager.LoadOrCompute(laddr, remoteAddr, valueFn)
	default:
		panic("unreachable")
	}
}

func (manager *connectionManagerImpl) Delete(laddr libnetip.AddrInterface, remoteAddr *net.UDPAddr) {
	switch manager := manager.connectionManager.(type) {
	case *connectionManagerImplDefault:
		manager.Delete(laddr, remoteAddr)
	case *connectionManagerImplUnspecified:
		manager.Delete(laddr, remoteAddr)
	default:
		panic("unreachable")
	}
}
