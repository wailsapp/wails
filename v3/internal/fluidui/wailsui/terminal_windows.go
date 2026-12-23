//go:build windows && !server

package wailsui

import (
	"os"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	hostKernel32          = windows.NewLazySystemDLL("kernel32.dll")
	getConsoleProcessList = hostKernel32.NewProc("GetConsoleProcessList")
	attachConsole         = hostKernel32.NewProc("AttachConsole")
)

// attachParentProcess is AttachConsole's way of naming the process that started this.
const attachParentProcess = ^uintptr(0)

// terminalStays tells a terminal someone opened from a console window that opened for
// this application alone, as it does when a console program is started from Explorer.
// That one goes with the application, and the reason with it.
func terminalStays() bool {
	var processes [2]uint32
	count, _, _ := getConsoleProcessList.Call(uintptr(unsafe.Pointer(&processes[0])), uintptr(len(processes)))
	return count != 1
}

// reachParentTerminal gives an application with no console of its own the terminal it
// was started from. A built application is a GUI program, so Windows gives it no
// stderr, and the shell it came from has already gone back to its prompt. It reports
// whether stderr is that terminal now. There is none from Explorer or a shortcut.
func reachParentTerminal() bool {
	if _, err := os.Stderr.Stat(); err == nil {
		return false
	}
	if attached, _, _ := attachConsole.Call(attachParentProcess); attached == 0 {
		return false
	}
	terminal, err := os.OpenFile("CONOUT$", os.O_WRONLY, 0)
	if err != nil {
		return false
	}
	os.Stderr = terminal
	_, _ = terminal.WriteString("\n") // the shell's prompt is on this line
	return true
}
