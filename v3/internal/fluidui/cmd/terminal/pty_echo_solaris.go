//go:build solaris

package main

import "golang.org/x/sys/unix"

func setPtyLocalEcho(fd int, enabled bool) error {
	state, err := unix.IoctlGetTermios(fd, unix.TCGETS)
	if err != nil {
		return err
	}
	if enabled {
		state.Lflag |= unix.ECHO
	} else {
		state.Lflag &^= unix.ECHO
	}
	return unix.IoctlSetTermios(fd, unix.TCSETS, state)
}
