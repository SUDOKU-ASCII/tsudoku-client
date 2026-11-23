//go:build !android

package launch

import (
	"os/exec"

	"github.com/SUDOKU-ASCII/tsudoku-client/ctl"
)

// Start runs a core as the user and returns its connection, Start sent.
func (la *Launcher) Start(st *ctl.Start) (*ctl.Conn, error) {
	return la.run(st, func(args []string) (wait func() error, err error) {
		c := exec.Command(la.exe, args...)
		noConsole(c)
		var out limited
		c.Stderr = &out
		if err := c.Start(); err != nil {
			return nil, err
		}
		return func() error { c.Wait(); return out.err() }, nil
	})
}
