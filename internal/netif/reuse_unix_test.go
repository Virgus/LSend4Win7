//go:build unix

package netif

import (
	"net"
	"testing"

	"github.com/zebroc/localsend-cli/internal/testutil"
)

// ReusePort must apply cleanly to a real socket: without it a second listener
// on the multicast port fails.
func TestReusePortAllowsSharingAPort(t *testing.T) {
	lc := net.ListenConfig{Control: ReusePort}

	first, err := lc.ListenPacket(testutil.Context(t), "udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("first bind: %v", err)
	}
	defer first.Close()

	second, err := lc.ListenPacket(testutil.Context(t), "udp4", first.LocalAddr().String())
	if err != nil {
		t.Fatalf("second bind on %s: %v — SO_REUSEPORT is not taking effect", first.LocalAddr(), err)
	}
	second.Close()
}
