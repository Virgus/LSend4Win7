//go:build !windows

package testutil

import (
	"os"
	"testing"
)

// RequirePrivateMode fails the test unless path is readable and writable by
// its owner only (mode 0600), which is how the tool stores keys and caches.
func RequirePrivateMode(t testing.TB, path string) {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Errorf("%s has mode %o, want 600", path, perm)
	}
}
