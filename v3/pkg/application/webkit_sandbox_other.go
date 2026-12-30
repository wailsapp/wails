//go:build !linux || android || server

package application

func warnIfWebKitSandboxBlocked(*App) {}
