//go:build windows

package winsetup

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	comctl32            = windows.NewLazySystemDLL("comctl32.dll")
	taskDialogIndirect  = comctl32.NewProc("TaskDialogIndirect")
	user32              = windows.NewLazySystemDLL("user32.dll")
	sendMessage         = user32.NewProc("SendMessageW")
	shBrowseForFolder   = shell32.NewProc("SHBrowseForFolderW")
	shGetPathFromIDList = shell32.NewProc("SHGetPathFromIDListW")
	coTaskMemFree       = ole32.NewProc("CoTaskMemFree")
	dialogCallback      uintptr
	running             *setupWizard              // the one wizard the callback serves
	iconResource                     = uintptr(1) // the icon group setupbuild gives the program
	buttonInstall       int32        = 1001
	buttonFolder        int32        = 1002
)

// setupWizard is the installer's window: one task dialog that goes from the welcome
// page to progress and on to the end, as NSIS's pages do.
type setupWizard struct {
	config    Config
	payload   []byte
	folders   Folders
	directory string
	// keep holds what the dialog's pointers point at while it is up.
	keep     [][]byte
	texts    []*uint16
	pages    map[string][]byte
	page     string
	accepted bool // the license, when there is one
	run      bool // start the application at the end
	done     atomic.Int64
	total    atomic.Int64
	started  atomic.Bool
	finished atomic.Bool
	failure  atomic.Value // error
}

func wizard(config Config, payload []byte, directory string, f Folders) int {
	if err := taskDialogIndirect.Find(); err != nil {
		// Without Common Controls 6 there is no task dialog: install as /S would, and
		// say so in the boxes Windows has.
		if message(config.ProductName, "Install "+config.ProductName+" in "+directory+"?", windows.MB_OKCANCEL|windows.MB_ICONQUESTION) != idOK {
			return 1
		}
		if err := install(config, payload, directory, f, nil); err != nil {
			message(config.ProductName, err.Error(), windows.MB_OK|windows.MB_ICONERROR)
			return 2
		}
		return 0
	}
	_ = windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED) // the folder picker's
	w := &setupWizard{config: config, payload: payload, directory: directory, folders: f, run: true, pages: map[string][]byte{}}
	running = w
	if dialogCallback == 0 {
		dialogCallback = syscall.NewCallback(dialogEvent)
	}
	w.page = "welcome"
	config0 := w.build("welcome")
	var pressed int32
	hr, _, _ := taskDialogIndirect.Call(uintptr(unsafe.Pointer(&config0[0])), uintptr(unsafe.Pointer(&pressed)), 0, 0)
	if hr != 0 {
		message(config.ProductName, "Setup could not show its window.", windows.MB_OK|windows.MB_ICONERROR)
		return 2
	}
	switch w.page {
	case "done":
		if w.run {
			_ = launch(join(w.directory, config.Executable))
		}
		return 0
	case "failed":
		return 2
	}
	return 1 // cancelled before anything was installed
}

func (w *setupWizard) text(value string) uintptr {
	if value == "" {
		return 0
	}
	p, _ := windows.UTF16PtrFromString(value)
	w.texts = append(w.texts, p)
	return uintptr(unsafe.Pointer(p))
}

func (w *setupWizard) welcomeContent() string {
	content := w.config.ProductName + " will be installed in:\n" + w.directory
	if w.config.License != "" {
		content += "\n\nRead the <a href=\"license\">license</a> first: installing it means you accept it."
	}
	return content
}

// build lays out one page's TASKDIALOGCONFIG.
func (w *setupWizard) build(page string) []byte {
	module, _ := moduleHandle()
	c := dialogConfig{
		Instance: module, Title: w.text(w.config.ProductName + " Setup"), MainIcon: iconResource,
		Flags:    tdfAllowCancellation | tdfCanBeMinimized | tdfSizeToContent | tdfEnableHyperlinks,
		Callback: dialogCallback, Width: 0,
	}
	version := w.config.ProductName
	if w.config.Version != "" {
		version += " " + w.config.Version
	}
	var buttons []dialogButton
	switch page {
	case "welcome":
		c.Instruction = w.text("Install " + version)
		c.Content = w.text(w.welcomeContent())
		buttons = []dialogButton{{ID: buttonInstall, Text: w.text("&Install")}, {ID: buttonFolder, Text: w.text("Change &folder…")}}
		c.CommonButtons = tdcbfCancel
		c.DefaultButton = buttonInstall
		if w.config.License != "" {
			c.Verification = w.text("I &accept the license")
		}
	case "progress":
		c.Instruction = w.text("Installing " + version)
		c.Content = w.text("Copying files to " + w.directory)
		c.Flags = tdfShowProgressBar | tdfCallbackTimer | tdfCanBeMinimized | tdfSizeToContent
		c.CommonButtons = tdcbfCancel
	case "done":
		c.Instruction = w.text(w.config.ProductName + " is installed")
		c.Content = w.text("It is in " + w.directory + ".")
		c.Verification = w.text("&Run " + w.config.ProductName + " now")
		c.Flags |= tdfVerificationChecked
		c.CommonButtons = tdcbfClose
	case "failed":
		c.Instruction = w.text(w.config.ProductName + " was not installed")
		if err, _ := w.failure.Load().(error); err != nil {
			c.Content = w.text(err.Error())
		}
		c.CommonButtons = tdcbfClose
	}
	if len(buttons) > 0 {
		raw := dialogButtons(buttons)
		w.keep = append(w.keep, raw)
		c.Buttons, c.ButtonCount = uintptr(unsafe.Pointer(&raw[0])), uint32(len(buttons))
	}
	raw := c.bytes()
	w.keep = append(w.keep, raw)
	w.pages[page] = raw
	return raw
}

func moduleHandle() (uintptr, error) {
	var module windows.Handle
	err := windows.GetModuleHandleEx(0, nil, &module)
	return uintptr(module), err
}

func send(hwnd uintptr, message uint32, wParam, lParam uintptr) uintptr {
	result, _, _ := sendMessage.Call(hwnd, uintptr(message), wParam, lParam)
	return result
}

func (w *setupWizard) navigate(hwnd uintptr, page string) {
	w.page = page
	raw := w.build(page)
	send(hwnd, tdmNavigatePage, 0, uintptr(unsafe.Pointer(&raw[0])))
}

func dialogEvent(hwnd, notification, wParam, lParam, _ uintptr) uintptr {
	w := running
	if w == nil {
		return 0
	}
	switch notification {
	case tdnCreated, tdnNavigated:
		switch w.page {
		case "welcome":
			if w.config.License != "" && !w.accepted {
				send(hwnd, tdmEnableButton, uintptr(buttonInstall), 0)
			}
		case "progress":
			send(hwnd, tdmEnableButton, idCancel, 0) // half an install is worse than either
			send(hwnd, tdmSetProgressBarRange, 0, 1000<<16)
			if w.started.CompareAndSwap(false, true) {
				go w.install()
			}
		}
	case tdnVerificationClicked:
		switch w.page {
		case "welcome":
			w.accepted = wParam != 0
			send(hwnd, tdmEnableButton, uintptr(buttonInstall), wParam)
		case "done":
			w.run = wParam != 0
		}
	case tdnHyperlinkClicked:
		w.showLicense()
	case tdnTimer:
		if w.page != "progress" {
			break
		}
		if total := w.total.Load(); total > 0 {
			send(hwnd, tdmSetProgressBarPos, uintptr(w.done.Load()*1000/total), 0)
		}
		if w.finished.Load() {
			if w.failure.Load() != nil {
				w.navigate(hwnd, "failed")
			} else {
				w.navigate(hwnd, "done")
			}
		}
	case tdnButtonClicked:
		switch int32(wParam) {
		case buttonFolder:
			if folder, ok := pickFolder(hwnd, w.config.ProductName, w.directory); ok {
				w.directory = folder
				content := w.text(w.welcomeContent())
				send(hwnd, tdmSetElementText, tdeContent, content)
			}
			return sFalse
		case buttonInstall:
			w.navigate(hwnd, "progress")
			return sFalse
		case idCancel:
			if w.page == "progress" {
				return sFalse
			}
		}
	}
	return 0
}

func (w *setupWizard) install() {
	err := install(w.config, w.payload, w.directory, w.folders, func(done, total int64) {
		w.done.Store(done)
		w.total.Store(total)
	})
	if err != nil {
		w.failure.Store(err)
	}
	w.finished.Store(true)
}

// showLicense opens the license in what opens such a file, which shows any length of
// it, and RTF as well as text.
func (w *setupWizard) showLicense() {
	archive, err := zip.NewReader(bytes.NewReader(w.payload), int64(len(w.payload)))
	if err != nil {
		return
	}
	for _, file := range archive.File {
		if file.Name != w.config.License {
			continue
		}
		path := filepath.Join(os.TempDir(), w.config.ProductName+" license"+filepath.Ext(file.Name))
		if extract(file, path, func(int64) {}) == nil {
			_ = open(path)
		}
	}
}

// browseInfo is BROWSEINFOW, which is not packed.
type browseInfo struct {
	Owner       uintptr
	Root        uintptr
	DisplayName *uint16
	Title       *uint16
	Flags       uint32
	Callback    uintptr
	Param       uintptr
	Image       int32
}

// pickFolder asks for the folder to install in. The product's own folder is put
// inside the one picked, unless it is already its name, as installers do.
func pickFolder(owner uintptr, product, current string) (string, bool) {
	name := make([]uint16, windows.MAX_PATH)
	title, _ := windows.UTF16PtrFromString("Choose where to install " + product)
	const returnFolders, newStyle = 0x0001, 0x0040
	info := browseInfo{Owner: owner, DisplayName: &name[0], Title: title, Flags: returnFolders | newStyle}
	list, _, _ := shBrowseForFolder.Call(uintptr(unsafe.Pointer(&info)))
	if list == 0 {
		return "", false
	}
	defer coTaskMemFree.Call(list)
	path := make([]uint16, 32768)
	if ok, _, _ := shGetPathFromIDList.Call(list, uintptr(unsafe.Pointer(&path[0]))); ok == 0 {
		return "", false
	}
	folder := windows.UTF16ToString(path)
	last := filepath.Base(current)
	if !strings.EqualFold(filepath.Base(folder), last) {
		folder = join(folder, last)
	}
	return folder, true
}
