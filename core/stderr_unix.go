//go:build unix

package core

import (
	"os"

	"golang.org/x/sys/unix"
)

// quiet points standard error at nothing, once the client is reached: it
// may have been a pipe the client reads only until then, and a write to a
// closed pipe would end the core.
func quiet() {
	if f, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0); err == nil {
		unix.Dup2(int(f.Fd()), 2)
		f.Close()
	}
}
