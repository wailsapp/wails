//go:build !linux

package main

import "errors"

func monotonicNS() (int64, error) {
	return 0, errors.New("runtime-trace native clock alignment currently requires Linux")
}
