package syscall

import (
	"golang.org/x/sys/unix"

	"syscall"
	"unsafe"
)

// TODO: replace to directly syscall if minimum linux version is 4.3.

const (
	SYS_RECVMMSG = 0x13
	SYS_SENDMMSG = 0x14
)

func socketcall(call, a0, a1, a2, a3, a4, a5 uintptr) (uintptr, syscall.Errno)

func recvmmsg(s uintptr, msgvec *Mmsghdr, vlen uint32, flags int, timeout *unix.Timespec) (int, error) {
	n, errno := socketcall(SYS_RECVMMSG, s, uintptr(unsafe.Pointer(msgvec)), uintptr(vlen), uintptr(flags), uintptr(unsafe.Pointer(timeout)), 0)
	return int(n), errnoErr(errno)
}

func sendmmsg(s uintptr, msgvec *Mmsghdr, vlen uint32, flags int) (int, error) {
	n, errno := socketcall(SYS_SENDMMSG, s, uintptr(unsafe.Pointer(msgvec)), uintptr(vlen), uintptr(flags), 0, 0)
	return int(n), errnoErr(errno)
}
