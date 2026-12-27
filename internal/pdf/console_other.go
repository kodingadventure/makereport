//go:build !windows

package pdf

import "os/exec"

// hideConsole does nothing: only Windows opens console windows.
func hideConsole(*exec.Cmd) {}
