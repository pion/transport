// SPDX-FileCopyrightText: 2026 The Pion community <https://pion.ly>
// SPDX-License-Identifier: MIT

package udp

// netError implements net.Error.
type netError struct {
	error
	timeout, temporary bool
}

func (e *netError) Unwrap() error {
	return e.error
}

func (e *netError) Timeout() bool {
	return e.timeout
}

func (e *netError) Temporary() bool {
	return e.temporary
}
