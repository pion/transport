// SPDX-FileCopyrightText: 2026 The Pion community <https://pion.ly>
// SPDX-License-Identifier: MIT

//nolint:staticcheck
package udp

import "errors"

var (
	// Deprecated: Unused.
	ErrInvalidBatchConfig = errors.New("udp: invalid batch config")

	// Deprecated: Unused.
	ErrListenQueueExceeded = errors.New("udp: listen queue exceeded")
)
