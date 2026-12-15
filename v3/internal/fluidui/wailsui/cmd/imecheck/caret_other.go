//go:build !darwin || ios

package main

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func nativeCaret(*window.Window) fluidui.Rect { return fluidui.Rect{} }

func nativeInputSource(*window.Window) string { return "" }
