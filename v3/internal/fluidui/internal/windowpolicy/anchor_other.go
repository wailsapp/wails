//go:build !linux

package windowpolicy

func AnchorTopLeft(pid int) (bool, error) { return true, nil }
