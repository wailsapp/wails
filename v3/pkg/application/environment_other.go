//go:build !linux || android

package application

func detectFocusFollowsMouse() bool { return false }
