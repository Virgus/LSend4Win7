//go:build !windows

package send

import (
	"os"
	"path/filepath"
	"testing"
)

// Following symlinks risks cycles and pulls in data from outside the selected
// tree, so they are skipped.
func TestCollectSkipsSymlinks(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "outside.txt"), "secret")
	writeFile(t, filepath.Join(dir, "tree", "a.txt"), "a")
	if err := os.Symlink(filepath.Join(dir, "outside.txt"), filepath.Join(dir, "tree", "link.txt")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}

	entries, err := Collect([]string{filepath.Join(dir, "tree")})
	if err != nil {
		t.Fatalf("Collect: %v", err)
	}
	if got := names(entries); !equal(got, []string{"tree/a.txt"}) {
		t.Errorf("names = %v, want [tree/a.txt] — the symlink must be skipped", got)
	}
}
