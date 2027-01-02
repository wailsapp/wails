//go:build windows
// +build windows

package cfd

import (
	"unsafe"

	"github.com/go-ole/go-ole"
)

var (
	saveFileDialogCLSID = ole.NewGUID("{C0B4E2F3-BA21-4773-8DBA-335EC946EB8B}")
	saveFileDialogIID   = ole.NewGUID("{84bccd23-5fde-4cdb-aea4-af64b83d78ab}")
)

// iFileSaveDialogCOM mirrors the native COM object header (vtable pointer only).
// Go-side state must live in the wrapper struct iFileSaveDialog so we never
// overwrite native C++ object memory past offset 0.
type iFileSaveDialogCOM struct {
	vtbl *iFileSaveDialogVtbl
}

type iFileSaveDialog struct {
	obj                *iFileSaveDialogCOM
	parentWindowHandle uintptr
}

type iFileSaveDialogVtbl struct {
	iFileDialogVtbl

	SetSaveAsItem          uintptr
	SetProperties          uintptr
	SetCollectedProperties uintptr
	GetProperties          uintptr
	ApplyProperties        uintptr
}

func newIFileSaveDialog() (*iFileSaveDialog, error) {
	unknown, err := ole.CreateInstance(saveFileDialogCLSID, saveFileDialogIID)
	if err != nil {
		return nil, err
	}
	return &iFileSaveDialog{
		obj: (*iFileSaveDialogCOM)(unsafe.Pointer(unknown)),
	}, nil
}

func (fileSaveDialog *iFileSaveDialog) Show() error {
	return fileSaveDialog.obj.vtbl.show(unsafe.Pointer(fileSaveDialog.obj), fileSaveDialog.parentWindowHandle)
}

func (fileSaveDialog *iFileSaveDialog) SetParentWindowHandle(hwnd uintptr) {
	fileSaveDialog.parentWindowHandle = hwnd
}

func (fileSaveDialog *iFileSaveDialog) ShowAndGetResult() (string, error) {
	if err := fileSaveDialog.Show(); err != nil {
		return "", err
	}
	return fileSaveDialog.GetResult()
}

func (fileSaveDialog *iFileSaveDialog) SetTitle(title string) error {
	return fileSaveDialog.obj.vtbl.setTitle(unsafe.Pointer(fileSaveDialog.obj), title)
}

func (fileSaveDialog *iFileSaveDialog) GetResult() (string, error) {
	return fileSaveDialog.obj.vtbl.getResultString(unsafe.Pointer(fileSaveDialog.obj))
}

func (fileSaveDialog *iFileSaveDialog) Release() error {
	return fileSaveDialog.obj.vtbl.release(unsafe.Pointer(fileSaveDialog.obj))
}

func (fileSaveDialog *iFileSaveDialog) SetDefaultFolder(defaultFolderPath string) error {
	return fileSaveDialog.obj.vtbl.setDefaultFolder(unsafe.Pointer(fileSaveDialog.obj), defaultFolderPath)
}

func (fileSaveDialog *iFileSaveDialog) SetFolder(defaultFolderPath string) error {
	return fileSaveDialog.obj.vtbl.setFolder(unsafe.Pointer(fileSaveDialog.obj), defaultFolderPath)
}

func (fileSaveDialog *iFileSaveDialog) SetFileFilters(filter []FileFilter) error {
	return fileSaveDialog.obj.vtbl.setFileTypes(unsafe.Pointer(fileSaveDialog.obj), filter)
}

func (fileSaveDialog *iFileSaveDialog) SetRole(role string) error {
	return fileSaveDialog.obj.vtbl.setClientGuid(unsafe.Pointer(fileSaveDialog.obj), StringToUUID(role))
}

func (fileSaveDialog *iFileSaveDialog) SetDefaultExtension(defaultExtension string) error {
	return fileSaveDialog.obj.vtbl.setDefaultExtension(unsafe.Pointer(fileSaveDialog.obj), defaultExtension)
}

func (fileSaveDialog *iFileSaveDialog) SetFileName(initialFileName string) error {
	return fileSaveDialog.obj.vtbl.setFileName(unsafe.Pointer(fileSaveDialog.obj), initialFileName)
}

func (fileSaveDialog *iFileSaveDialog) SetSelectedFileFilterIndex(index uint) error {
	return fileSaveDialog.obj.vtbl.setSelectedFileFilterIndex(unsafe.Pointer(fileSaveDialog.obj), index)
}
