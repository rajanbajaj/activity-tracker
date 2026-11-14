//go:build !darwin

package utils

func PumpEvents() {
	// Windows and Linux X11 query the OS window manager directly without needing a run loop.
}
