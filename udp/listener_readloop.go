// SPDX-FileCopyrightText: 2026 The Pion community <https://pion.ly>
// SPDX-License-Identifier: MIT

//nolint:varnamelen,nlreturn
package udp

const sizeOfOOB = 64

// readLoop has to tasks:
//  1. Dispatching incoming packets to the correct Conn.
//     It can therefore not be ended until all Conns are closed.
//  2. Creating a new Conn when receiving from a new remote.
func (l *listener) readLoop() {
	defer close(l.acceptCh)

	if l.readLoopBatch() {
		return
	}

	l.readLoopGeneric()
}

// readLoopUnspecified has to tasks:
//
//  1. Dispatching incoming packets with control messages to the correct Conn.
//     It can therefore not be ended until all Conns are closed.
//
//  2. Creating a new Conn when receiving from a new remote.
func (l *listener) readLoopUnspecified() {
	defer close(l.acceptCh)

	if l.readLoopUnspecifiedBatch() {
		return
	}

	l.readLoopUnspecifiedGeneric()
}
