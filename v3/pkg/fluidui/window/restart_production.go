//go:build production

package window

import "github.com/wailsapp/wails/v3/pkg/application"

// keepsPlace is only for wails3 dev.
func keepsPlace(*application.WebviewWindowOptions) func(*Window) { return func(*Window) {} }

func remembersSize(*application.WebviewWindowOptions) bool { return false }

func keepsWidgets(*WindowOptions) {}
