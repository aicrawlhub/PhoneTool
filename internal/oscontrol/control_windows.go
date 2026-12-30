//go:build windows
package oscontrol

import (
	"os/exec"
)

type WindowsController struct{}

func (w *WindowsController) VolumeUp() error {
	return exec.Command("powershell", "-Command", "(New-Object -ComObject WScript.Shell).SendKeys([char]175)").Run()
}

func (w *WindowsController) VolumeDown() error {
	return exec.Command("powershell", "-Command", "(New-Object -ComObject WScript.Shell).SendKeys([char]174)").Run()
}

func (w *WindowsController) MediaPlayPause() error {
	return exec.Command("powershell", "-Command", "(New-Object -ComObject WScript.Shell).SendKeys([char]179)").Run()
}

func (w *WindowsController) Lock() error {
	return exec.Command("rundll32.exe", "user32.dll,LockWorkStation").Run()
}
