package fluidui_test

import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image/color"
)

func ExampleNewTheme() {
	theme, err := fluidui.NewTheme(fluidui.ThemeBlue, fluidui.DarkMode)
	if err != nil {
		panic(err)
	}
	theme.Radius = 12
	theme.Secondary = fluidui.RGB(0x243047)
	theme.SecondaryForeground = fluidui.RGB(0xf8fafc)
	theme.Border = color.NRGBA{R: 255, G: 255, B: 255, A: 32}
	fmt.Printf("%t %.1f %d\n", theme.Dark, theme.Corner(fluidui.RadiusMD), theme.Border.A)
	// Output: true 9.6 32
}
