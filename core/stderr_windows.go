package core

import (
	"os"
	"runtime/debug"
)

const oNoFollow = 0

// quiet points standard error, and a crash's report, at the last words
// in dir: an elevated core has no other.
func quiet(dir string) {
	if f := lastWords(dir); f != nil {
		os.Stderr = f
		debug.SetCrashOutput(f, debug.CrashOptions{})
	}
}

// giveTo does nothing: the file takes the user's folder's permissions.
func giveTo(*os.File, string) {}
