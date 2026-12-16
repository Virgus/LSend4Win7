//go:build !unix

package netif

import (
	"net"
	"testing"

	"github.com/zebroc/localsend-cli/internal/testutil"
)

// Without SO_REUSEPORT (Windows, for one) ReusePort must still be accepted as
// a Control function and leave the socket usable.
func TestReusePortIsHarmlessWithoutSupport(t *testing.T) {
	lc := net.ListenConfig{Control: ReusePort}

	conn, err := lc.ListenPacket(testutil.Context(t), "udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("bind with ReusePort: %v", err)
	}
	conn.Close()
}
