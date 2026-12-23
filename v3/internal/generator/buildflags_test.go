package generator

import "go/build"

// testBuildFlags are the build flags the generator loads packages with in tests: a run
// without cgo needs the purego backend, as the test binary itself was built with.
func testBuildFlags() string {
	if build.Default.CgoEnabled {
		return ""
	}
	return "-tags=purego"
}
