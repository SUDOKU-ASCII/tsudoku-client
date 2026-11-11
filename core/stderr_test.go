package core

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/SUDOKU-ASCII/tsudoku-desktop/ctl"
)

// The last words start afresh, and a link in their place is not followed:
// a root core would write through it.
func TestLastWords(t *testing.T) {
	dir := t.TempDir()
	name := filepath.Join(dir, ctl.LastWords)
	os.WriteFile(name, []byte("the last core's"), 0o600)
	f := lastWords(dir)
	if f == nil {
		t.Fatal("not opened")
	}
	f.WriteString("panic: here")
	f.Close()
	if b, _ := os.ReadFile(name); string(b) != "panic: here" {
		t.Errorf("got %q", b)
	}

	if runtime.GOOS == "windows" {
		return
	}
	target := filepath.Join(dir, "target")
	os.WriteFile(target, []byte("keep"), 0o600)
	os.Remove(name)
	if err := os.Symlink(target, name); err != nil {
		t.Fatal(err)
	}
	if f := lastWords(dir); f != nil {
		f.Close()
		t.Error("a link was followed")
	}
	if b, _ := os.ReadFile(target); string(b) != "keep" {
		t.Errorf("the link's target was written: %q", b)
	}
}
