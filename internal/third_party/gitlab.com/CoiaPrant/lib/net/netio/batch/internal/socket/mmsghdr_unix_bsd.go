// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build darwin || netbsd || openbsd

package socket

import (
	"syscall"
	"time"
)

func (r *syscaller) sendmsgsF(s uintptr) bool {
	const maxRetry = 36 // ~2s
	const maxBackoff = 64 * time.Millisecond
	backoff := time.Millisecond

	var count int
	for {
		r.n, r.operr = sendmsgs(s, r.hs, r.flags)
		if r.operr == nil {
			break
		}
		if r.operr == syscall.EINTR {
			continue
		}
		if !(r.operr == syscall.EAGAIN || r.operr == syscall.EWOULDBLOCK || r.operr == syscall.ENOBUFS) {
			break
		}
		if r.flags&syscall.MSG_DONTWAIT != 0 {
			// Caller explicitly said don't wait, so always return immediately.
			break
		}

		count++
		if count >= maxRetry {
			// We have retried enough, return with the error.
			break
		}

		time.Sleep(backoff)
		if backoff >= maxBackoff {
			continue
		}
		backoff *= 2
	}
	return true
}
