// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build aix || linux

package socket

import "syscall"

func (r *syscaller) sendmsgsF(s uintptr) bool {
retry:
	r.n, r.operr = sendmsgs(s, r.hs, r.flags)
	if r.operr == syscall.EINTR {
		goto retry
	}
	return ioComplete(r.flags, r.operr)
}
