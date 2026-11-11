package core

import (
	"os"
	"path/filepath"

	"github.com/SUDOKU-ASCII/tsudoku-desktop/ctl"
)

// lastWords opens, afresh, the file in dir that standard error goes to
// once the client is reached. A root core gives it to dir's owner, the
// user, who reads it; a link in its place is not followed.
func lastWords(dir string) *os.File {
	f, err := os.OpenFile(filepath.Join(dir, ctl.LastWords), os.O_WRONLY|os.O_CREATE|os.O_TRUNC|oNoFollow, 0o600)
	if err != nil {
		return nil
	}
	giveTo(f, dir)
	return f
}
