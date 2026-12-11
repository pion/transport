// SPDX-FileCopyrightText: 2026 The Pion community <https://pion.ly>
// SPDX-License-Identifier: MIT

package udp

import "github.com/pion/transport/v5/internal/third_party/gitlab.com/CoiaPrant/lib/net/netip"

func isUnicast(addr netip.Addr) bool {
	if addr.IsUnspecified() {
		return false
	}

	if addr.IsMulticast() {
		return false
	}

	if addr == netip.IPv4Broadcast() {
		return false
	}

	return true
}
