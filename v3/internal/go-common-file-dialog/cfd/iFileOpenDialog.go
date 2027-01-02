//go:build windows
// +build windows

package cfd

import (
	"syscall"
	"unsafe"

	"github.com/go-ole/go-ole"
	"github.com/wailsapp/wails/v3/internal/uuid"
)

var (
	fileOpenDialogCLSID = ole.NewGUID("{DC1C5A9C-E88A-4dde-A5A1-60F82A20AEF7}")
	fileOpenDialogIID   = ole.NewGUID("{d57c7288-d4ad-4768-be02-9d969532d960}")
)

// iFileOpenDialogCOM mirrors the native COM object header (vtable pointer only).
// Go-side state must live in the wrapper struct iFileOpenDialog so we never
// overwrite native C++ object memory past offset 0.
type iFileOpenDialogCOM struct {
	vtbl *iFileOpenDialogVtbl
}

type iFileOpenDialog struct {
	obj                *iFileOpenDialogCOM
	parentWindowHandle uintptr
}

type iFileOpenDialogVtbl struct {
	iFileDialogVtbl

	GetResults       uintptr // func (ppenum **IShellItemArray) HRESULT
	GetSelectedItems uintptr
}

func newIFileOpenDialog() (*iFileOpenDialog, error) {
	unknown, err := ole.CreateInstance(fileOpenDialogCLSID, fileOpenDialogIID)
	if err != nil {
		return nil, err
	}
	return &iFileOpenDialog{
		obj: (*iFileOpenDialogCOM)(unsafe.Pointer(unknown)),
	}, nil
}

func (fileOpenDialog *iFileOpenDialog) Show() error {
	return fileOpenDialog.obj.vtbl.show(unsafe.Pointer(fileOpenDialog.obj), fileOpenDialog.parentWindowHandle)
}

func (fileOpenDialog *iFileOpenDialog) SetParentWindowHandle(hwnd uintptr) {
	fileOpenDialog.parentWindowHandle = hwnd
}

func (fileOpenDialog *iFileOpenDialog) ShowAndGetResult() (string, error) {
	isMultiselect, err := fileOpenDialog.isMultiselect()
	if err != nil {
		return "", err
	}
	if isMultiselect {
		// We should panic as this error is caused by the developer using the library
		panic("use ShowAndGetResults for open multiple files dialog")
	}
	if err := fileOpenDialog.Show(); err != nil {
		return "", err
	}
	return fileOpenDialog.GetResult()
}

func (fileOpenDialog *iFileOpenDialog) ShowAndGetResults() ([]string, error) {
	isMultiselect, err := fileOpenDialog.isMultiselect()
	if err != nil {
		return nil, err
	}
	if !isMultiselect {
		// We should panic as this error is caused by the developer using the library
		panic("use ShowAndGetResult for open single file dialog")
	}
	if err := fileOpenDialog.Show(); err != nil {
		return nil, err
	}
	return fileOpenDialog.GetResults()
}

func (fileOpenDialog *iFileOpenDialog) SetTitle(title string) error {
	return fileOpenDialog.obj.vtbl.setTitle(unsafe.Pointer(fileOpenDialog.obj), title)
}

func (fileOpenDialog *iFileOpenDialog) GetResult() (string, error) {
	isMultiselect, err := fileOpenDialog.isMultiselect()
	if err != nil {
		return "", err
	}
	if isMultiselect {
		// We should panic as this error is caused by the developer using the library
		panic("use GetResults for open multiple files dialog")
	}
	return fileOpenDialog.obj.vtbl.getResultString(unsafe.Pointer(fileOpenDialog.obj))
}

func (fileOpenDialog *iFileOpenDialog) Release() error {
	return fileOpenDialog.obj.vtbl.release(unsafe.Pointer(fileOpenDialog.obj))
}

func (fileOpenDialog *iFileOpenDialog) SetDefaultFolder(defaultFolderPath string) error {
	return fileOpenDialog.obj.vtbl.setDefaultFolder(unsafe.Pointer(fileOpenDialog.obj), defaultFolderPath)
}

func (fileOpenDialog *iFileOpenDialog) SetFolder(defaultFolderPath string) error {
	return fileOpenDialog.obj.vtbl.setFolder(unsafe.Pointer(fileOpenDialog.obj), defaultFolderPath)
}

func (fileOpenDialog *iFileOpenDialog) SetFileFilters(filter []FileFilter) error {
	return fileOpenDialog.obj.vtbl.setFileTypes(unsafe.Pointer(fileOpenDialog.obj), filter)
}

func (fileOpenDialog *iFileOpenDialog) SetRole(role string) error {
	return fileOpenDialog.obj.vtbl.setClientGuid(unsafe.Pointer(fileOpenDialog.obj), StringToUUID(role))
}

// This should only be callable when the user asks for a multi select because
// otherwise they will be given the Dialog interface which does not expose this function.
func (fileOpenDialog *iFileOpenDialog) GetResults() ([]string, error) {
	isMultiselect, err := fileOpenDialog.isMultiselect()
	if err != nil {
		return nil, err
	}
	if !isMultiselect {
		// We should panic as this error is caused by the developer using the library
		panic("use GetResult for open single file dialog")
	}
	return fileOpenDialog.obj.vtbl.getResultsStrings(unsafe.Pointer(fileOpenDialog.obj))
}

func (fileOpenDialog *iFileOpenDialog) SetDefaultExtension(defaultExtension string) error {
	return fileOpenDialog.obj.vtbl.setDefaultExtension(unsafe.Pointer(fileOpenDialog.obj), defaultExtension)
}

func (fileOpenDialog *iFileOpenDialog) SetFileName(initialFileName string) error {
	return fileOpenDialog.obj.vtbl.setFileName(unsafe.Pointer(fileOpenDialog.obj), initialFileName)
}

func (fileOpenDialog *iFileOpenDialog) SetSelectedFileFilterIndex(index uint) error {
	return fileOpenDialog.obj.vtbl.setSelectedFileFilterIndex(unsafe.Pointer(fileOpenDialog.obj), index)
}

func (fileOpenDialog *iFileOpenDialog) setPickFolders(pickFolders bool) error {
	const FosPickfolders = 0x20
	if pickFolders {
		return fileOpenDialog.obj.vtbl.addOption(unsafe.Pointer(fileOpenDialog.obj), FosPickfolders)
	}
	return fileOpenDialog.obj.vtbl.removeOption(unsafe.Pointer(fileOpenDialog.obj), FosPickfolders)
}

const FosAllowMultiselect = 0x200

func (fileOpenDialog *iFileOpenDialog) isMultiselect() (bool, error) {
	options, err := fileOpenDialog.obj.vtbl.getOptions(unsafe.Pointer(fileOpenDialog.obj))
	if err != nil {
		return false, err
	}
	return options&FosAllowMultiselect != 0, nil
}

func (fileOpenDialog *iFileOpenDialog) setIsMultiselect(isMultiselect bool) error {
	if isMultiselect {
		return fileOpenDialog.obj.vtbl.addOption(unsafe.Pointer(fileOpenDialog.obj), FosAllowMultiselect)
	}
	return fileOpenDialog.obj.vtbl.removeOption(unsafe.Pointer(fileOpenDialog.obj), FosAllowMultiselect)
}

func (vtbl *iFileOpenDialogVtbl) getResults(objPtr unsafe.Pointer) (*iShellItemArray, error) {
	var shellItemArray *iShellItemArray
	ret, _, _ := syscall.SyscallN(vtbl.GetResults,
		uintptr(objPtr),
		uintptr(unsafe.Pointer(&shellItemArray)))
	return shellItemArray, hresultToError(ret)
}

func (vtbl *iFileOpenDialogVtbl) getResultsStrings(objPtr unsafe.Pointer) ([]string, error) {
	shellItemArray, err := vtbl.getResults(objPtr)
	if err != nil {
		return nil, err
	}
	if shellItemArray == nil {
		return nil, ErrorCancelled
	}
	defer shellItemArray.vtbl.release(unsafe.Pointer(shellItemArray))
	count, err := shellItemArray.vtbl.getCount(unsafe.Pointer(shellItemArray))
	if err != nil {
		return nil, err
	}
	results := make([]string, 0, count)
	for i := uint32(0); i < count; i++ {
		newItem, err := shellItemArray.vtbl.getItemAt(unsafe.Pointer(shellItemArray), uintptr(i))
		if err != nil {
			return nil, err
		}
		results = append(results, newItem)
	}
	return results, nil
}

func StringToUUID(str string) *ole.GUID {
	return ole.NewGUID(uuid.NewSHA1(uuid.Nil, []byte(str)).String())
}
