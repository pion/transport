package errors

import (
	"errors"

	"golang.org/x/sys/windows"
)

func ReadRetryable(err error) bool {
	return errors.Is(err, windows.WSAEMSGSIZE)
}

func WriteRetryable(err error) bool {
	return false
}

func WriteIgnoreable(err error) bool {
	return errors.Is(err, windows.WSAEMSGSIZE)
}
