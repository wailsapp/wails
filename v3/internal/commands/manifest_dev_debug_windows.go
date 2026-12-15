//go:build windows

package commands

// followDebugTarget has nothing to do on Windows: the job object Delve runs in owns
// the application Delve starts, and ends it with Delve.
func followDebugTarget(*manifestProcess) {}

func killDebugTargets(*manifestProcess) {}
