//go:build linux
package oscontrol

import (
	"os/exec"
)

type LinuxController struct{}

func (l *LinuxController) VolumeUp() error {
	return exec.Command("amixer", "-q", "set", "Master", "5%+").Run()
}

func (l *LinuxController) VolumeDown() error {
	return exec.Command("amixer", "-q", "set", "Master", "5%-").Run()
}

func (l *LinuxController) MediaPlayPause() error {
	return exec.Command("xdotool", "key", "XF86AudioPlay").Run()
}

func (l *LinuxController) Lock() error {
	return exec.Command("xdg-screensaver", "lock").Run()
}
