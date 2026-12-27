package testenv

import (
	"os"
	"runtime/debug"
)

// testGCPercent is how far a test process's heap grows past what it keeps
// before the collector runs. The editor tests allocate fast but keep little
// (the Inspector resize test peaks under 120 MB at 400), and at Go's default
// of 100 the collector took about a quarter of their CPU: 400 cut that test's
// CPU time by about a fifth. Locked merge runs share a busy machine,
// so CPU time is what decides how long they take.
const testGCPercent = 400

// testMemoryLimit caps the growth testGCPercent allows: a process nearing it
// collects as often as it needs to, so a test that keeps a lot can't grow
// several times larger than it would at the default.
const testMemoryLimit = 1 << 30

// tuneGC applies testGCPercent and testMemoryLimit to this test process. GOGC
// or GOMEMLIMIT in the environment wins, and nothing else is touched: the go
// command and the apps tests start keep Go's defaults, because the setting
// is the process's own, not an environment variable they inherit.
func tuneGC() {
	tuneGCWith(os.Getenv, debug.SetGCPercent, debug.SetMemoryLimit)
}

// tuneGCWith is tuneGC with its environment and runtime calls passed in.
func tuneGCWith(getenv func(string) string, setPercent func(int) int, setLimit func(int64) int64) {
	if getenv("GOGC") == "" {
		setPercent(testGCPercent)
		if getenv("GOMEMLIMIT") == "" {
			setLimit(testMemoryLimit)
		}
	}
}
