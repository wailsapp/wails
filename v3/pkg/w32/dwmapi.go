//go:build windows

package w32

import (
	"syscall"
	"unsafe"
)

var (
	moddwmapi = lazyDLL{name: "dwmapi.dll"}

	procDwmSetWindowAttribute        = lazyProc{dll: &moddwmapi, name: "DwmSetWindowAttribute"}
	procDwmGetWindowAttribute        = lazyProc{dll: &moddwmapi, name: "DwmGetWindowAttribute"}
	procDwmExtendFrameIntoClientArea = lazyProc{dll: &moddwmapi, name: "DwmExtendFrameIntoClientArea"}
	procDwmDefWindowProc             = lazyProc{dll: &moddwmapi, name: "DwmDefWindowProc"}
)

func DwmSetWindowAttribute(hwnd HWND, dwAttribute DWMWINDOWATTRIBUTE, pvAttribute unsafe.Pointer, cbAttribute uintptr) HRESULT {
	ret, _, _ := procDwmSetWindowAttribute.Call(
		hwnd,
		uintptr(dwAttribute),
		uintptr(pvAttribute),
		cbAttribute)
	return HRESULT(ret)
}

func DwmGetWindowAttribute(hwnd HWND, dwAttribute DWMWINDOWATTRIBUTE, pvAttribute unsafe.Pointer, cbAttribute uintptr) HRESULT {
	ret, _, _ := procDwmGetWindowAttribute.Call(
		hwnd,
		uintptr(dwAttribute),
		uintptr(pvAttribute),
		cbAttribute)
	return HRESULT(ret)
}

func DwmDefWindowProc(hwnd HWND, msg uint32, wparam, lparam uintptr) (uintptr, bool) {
	var result uintptr
	ret, _, _ := procDwmDefWindowProc.Call(
		hwnd,
		uintptr(msg),
		wparam,
		lparam,
		uintptr(unsafe.Pointer(&result)),
	)
	return result, ret != 0
}

func dwmExtendFrameIntoClientArea(hwnd uintptr, margins *MARGINS) error {
	ret, _, _ := procDwmExtendFrameIntoClientArea.Call(
		hwnd,
		uintptr(unsafe.Pointer(margins)))

	if ret != 0 {
		return syscall.GetLastError()
	}

	return nil
}
