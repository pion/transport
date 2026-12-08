//go:build aix || netbsd || openbsd || (darwin && experimental_darwin_mmsg)

package batch

import (
	"errors"
	"net"

	"github.com/pion/transport/v5/internal/third_party/gitlab.com/CoiaPrant/lib/net/netio/batch/internal/socket"
)

func newPacketConn(conn net.PacketConn) (Conn, error) {
	switch conn.(type) {
	case udpConn:
	default:
		return nil, errors.ErrUnsupported
	}

	return socket.NewPacketConn(conn), nil
}
