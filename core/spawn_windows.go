package core

import (
	"os/exec"
	"syscall"

	"golang.org/x/sys/windows"
)

// detach starts name apart from our console and process group, so that it
// outlives us.
func detach(name string, args ...string) error {
	c := exec.Command(name, args...)
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true,
		CreationFlags: windows.DETACHED_PROCESS | windows.CREATE_NEW_PROCESS_GROUP}
	if err := c.Start(); err != nil {
		return err
	}
	return c.Process.Release()
}
