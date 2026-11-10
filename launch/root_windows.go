package launch

import (
	"errors"
	"fmt"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/SUDOKU-ASCII/tsudoku-desktop/ctl"
)

// StartRoot runs a core elevated, through the UAC prompt; Windows asks
// for no password of ours.
func (la *Launcher) StartRoot(st *ctl.Start, _ []byte) (*ctl.Conn, error) {
	return la.run(st, func(args []string) (func() error, error) {
		for i, a := range args {
			args[i] = syscall.EscapeArg(a)
		}
		h, err := runas(la.exe, strings.Join(args, " "))
		if err != nil {
			return nil, err
		}
		return func() error {
			defer windows.CloseHandle(h)
			windows.WaitForSingleObject(h, windows.INFINITE)
			var code uint32
			windows.GetExitCodeProcess(h, &code)
			return fmt.Errorf("the core ended (%d)", code)
		}, nil
	})
}

var shellExecuteEx = windows.NewLazySystemDLL("shell32.dll").NewProc("ShellExecuteExW")

// shellExecuteInfo is SHELLEXECUTEINFOW.
type shellExecuteInfo struct {
	size       uint32
	mask       uint32
	hwnd       uintptr
	verb       *uint16
	file       *uint16
	parameters *uint16
	directory  *uint16
	show       int32
	instApp    uintptr
	idList     uintptr
	class      *uint16
	keyClass   uintptr
	hotKey     uint32
	icon       uintptr
	process    windows.Handle
}

// runas starts exe elevated and returns its process.
func runas(exe, params string) (windows.Handle, error) {
	const noCloseProcess, noUI = 0x40, 0x400
	info := shellExecuteInfo{mask: noCloseProcess | noUI, show: windows.SW_HIDE}
	info.size = uint32(unsafe.Sizeof(info))
	info.verb, _ = windows.UTF16PtrFromString("runas")
	info.file, _ = windows.UTF16PtrFromString(exe)
	info.parameters, _ = windows.UTF16PtrFromString(params)
	if ok, _, err := shellExecuteEx.Call(uintptr(unsafe.Pointer(&info))); ok == 0 {
		if errors.Is(err, windows.ERROR_CANCELLED) {
			return 0, ErrCanceled
		}
		return 0, err
	}
	if info.process == 0 {
		return 0, errors.New("runas: no process")
	}
	return info.process, nil
}

// Elevated reports whether we run as an administrator already, needing no
// UAC prompt.
func Elevated() bool { return windows.GetCurrentProcessToken().IsElevated() }

// AsksPassword reports whether StartRoot takes a password the user types:
// on Windows, UAC asks.
const AsksPassword = false
