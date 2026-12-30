//go:build darwin
package oscontrol

import (
	"os/exec"
)

type DarwinController struct{}

func (d *DarwinController) VolumeUp() error {
	return exec.Command("osascript", "-e", "set volume output volume (output volume of (get volume settings) + 10)").Run()
}

func (d *DarwinController) VolumeDown() error {
	return exec.Command("osascript", "-e", "set volume output volume (output volume of (get volume settings) - 10)").Run()
}

func (d *DarwinController) MediaPlayPause() error {
	return exec.Command("osascript", "-e", "tell application \"System Events\" to key code 49").Run()
}

func (d *DarwinController) Lock() error {
	return exec.Command("/System/Library/CoreServices/Menu Extras/User.menu/Contents/Resources/CGSession", "-suspend").Run()
}
