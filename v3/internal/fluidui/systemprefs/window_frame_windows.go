//go:build windows

package systemprefs

import "github.com/wailsapp/wails/v3/pkg/w32"

// setWindowDark gives a window the title bar of the appearance it is showing. The menu
// bar stays as it is: Windows draws its text by a policy for the whole process, which an
// application that chose its own appearance has not changed.
func setWindowDark(window uintptr, dark bool) {
	if window != 0 {
		w32.SetTitleBarDark(window, dark)
	}
}
