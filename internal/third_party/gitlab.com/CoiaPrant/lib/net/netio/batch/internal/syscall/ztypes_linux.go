package syscall

import "golang.org/x/sys/unix"

// TODO: unix.Mmsghdr requires Go 1.26+
// type Mmsghdr unix.Mmsghdr

type Mmsghdr struct {
	Hdr unix.Msghdr
	Len uint32
}

func (mmsghdr *Mmsghdr) SetLen(length int) {
	mmsghdr.Len = uint32(length)
}
