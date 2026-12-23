//go:build windows

package main

import (
	"github.com/wailsapp/wails/v3/pkg/application"
	"golang.org/x/sys/windows"
	"unicode/utf16"
)

func injectText(window *application.WebviewWindow, text string) {
	send := windows.NewLazySystemDLL("user32.dll").NewProc("SendMessageW")
	for _, unit := range utf16.Encode([]rune(text)) {
		send.Call(uintptr(window.NativeWindow()), 0x102, uintptr(unit), 1)
	}
}
