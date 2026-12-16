//go:build !windows

package server

import (
	"net"
	"os"
	"syscall"
	"testing"
)

func TestIsAddrInUseRecognisesEADDRINUSE(t *testing.T) {
	err := &net.OpError{Op: "listen", Err: os.NewSyscallError("bind", syscall.EADDRINUSE)}
	if !isAddrInUse(err) {
		t.Errorf("isAddrInUse(%v) = false, want true", err)
	}
	if isAddrInUse(syscall.ECONNREFUSED) {
		t.Error("isAddrInUse accepted an unrelated error")
	}
}
