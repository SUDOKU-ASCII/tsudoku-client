//go:build unix

package core

import (
	"os/exec"
	"syscall"
)

// detach starts name in a session of its own, so that it outlives us.
func detach(name string, args ...string) error {
	c := exec.Command(name, args...)
	c.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := c.Start(); err != nil {
		return err
	}
	return c.Process.Release()
}
