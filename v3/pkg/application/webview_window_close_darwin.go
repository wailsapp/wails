//go:build darwin && !ios && !server && !purego

package application

/*
#include <stdbool.h>
*/
import "C"

// windowShouldUnconditionallyClose is the //export entry point for the
// WindowShouldClose check.
//
//export windowShouldUnconditionallyClose
func windowShouldUnconditionallyClose(windowId C.uint) C.bool {
	return C.bool(checkUnconditionalClose(uint(windowId)))
}
