// SPDX-FileCopyrightText: 2026 The Pion community <https://pion.ly>
// SPDX-License-Identifier: MIT

//go:build !(linux || darwin || windows || freebsd || openbsd || netbsd || dragonfly)

//nolint:forbidigo,nlreturn
package udp

import (
	"syscall"

	"github.com/pion/transport/v5/internal/third_party/gitlab.com/CoiaPrant/lib/net/netip"
)

const supportsControlMessage = false

func setupControlMessage(_ syscall.RawConn) error {
	return nil
}

func parseControlMessage(_ []byte) (netip.AddrInterface, error) {
	panic("unreachable")
}

func buildControlMessage(laddr netip.AddrInterface) *[]byte {
	panic("unreachable")
}
