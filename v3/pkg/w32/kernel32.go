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
	modkernel32 = lazyDLL{name: "kernel32.dll"}

	procGetModuleHandle            = lazyProc{dll: &modkernel32, name: "GetModuleHandleW"}
	procMulDiv                     = lazyProc{dll: &modkernel32, name: "MulDiv"}
	procGetConsoleWindow           = lazyProc{dll: &modkernel32, name: "GetConsoleWindow"}
	procGetCurrentThread           = lazyProc{dll: &modkernel32, name: "GetCurrentThread"}
	procGetCurrentThreadId         = lazyProc{dll: &modkernel32, name: "GetCurrentThreadId"}
	procGetLogicalDrives           = lazyProc{dll: &modkernel32, name: "GetLogicalDrives"}
	procGetLogicalDriveStrings     = lazyProc{dll: &modkernel32, name: "GetLogicalDriveStringsW"}
	procGetUserDefaultLCID         = lazyProc{dll: &modkernel32, name: "GetUserDefaultLCID"}
	procLstrlen                    = lazyProc{dll: &modkernel32, name: "lstrlenW"}
	procLstrcpy                    = lazyProc{dll: &modkernel32, name: "lstrcpyW"}
	procGlobalAlloc                = lazyProc{dll: &modkernel32, name: "GlobalAlloc"}
	procGlobalFree                 = lazyProc{dll: &modkernel32, name: "GlobalFree"}
	procGlobalLock                 = lazyProc{dll: &modkernel32, name: "GlobalLock"}
	procGlobalUnlock               = lazyProc{dll: &modkernel32, name: "GlobalUnlock"}
	procMoveMemory                 = lazyProc{dll: &modkernel32, name: "RtlMoveMemory"}
	procFindResource               = lazyProc{dll: &modkernel32, name: "FindResourceW"}
	procSizeofResource             = lazyProc{dll: &modkernel32, name: "SizeofResource"}
	procLockResource               = lazyProc{dll: &modkernel32, name: "LockResource"}
	procLoadResource               = lazyProc{dll: &modkernel32, name: "LoadResource"}
	procGetLastError               = lazyProc{dll: &modkernel32, name: "GetLastError"}
	procOpenProcess                = lazyProc{dll: &modkernel32, name: "OpenProcess"}
	procTerminateProcess           = lazyProc{dll: &modkernel32, name: "TerminateProcess"}
	procCloseHandle                = lazyProc{dll: &modkernel32, name: "CloseHandle"}
	procCreateToolhelp32Snapshot   = lazyProc{dll: &modkernel32, name: "CreateToolhelp32Snapshot"}
	procModule32First              = lazyProc{dll: &modkernel32, name: "Module32FirstW"}
	procModule32Next               = lazyProc{dll: &modkernel32, name: "Module32NextW"}
	procGetSystemTimes             = lazyProc{dll: &modkernel32, name: "GetSystemTimes"}
	procGetConsoleScreenBufferInfo = lazyProc{dll: &modkernel32, name: "GetConsoleScreenBufferInfo"}
	procSetConsoleTextAttribute    = lazyProc{dll: &modkernel32, name: "SetConsoleTextAttribute"}
	procGetDiskFreeSpaceEx         = lazyProc{dll: &modkernel32, name: "GetDiskFreeSpaceExW"}
	procGetProcessTimes            = lazyProc{dll: &modkernel32, name: "GetProcessTimes"}
	procSetSystemTime              = lazyProc{dll: &modkernel32, name: "SetSystemTime"}
	procGetSystemTime              = lazyProc{dll: &modkernel32, name: "GetSystemTime"}
)

func GetModuleHandle(modulename string) HINSTANCE {
	var mn uintptr
	if modulename == "" {
		mn = 0
	} else {
		mn = uintptr(unsafe.Pointer(syscall.StringToUTF16Ptr(modulename)))
	}
	ret, _, _ := procGetModuleHandle.Call(mn)
	return HINSTANCE(ret)
}

func GetApplicationHandle() HINSTANCE {
	ret, _, _ := procGetModuleHandle.Call(0)
	return ret
}

func MulDiv(number, numerator, denominator int) int {
	ret, _, _ := procMulDiv.Call(
		uintptr(number),
		uintptr(numerator),
		uintptr(denominator))

	return int(ret)
}

func GetConsoleWindow() HWND {
	ret, _, _ := procGetConsoleWindow.Call()

	return HWND(ret)
}

func GetCurrentThread() HANDLE {
	ret, _, _ := procGetCurrentThread.Call()

	return HANDLE(ret)
}

func GetCurrentThreadId() HANDLE {
	ret, _, _ := procGetCurrentThreadId.Call()

	return HANDLE(ret)
}

func GetLogicalDrives() uint32 {
	ret, _, _ := procGetLogicalDrives.Call()

	return uint32(ret)
}

func GetUserDefaultLCID() uint32 {
	ret, _, _ := procGetUserDefaultLCID.Call()

	return uint32(ret)
}

func Lstrlen(lpString *uint16) int {
	ret, _, _ := procLstrlen.Call(uintptr(unsafe.Pointer(lpString)))

	return int(ret)
}

func Lstrcpy(buf []uint16, lpString *uint16) {
	procLstrcpy.Call(
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(unsafe.Pointer(lpString)))
}

func GlobalAlloc(uFlags uint, dwBytes uint32) HGLOBAL {
	ret, _, _ := procGlobalAlloc.Call(
		uintptr(uFlags),
		uintptr(dwBytes))

	if ret == 0 {
		panic("GlobalAlloc failed")
	}

	return HGLOBAL(ret)
}

func GlobalFree(hMem HGLOBAL) {
	ret, _, _ := procGlobalFree.Call(uintptr(hMem))

	if ret != 0 {
		panic("GlobalFree failed")
	}
}

func GlobalLock(hMem HGLOBAL) unsafe.Pointer {
	ret, _, _ := procGlobalLock.Call(uintptr(hMem))

	if ret == 0 {
		panic("GlobalLock failed")
	}

	return unsafe.Pointer(ret)
}

func GlobalUnlock(hMem HGLOBAL) bool {
	ret, _, _ := procGlobalUnlock.Call(uintptr(hMem))

	return ret != 0
}

func MoveMemory(destination, source unsafe.Pointer, length uint32) {
	procMoveMemory.Call(
		uintptr(unsafe.Pointer(destination)),
		uintptr(source),
		uintptr(length))
}

func FindResource(hModule HMODULE, lpName, lpType *uint16) (HRSRC, error) {
	ret, _, _ := procFindResource.Call(
		uintptr(hModule),
		uintptr(unsafe.Pointer(lpName)),
		uintptr(unsafe.Pointer(lpType)))

	if ret == 0 {
		return 0, syscall.GetLastError()
	}

	return HRSRC(ret), nil
}

func SizeofResource(hModule HMODULE, hResInfo HRSRC) uint32 {
	ret, _, _ := procSizeofResource.Call(
		uintptr(hModule),
		uintptr(hResInfo))

	if ret == 0 {
		panic("SizeofResource failed")
	}

	return uint32(ret)
}

func LockResource(hResData HGLOBAL) unsafe.Pointer {
	ret, _, _ := procLockResource.Call(uintptr(hResData))

	if ret == 0 {
		panic("LockResource failed")
	}

	return unsafe.Pointer(ret)
}

func LoadResource(hModule HMODULE, hResInfo HRSRC) HGLOBAL {
	ret, _, _ := procLoadResource.Call(
		uintptr(hModule),
		uintptr(hResInfo))

	if ret == 0 {
		panic("LoadResource failed")
	}

	return HGLOBAL(ret)
}

func GetLastError() uint32 {
	ret, _, _ := procGetLastError.Call()
	return uint32(ret)
}

func OpenProcess(desiredAccess uint32, inheritHandle bool, processId uint32) HANDLE {
	inherit := 0
	if inheritHandle {
		inherit = 1
	}

	ret, _, _ := procOpenProcess.Call(
		uintptr(desiredAccess),
		uintptr(inherit),
		uintptr(processId))
	return HANDLE(ret)
}

func TerminateProcess(hProcess HANDLE, uExitCode uint) bool {
	ret, _, _ := procTerminateProcess.Call(
		uintptr(hProcess),
		uintptr(uExitCode))
	return ret != 0
}

func CloseHandle(object HANDLE) bool {
	ret, _, _ := procCloseHandle.Call(
		uintptr(object))
	return ret != 0
}

func CreateToolhelp32Snapshot(flags, processId uint32) HANDLE {
	ret, _, _ := procCreateToolhelp32Snapshot.Call(
		uintptr(flags),
		uintptr(processId))

	if ret <= 0 {
		return HANDLE(0)
	}

	return HANDLE(ret)
}

func Module32First(snapshot HANDLE, me *MODULEENTRY32) bool {
	ret, _, _ := procModule32First.Call(
		uintptr(snapshot),
		uintptr(unsafe.Pointer(me)))

	return ret != 0
}

func Module32Next(snapshot HANDLE, me *MODULEENTRY32) bool {
	ret, _, _ := procModule32Next.Call(
		uintptr(snapshot),
		uintptr(unsafe.Pointer(me)))

	return ret != 0
}

func GetSystemTimes(lpIdleTime, lpKernelTime, lpUserTime *FILETIME) bool {
	ret, _, _ := procGetSystemTimes.Call(
		uintptr(unsafe.Pointer(lpIdleTime)),
		uintptr(unsafe.Pointer(lpKernelTime)),
		uintptr(unsafe.Pointer(lpUserTime)))

	return ret != 0
}

func GetProcessTimes(hProcess HANDLE, lpCreationTime, lpExitTime, lpKernelTime, lpUserTime *FILETIME) bool {
	ret, _, _ := procGetProcessTimes.Call(
		uintptr(hProcess),
		uintptr(unsafe.Pointer(lpCreationTime)),
		uintptr(unsafe.Pointer(lpExitTime)),
		uintptr(unsafe.Pointer(lpKernelTime)),
		uintptr(unsafe.Pointer(lpUserTime)))

	return ret != 0
}

func GetConsoleScreenBufferInfo(hConsoleOutput HANDLE) *CONSOLE_SCREEN_BUFFER_INFO {
	var csbi CONSOLE_SCREEN_BUFFER_INFO
	ret, _, _ := procGetConsoleScreenBufferInfo.Call(
		uintptr(hConsoleOutput),
		uintptr(unsafe.Pointer(&csbi)))
	if ret == 0 {
		return nil
	}
	return &csbi
}

func SetConsoleTextAttribute(hConsoleOutput HANDLE, wAttributes uint16) bool {
	ret, _, _ := procSetConsoleTextAttribute.Call(
		uintptr(hConsoleOutput),
		uintptr(wAttributes))
	return ret != 0
}

func GetDiskFreeSpaceEx(dirName string) (r bool,
	freeBytesAvailable, totalNumberOfBytes, totalNumberOfFreeBytes uint64) {
	ret, _, _ := procGetDiskFreeSpaceEx.Call(
		uintptr(unsafe.Pointer(syscall.StringToUTF16Ptr(dirName))),
		uintptr(unsafe.Pointer(&freeBytesAvailable)),
		uintptr(unsafe.Pointer(&totalNumberOfBytes)),
		uintptr(unsafe.Pointer(&totalNumberOfFreeBytes)))
	return ret != 0,
		freeBytesAvailable, totalNumberOfBytes, totalNumberOfFreeBytes
}

func GetSystemTime() *SYSTEMTIME {
	var time SYSTEMTIME
	procGetSystemTime.Call(
		uintptr(unsafe.Pointer(&time)))
	return &time
}

func SetSystemTime(time *SYSTEMTIME) bool {
	ret, _, _ := procSetSystemTime.Call(
		uintptr(unsafe.Pointer(time)))
	return ret != 0
}

func GetLogicalDriveStrings(nBufferLength uint32, lpBuffer *uint16) uint32 {
	ret, _, _ := procGetLogicalDriveStrings.Call(
		uintptr(nBufferLength),
		uintptr(unsafe.Pointer(lpBuffer)),
		0)

	return uint32(ret)
}
