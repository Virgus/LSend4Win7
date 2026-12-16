//go:build windows

package server

import (
	"net"
	"os"
	"syscall"
	"testing"
)

// Winsock reports a busy port as WSAEADDRINUSE (10048), not as the portable
// syscall.EADDRINUSE.
func TestIsAddrInUseRecognisesWinsockCode(t *testing.T) {
	err := &net.OpError{Op: "listen", Err: os.NewSyscallError("bind", syscall.Errno(10048))}
	if !isAddrInUse(err) {
		t.Errorf("isAddrInUse(%v) = false, want true", err)
	}
	if isAddrInUse(syscall.Errno(10061)) { // WSAECONNREFUSED
		t.Error("isAddrInUse accepted an unrelated error")
	}
}
