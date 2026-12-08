//go:build !(aix || darwin || linux || netbsd || openbsd)

package socket

func (c *Conn) init() (ret error) {
	return nil
}
