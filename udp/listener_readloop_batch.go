// SPDX-FileCopyrightText: 2026 The Pion community <https://pion.ly>
// SPDX-License-Identifier: MIT

//nolint:varnamelen,nlreturn
package udp

import (
	"net"

	"github.com/pion/transport/v5/internal/third_party/gitlab.com/CoiaPrant/lib/net/netio/batch"
	"golang.org/x/net/ipv4"
)

func freeBatch(pbufs []*[]byte) {
	for _, pbuf := range pbufs {
		free(pbuf)
	}
}

func (l *listener) readLoopBatch() bool {
	if l.config.BatchSize < 2 {
		return false
	}

	batchConn, err := batch.NewPacketConn(l.conn)
	if err != nil {
		return false
	}

	msgs := make([]ipv4.Message, l.config.BatchSize)
	pbufs := make([]*[]byte, l.config.BatchSize)
	for i := range l.config.BatchSize {
		pbufs[i] = malloc(l.config.MTU)
		msgs[i].Buffers = [][]byte{*pbufs[i]}
	}
	defer freeBatch(pbufs)

	for {
		count, err := batchConn.ReadBatch(msgs, 0)
		if err != nil {
			l.readErr = err
			return true
		}

		for i := range count {
			msg := &msgs[i]

			remoteAddr, ok := msg.Addr.(*net.UDPAddr)
			if !ok {
				continue
			}

			pbuf := pbufs[i]
			*pbuf = (*pbuf)[:msg.N]

			l.dispatch(remoteAddr, pbuf)

			pbufs[i] = malloc(l.config.MTU)
			msgs[i].Buffers = [][]byte{*pbufs[i]}
		}
	}
}

func (l *listener) readLoopUnspecifiedBatch() bool {
	if l.config.BatchSize < 2 {
		return false
	}

	batchConn, err := batch.NewPacketConn(l.conn)
	if err != nil {
		return false
	}

	msgs := make([]ipv4.Message, l.config.BatchSize)
	pbufs := make([]*[]byte, l.config.BatchSize)
	poobs := make([]*[]byte, l.config.BatchSize)
	for i := range l.config.BatchSize {
		pbufs[i] = malloc(l.config.MTU)
		msgs[i].Buffers = [][]byte{*pbufs[i]}
		poobs[i] = malloc(sizeOfOOB)
		msgs[i].OOB = *poobs[i]
	}

	defer freeBatch(pbufs)
	defer freeBatch(poobs)

	for {
		count, err := batchConn.ReadBatch(msgs, 0)
		if err != nil {
			l.readErr = err
			return true
		}

		for i := range count {
			msg := &msgs[i]

			remoteAddr, ok := msg.Addr.(*net.UDPAddr)
			if !ok {
				continue
			}

			poob := poobs[i]
			oob := (*poob)[:msg.NN]
			laddr, err := parseControlMessage(oob)
			if err != nil {
				continue
			}

			pbuf := pbufs[i]
			*pbuf = (*pbuf)[:msg.N]
			l.dispatchUnspecified(laddr, remoteAddr, pbuf)

			pbufs[i] = malloc(l.config.MTU)
			msgs[i].Buffers = [][]byte{*pbufs[i]}
		}
	}
}
