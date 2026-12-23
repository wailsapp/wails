//go:build reference

package gallery

import "github.com/wailsapp/wails/v3/pkg/fluidui"

func init() { testRenderer = fluidui.NewRenderer }
