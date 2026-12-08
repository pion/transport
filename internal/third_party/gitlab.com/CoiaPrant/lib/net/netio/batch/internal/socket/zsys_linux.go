package socket

import "github.com/pion/transport/v5/internal/third_party/gitlab.com/CoiaPrant/lib/net/netio/batch/internal/syscall"

type mmsghdr = syscall.Mmsghdr

func recvmsgs(fd uintptr, hs []mmsghdr, flags int) (int, error) {
	return syscall.RecvMsgs(fd, hs, uint32(flags), nil)
}

func sendmsgs(fd uintptr, hs []mmsghdr, flags int) (int, error) {
	return syscall.SendMsgs(fd, hs, uint32(flags))
}
