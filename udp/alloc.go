// SPDX-FileCopyrightText: 2026 The Pion community <https://pion.ly>
// SPDX-License-Identifier: MIT

//nolint:gochecknoglobals,nlreturn
package udp

import "github.com/pion/transport/v5/internal/third_party/gitlab.com/CoiaPrant/lib/sync/pool"

var bytesPool = pool.NewBytesPool()

func malloc(size int) *[]byte {
	return bytesPool.Get(size)
}

func free(buf *[]byte) {
	bytesPool.Put(buf)
}
