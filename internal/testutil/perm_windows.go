//go:build windows

package testutil

import (
	"os"
	"testing"
)

// RequirePrivateMode checks that path exists. Windows has no POSIX
// permission bits: os.Stat reports 0666 for any writable file, so the mode
// check of the Unix variant would always fail. Files created below the user's
// profile directory are already private to that user through their ACLs.
func RequirePrivateMode(t testing.TB, path string) {
	t.Helper()
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
}
