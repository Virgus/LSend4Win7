//go:build !windows

package server

import (
	"errors"
	"syscall"
)

// isAddrInUse reports whether err means the port is already taken.
func isAddrInUse(err error) bool { return errors.Is(err, syscall.EADDRINUSE) }
