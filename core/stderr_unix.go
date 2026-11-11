//go:build unix

package core

import (
	"os"

	"golang.org/x/sys/unix"
)

const oNoFollow = unix.O_NOFOLLOW

// quiet points standard error at the last words in dir, or at nothing,
// once the client is reached: it may have been a pipe the client reads
// only until then, and a write to a closed pipe would end the core.
func quiet(dir string) {
	f := lastWords(dir)
	if f == nil {
		var err error
		if f, err = os.OpenFile(os.DevNull, os.O_WRONLY, 0); err != nil {
			return
		}
	}
	unix.Dup2(int(f.Fd()), 2)
	f.Close()
}

// giveTo makes f dir's owner's.
func giveTo(f *os.File, dir string) {
	var st unix.Stat_t
	if unix.Stat(dir, &st) == nil {
		f.Chown(int(st.Uid), int(st.Gid))
	}
}
