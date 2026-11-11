//go:build !darwin

package main

func pumpEvents() {
	// Windows and Linux X11 query the OS window manager directly without needing a run loop.
}
