package oscontrol

// Controller defines the interface for OS-level actions
type Controller interface {
	VolumeUp() error
	VolumeDown() error
	MediaPlayPause() error
	Lock() error
}
