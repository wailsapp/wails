//go:build ios

// Package iostest lets a test binary that links the Wails iOS application load
// on the simulator. The application's delegate calls WailsIOSMain, which an
// application's generated main_ios.go exports; a test has no main of its own and
// never launches the delegate, so this stands in for it.
package iostest

/*
void WailsIOSMain(void) {}
*/
import "C"
