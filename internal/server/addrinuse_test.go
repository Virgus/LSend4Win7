package server

import (
	"net"
	"strings"
	"testing"
)

// A second server on a busy port must say so in plain words on every
// platform; Windows reports this with a different error code than Unix.
func TestNewReportsPortInUse(t *testing.T) {
	occupied, err := net.Listen("tcp4", ":0")
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	defer occupied.Close()
	port := occupied.Addr().(*net.TCPAddr).Port

	_, err = New(Config{Port: port})
	if err == nil {
		t.Fatalf("New succeeded on port %d, which is already taken", port)
	}
	if !strings.Contains(err.Error(), "already in use") {
		t.Errorf("error %q does not say that the port is already in use", err)
	}
}
