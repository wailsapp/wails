//go:build !windows

package main

// allowForeground is for Windows, which keeps the foreground from a process that asks.
func allowForeground() {}

// foregroundGiven is for the same reason: elsewhere, asking is enough.
func foregroundGiven() error { return nil }
