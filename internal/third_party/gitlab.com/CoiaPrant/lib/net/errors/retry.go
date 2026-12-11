//go:build !(darwin || dragonfly || freebsd || netbsd || openbsd || windows)

package errors

func ReadRetryable(err error) bool {
	return false
}

func WriteRetryable(err error) bool {
	return false
}

func WriteIgnoreable(err error) bool {
	return false
}
