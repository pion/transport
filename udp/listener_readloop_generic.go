// SPDX-FileCopyrightText: 2026 The Pion community <https://pion.ly>
// SPDX-License-Identifier: MIT

//nolint:varnamelen,nlreturn
package udp

import liberrors "github.com/pion/transport/v5/internal/third_party/gitlab.com/CoiaPrant/lib/net/errors"

func (l *listener) readLoopGeneric() {
	for {
		pbuf := malloc(l.config.MTU)

	retry:
		n, remoteAddr, err := l.conn.ReadFromUDP(*pbuf)
		if liberrors.ReadRetryable(err) {
			goto retry
		}
		if err != nil {
			free(pbuf)
			l.readErr = err
			return
		}

		*pbuf = (*pbuf)[:n]
		l.dispatch(remoteAddr, pbuf)
	}
}

func (l *listener) readLoopUnspecifiedGeneric() {
	poob := malloc(sizeOfOOB)
	defer free(poob)

	for {
		pbuf := malloc(l.config.MTU)

	retry:
		n, oobn, _, raddr, err := l.conn.ReadMsgUDPAddrPort(*pbuf, *poob)
		if liberrors.ReadRetryable(err) {
			goto retry
		}
		if err != nil {
			free(pbuf)
			l.readErr = err
			return
		}

		oob := (*poob)[:oobn]
		laddr, err := parseControlMessage(oob)
		if err != nil {
			goto retry
		}

		remoteAddr := resolveUDPAddr(raddr)
		*pbuf = (*pbuf)[:n]
		l.dispatchUnspecified(laddr, remoteAddr, pbuf)
	}
}
