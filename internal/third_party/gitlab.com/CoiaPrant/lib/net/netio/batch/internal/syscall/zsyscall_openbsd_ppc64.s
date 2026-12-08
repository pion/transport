// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

#include "textflag.h"

TEXT libc_recvmmsg_trampoline<>(SB),NOSPLIT,$0-0
	CALL	libc_recvmmsg(SB)
	RET
GLOBL	·libc_recvmmsg_trampoline_addr(SB), RODATA, $8
DATA	·libc_recvmmsg_trampoline_addr(SB)/8, $libc_recvmmsg_trampoline<>(SB)

TEXT libc_sendmmsg_trampoline<>(SB),NOSPLIT,$0-0
	CALL	libc_sendmmsg(SB)
	RET
GLOBL	·libc_sendmmsg_trampoline_addr(SB), RODATA, $8
DATA	·libc_sendmmsg_trampoline_addr(SB)/8, $libc_sendmmsg_trampoline<>(SB)
