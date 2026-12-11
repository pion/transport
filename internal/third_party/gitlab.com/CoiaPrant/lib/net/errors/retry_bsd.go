//go:build darwin || dragonfly || freebsd || netbsd || openbsd

package errors

import (
	"errors"

	"golang.org/x/sys/unix"
)

func ReadRetryable(err error) bool {
	return false
}

func WriteRetryable(err error) bool {
	return errors.Is(err, unix.ENOBUFS)
}

func WriteIgnoreable(err error) bool {
	return errors.Is(err, unix.ENOBUFS)
}
