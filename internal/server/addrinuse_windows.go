//go:build windows

package server

import (
	"errors"
	"syscall"
)

// wsaEADDRINUSE is WSAEADDRINUSE. On Windows the socket error that net
// returns is this Winsock code, which is not equal to syscall.EADDRINUSE, so
// errors.Is against the portable constant never matches.
const wsaEADDRINUSE syscall.Errno = 10048

// isAddrInUse reports whether err means the port is already taken.
func isAddrInUse(err error) bool {
	return errors.Is(err, wsaEADDRINUSE) || errors.Is(err, syscall.EADDRINUSE)
}
