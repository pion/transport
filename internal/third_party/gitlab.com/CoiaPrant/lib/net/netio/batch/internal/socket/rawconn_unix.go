//go:build aix || darwin || linux || netbsd || openbsd

package socket

import "golang.org/x/sys/unix"

func (c *Conn) init() (ret error) {
	err := c.c.Control(func(fd uintptr) {
		sa, err := unix.Getsockname(int(fd))
		if err != nil {
			ret = err
			return
		}
		switch sa.(type) {
		case *unix.SockaddrInet4:
			c.family = unix.AF_INET
		case *unix.SockaddrInet6:
			c.family = unix.AF_INET6
		default:
			ret = unix.EAFNOSUPPORT
		}
	})
	if ret != nil {
		return ret
	}
	return err
}
