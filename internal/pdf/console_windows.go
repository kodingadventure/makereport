package pdf

import (
	"os/exec"
	"syscall"
)

// createNoWindow is CREATE_NO_WINDOW, which package syscall does not define.
const createNoWindow = 0x08000000

// hideConsole keeps Windows from opening a console window for cmd when the
// host is a GUI application.
func hideConsole(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
}
