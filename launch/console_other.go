//go:build !windows && !android

package launch

import "os/exec"

// noConsole does nothing: only Windows opens a console for a program.
func noConsole(*exec.Cmd) {}
