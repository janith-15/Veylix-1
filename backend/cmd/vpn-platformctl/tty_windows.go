//go:build windows

package main

import "os"

// stdinIsTTY reports whether stdin is a console.
//
// This uses the stdlib rather than golang.org/x/sys/windows GetConsoleMode:
// x/sys is only an INDIRECT dependency of this module, and importing it
// directly would promote it in go.mod for one boolean. On Windows a console
// handle reports a non-regular file mode; a redirected stdin reports a name, a
// pipe or a regular file. That is the same distinction the ioctl draws elsewhere.
func stdinIsTTY() bool {
	return isCharDevice(os.Stdin)
}

// isCharDevice is the platform-independent half: a console/terminal reports a
// character device, while a pipe or a redirected regular file does not.
func isCharDevice(f *os.File) bool {
	fi, err := f.Stat()
	if err != nil {
		return false
	}
	const namedPipe = os.ModeNamedPipe
	return fi.Mode()&os.ModeCharDevice != 0 && fi.Mode()&(os.ModeNamedPipe|namedPipe) == 0 &&
		fi.Mode()&os.ModeDir == 0
}

// stdoutIsTTY reports whether stdout is a console. Only colour decisions use it:
// `vpn-platformctl > file` at a keyboard should still run the menu, so the menu
// checks stdin, not this.
func stdoutIsTTY() bool {
	return isCharDevice(os.Stdout)
}
