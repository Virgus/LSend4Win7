// Package testutil holds helpers shared by the tests of this module. They
// stand in for testing features that need a newer Go than 1.20, the last
// release that runs on Windows 7.
package testutil

import (
	"context"
	"os"
	"testing"
)

// Context returns a context that is cancelled when the test finishes. It
// replaces t.Context, which needs Go 1.24.
func Context(t testing.TB) context.Context {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	return ctx
}

// Chdir changes the working directory for the duration of the test. It
// replaces t.Chdir (Go 1.24). Tests that use it must not run in parallel.
func Chdir(t testing.TB, dir string) {
	t.Helper()
	old, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd: %v", err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatalf("Chdir(%s): %v", dir, err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(old); err != nil {
			t.Errorf("restoring working directory %s: %v", old, err)
		}
	})
}
