//go:build windows

/*
 * Copyright (C) 2019 Tad Vizbaras. All Rights Reserved.
 * Copyright (C) 2010-2012 The W32 Authors. All Rights Reserved.
 */
package w32

import (
	"syscall"
	"unsafe"

	"github.com/wailsapp/wails/v3/internal/webview2/pkg/combridge"
)

var (
	modole32 = lazyDLL{name: "ole32.dll"}

	procCoInitializeEx        = lazyProc{dll: &modole32, name: "CoInitializeEx"}
	procCoInitialize          = lazyProc{dll: &modole32, name: "CoInitialize"}
	procOleInitialize         = lazyProc{dll: &modole32, name: "OleInitialize"}
	procCoUninitialize        = lazyProc{dll: &modole32, name: "CoUninitialize"}
	procCoCreateInstance      = lazyProc{dll: &modole32, name: "CoCreateInstance"}
	procCreateStreamOnHGlobal = lazyProc{dll: &modole32, name: "CreateStreamOnHGlobal"}
	procRegisterDragDrop      = lazyProc{dll: &modole32, name: "RegisterDragDrop"}
	procRevokeDragDrop        = lazyProc{dll: &modole32, name: "RevokeDragDrop"}
)

func CoInitializeEx(coInit uintptr) HRESULT {
	ret, _, _ := procCoInitializeEx.Call(
		0,
		coInit)

	switch uint32(ret) {
	case E_INVALIDARG:
		panic("CoInitializeEx failed with E_INVALIDARG")
	case E_OUTOFMEMORY:
		panic("CoInitializeEx failed with E_OUTOFMEMORY")
	case E_UNEXPECTED:
		panic("CoInitializeEx failed with E_UNEXPECTED")
	}

	return HRESULT(ret)
}

func CoInitialize() {
	procCoInitialize.Call(0)
}

func CoUninitialize() {
	procCoUninitialize.Call()
}

func CoCreateInstance(clsid *syscall.GUID, dwClsContext uintptr, riid *syscall.GUID, ppv uintptr) HRESULT {
	ret, _, _ := procCoCreateInstance.Call(
		uintptr(unsafe.Pointer(clsid)),
		0,
		uintptr(dwClsContext),
		uintptr(unsafe.Pointer(riid)),
		uintptr(ppv))

	switch uint32(ret) {
	case E_INVALIDARG:
		panic("CoCreateInstance failed with E_INVALIDARG")
	case E_OUTOFMEMORY:
		panic("CoCreateInstance failed with E_OUTOFMEMORY")
	case E_UNEXPECTED:
		panic("CoCreateInstance failed with E_UNEXPECTED")
	}

	return HRESULT(ret)
}

func CreateStreamOnHGlobal(hGlobal HGLOBAL, fDeleteOnRelease bool) *IStream {
	stream := new(IStream)
	ret, _, _ := procCreateStreamOnHGlobal.Call(
		uintptr(hGlobal),
		uintptr(BoolToBOOL(fDeleteOnRelease)),
		uintptr(unsafe.Pointer(&stream)))

	switch uint32(ret) {
	case E_INVALIDARG:
		panic("CreateStreamOnHGlobal failed with E_INVALIDARG")
	case E_OUTOFMEMORY:
		panic("CreateStreamOnHGlobal failed with E_OUTOFMEMORY")
	case E_UNEXPECTED:
		panic("CreateStreamOnHGlobal failed with E_UNEXPECTED")
	}

	return stream
}
func OleInitialise() {
	procOleInitialize.Call()
}

func RegisterDragDrop(hwnd HWND, dropTarget *DropTarget) error {

	dt := combridge.New[iDropTarget](dropTarget)
	hr, _, _ := procRegisterDragDrop.Call(
		hwnd,
		dt.Ref(),
	)

	if hr != S_OK {
		return syscall.Errno(hr)
	}
	return nil
}

func RevokeDragDrop(hwnd HWND) error {
	hr, _, _ := procRevokeDragDrop.Call(
		hwnd,
	)

	if hr != S_OK {
		return syscall.Errno(hr)
	}
	return nil
}
