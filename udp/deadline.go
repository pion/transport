// SPDX-FileCopyrightText: 2026 The Pion community <https://pion.ly>
// SPDX-License-Identifier: MIT

package udp

import (
	"time"

	"github.com/pion/transport/v5/deadline"
)

func freeDeadline(d *deadline.Deadline) {
	d.Set(time.Time{})
}
