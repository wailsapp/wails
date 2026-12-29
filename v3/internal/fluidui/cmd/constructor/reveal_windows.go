//go:build windows

package main

import (
	"fmt"
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	shell32                    = windows.NewLazySystemDLL("shell32.dll")
	ilCreateFromPath           = shell32.NewProc("ILCreateFromPathW")
	ilFree                     = shell32.NewProc("ILFree")
	shOpenFolderAndSelectItems = shell32.NewProc("SHOpenFolderAndSelectItems")
)

// selectFileOnWindows asks the shell itself, because explorer /select selects nothing
// in a folder Explorer has not shown yet, which is where a first build lands.
func selectFileOnWindows(path string) error {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	runtime.LockOSThread() // the shell wants COM on the thread that calls it
	defer runtime.UnlockOSThread()
	if err := windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED); err == nil {
		defer windows.CoUninitialize()
	}
	item, _, _ := ilCreateFromPath.Call(uintptr(unsafe.Pointer(name)))
	if item == 0 {
		return fmt.Errorf("the shell does not know %s", path)
	}
	defer ilFree.Call(item)
	if result, _, _ := shOpenFolderAndSelectItems.Call(item, 0, 0, 0); result != 0 {
		return fmt.Errorf("select %s: %w", path, windows.Errno(result))
	}
	return nil
}
