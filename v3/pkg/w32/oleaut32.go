//go:build windows

/*
 * Copyright (C) 2019 Tad Vizbaras. All Rights Reserved.
 * Copyright (C) 2010-2012 The W32 Authors. All Rights Reserved.
 */
package w32

import (
	"syscall"
	"unsafe"
)

var (
	modoleaut32 = lazyDLL{name: "oleaut32"}

	procVariantInit        = lazyProc{dll: &modoleaut32, name: "VariantInit"}
	procSysAllocString     = lazyProc{dll: &modoleaut32, name: "SysAllocString"}
	procSysFreeString      = lazyProc{dll: &modoleaut32, name: "SysFreeString"}
	procSysStringLen       = lazyProc{dll: &modoleaut32, name: "SysStringLen"}
	procCreateDispTypeInfo = lazyProc{dll: &modoleaut32, name: "CreateDispTypeInfo"}
	procCreateStdDispatch  = lazyProc{dll: &modoleaut32, name: "CreateStdDispatch"}
)

func VariantInit(v *VARIANT) {
	hr, _, _ := procVariantInit.Call(uintptr(unsafe.Pointer(v)))
	if hr != 0 {
		panic("Invoke VariantInit error.")
	}
	return
}

func SysAllocString(v string) (ss *int16) {
	pss, _, _ := procSysAllocString.Call(uintptr(unsafe.Pointer(syscall.StringToUTF16Ptr(v))))
	ss = (*int16)(unsafe.Pointer(pss))
	return
}

func SysFreeString(v *int16) {
	hr, _, _ := procSysFreeString.Call(uintptr(unsafe.Pointer(v)))
	if hr != 0 {
		panic("Invoke SysFreeString error.")
	}
	return
}

func SysStringLen(v *int16) uint {
	l, _, _ := procSysStringLen.Call(uintptr(unsafe.Pointer(v)))
	return uint(l)
}
