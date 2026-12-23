//go:build linux

package main

import "golang.org/x/sys/unix"

func monotonicNS() (int64, error) {
	var now unix.Timespec
	err := unix.ClockGettime(unix.CLOCK_MONOTONIC, &now)
	return now.Nano(), err
}
