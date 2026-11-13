package sysnet

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// Undo, run as root by a core whose client went, puts back only what a
// file of the client's says: none is nothing, and it neither follows a
// link put in its place nor takes what is not a state.
func TestUndoRefuses(t *testing.T) {
	dir := t.TempDir()
	if err := Undo(filepath.Join(dir, "none.json")); err != nil {
		t.Fatalf("no file: %v", err)
	}
	bad := filepath.Join(dir, "bad.json")
	os.WriteFile(bad, []byte("{"), 0o600)
	if Undo(bad) == nil {
		t.Fatal("a broken file was taken")
	}
	if runtime.GOOS == "windows" {
		return
	}
	link := filepath.Join(dir, "link.json")
	os.Symlink(bad, link)
	if Undo(link) == nil {
		t.Fatal("a link was followed")
	}
}
