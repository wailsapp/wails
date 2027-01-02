//go:build windows

/*
 * Copyright (C) 2019 The Winc Authors. All Rights Reserved.
 * Copyright (C) 2010-2012 The W32 Authors. All Rights Reserved.
 */
package w32

import (
	"unsafe"
)

var (
	modcomdlg32 = lazyDLL{name: "comdlg32.dll"}

	procGetSaveFileName      = lazyProc{dll: &modcomdlg32, name: "GetSaveFileNameW"}
	procGetOpenFileName      = lazyProc{dll: &modcomdlg32, name: "GetOpenFileNameW"}
	procCommDlgExtendedError = lazyProc{dll: &modcomdlg32, name: "CommDlgExtendedError"}
)

func GetOpenFileName(ofn *OPENFILENAME) bool {
	ret, _, _ := procGetOpenFileName.Call(
		uintptr(unsafe.Pointer(ofn)))

	return ret != 0
}

func GetSaveFileName(ofn *OPENFILENAME) bool {
	ret, _, _ := procGetSaveFileName.Call(
		uintptr(unsafe.Pointer(ofn)))

	return ret != 0
}

func CommDlgExtendedError() uint {
	ret, _, _ := procCommDlgExtendedError.Call()

	return uint(ret)
}
