package syscall

import (
	"unsafe"

	"golang.org/x/sys/unix"
)

func recvmmsg(s int, msg *Mmsghdr, vlen uint32, flags int, timeout *unix.Timespec) (n int, err error) {
	r0, _, e1 := syscall_syscall6(libc_recvmmsg_trampoline_addr, uintptr(s), uintptr(unsafe.Pointer(msg)), uintptr(vlen), uintptr(flags), uintptr(unsafe.Pointer(timeout)), 0)
	n = int(r0)
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

var libc_recvmmsg_trampoline_addr uintptr

//go:cgo_import_dynamic libc_recvmmsg recvmmsg "libc.so"

func sendmmsg(s int, msg *Mmsghdr, vlen uint32, flags int) (n int, err error) {
	r0, _, e1 := syscall_syscall6(libc_sendmmsg_trampoline_addr, uintptr(s), uintptr(unsafe.Pointer(msg)), uintptr(vlen), uintptr(flags), 0, 0)
	n = int(r0)
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

var libc_sendmmsg_trampoline_addr uintptr

//go:cgo_import_dynamic libc_sendmmsg sendmmsg "libc.so"
