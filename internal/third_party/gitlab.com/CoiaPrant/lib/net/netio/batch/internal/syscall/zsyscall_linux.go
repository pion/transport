//go:build !(386 || s390x)

package syscall

import (
	"syscall"

	"golang.org/x/sys/unix"

	"unsafe"
)

func recvmmsg(s uintptr, msgvec *Mmsghdr, vlen uint32, flags int, timeout *unix.Timespec) (int, error) {
	n, _, errno := syscall.Syscall6(unix.SYS_RECVMMSG, s, uintptr(unsafe.Pointer(msgvec)), uintptr(vlen), uintptr(flags), uintptr(unsafe.Pointer(timeout)), 0)
	return int(n), errnoErr(errno)
}

func sendmmsg(s uintptr, msgvec *Mmsghdr, vlen uint32, flags int) (int, error) {
	n, _, errno := syscall.Syscall6(unix.SYS_SENDMMSG, s, uintptr(unsafe.Pointer(msgvec)), uintptr(vlen), uintptr(flags), 0, 0)
	return int(n), errnoErr(errno)
}
