package launch

import (
	"os/exec"
	"syscall"

	"golang.org/x/sys/windows"
)

// noConsole keeps Windows from opening a console for the core, a console
// program started by one without a console: a black window at each test
// of a node's latency, or each start without root.
func noConsole(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NO_WINDOW}
}
