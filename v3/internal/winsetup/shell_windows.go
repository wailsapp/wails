//go:build windows

package winsetup

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

var (
	ole32            = windows.NewLazySystemDLL("ole32.dll")
	shell32          = windows.NewLazySystemDLL("shell32.dll")
	coCreateInstance = ole32.NewProc("CoCreateInstance")
	shChangeNotify   = shell32.NewProc("SHChangeNotify")
)

// folders are the known folders for the scope, as SetShellVarContext all (machine) or
// current (user) gives NSIS them.
func folders(machine bool) (Folders, error) {
	known := func(id *windows.KNOWNFOLDERID) (string, error) {
		return windows.KnownFolderPath(id, windows.KF_FLAG_CREATE)
	}
	var f Folders
	var err error
	if f.ProgramFiles, err = known(windows.FOLDERID_ProgramFiles); err != nil {
		return f, err
	}
	if f.LocalAppData, err = known(windows.FOLDERID_LocalAppData); err != nil {
		return f, err
	}
	startMenu, desktop, appData := windows.FOLDERID_Programs, windows.FOLDERID_Desktop, windows.FOLDERID_RoamingAppData
	if machine {
		startMenu, desktop, appData = windows.FOLDERID_CommonPrograms, windows.FOLDERID_PublicDesktop, windows.FOLDERID_ProgramData
	}
	if f.StartMenu, err = known(startMenu); err != nil {
		return f, err
	}
	if f.Desktop, err = known(desktop); err != nil {
		return f, err
	}
	f.AppData, err = known(appData)
	return f, err
}

// computer is this Windows' major version and native machine.
func computer() (uint32, uint16) {
	version := windows.RtlGetVersion()
	var process, native uint16
	if err := windows.IsWow64Process2(windows.CurrentProcess(), &process, &native); err != nil {
		// Before Windows 10 1511 there is no IsWow64Process2: an old Windows, which
		// Supports turns down by its version.
		return version.MajorVersion, 0
	}
	return version.MajorVersion, native
}

// Shell links are made through the shell's own IShellLinkW, as NSIS's CreateShortcut
// does, so they resolve as any other shortcut does.
var (
	clsidShellLink   = windows.GUID{Data1: 0x00021401, Data4: [8]byte{0xc0, 0, 0, 0, 0, 0, 0, 0x46}}
	iidIShellLinkW   = windows.GUID{Data1: 0x000214f9, Data4: [8]byte{0xc0, 0, 0, 0, 0, 0, 0, 0x46}}
	iidIPersistFile  = windows.GUID{Data1: 0x0000010b, Data4: [8]byte{0xc0, 0, 0, 0, 0, 0, 0, 0x46}}
	clsctxInproc     = uintptr(1)
	shellLinkSetPath = 20 // IShellLinkW vtable slots, after IUnknown's three
	shellLinkSetDir  = 9
	shellLinkSetIcon = 17
	persistFileSave  = 6 // IPersistFile: IUnknown 3, GetClassID, IsDirty, Load, Save
	unknownQuery     = 0
	unknownRelease   = 2
)

// comCall calls a method of a COM object by its place in the object's vtable.
func comCall(object unsafe.Pointer, slot int, args ...uintptr) uintptr {
	vtable := *(*unsafe.Pointer)(object)
	method := *(*uintptr)(unsafe.Add(vtable, uintptr(slot)*unsafe.Sizeof(uintptr(0))))
	result, _, _ := syscall.SyscallN(method, append([]uintptr{uintptr(object)}, args...)...)
	return result
}

func makeShortcut(s Shortcut) error {
	if err := os.MkdirAll(filepath.Dir(s.Path), 0o755); err != nil {
		return err
	}
	runtime.LockOSThread() // COM is set up for a thread, and the link is made on it
	defer runtime.UnlockOSThread()
	switch err := windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED); err {
	case nil, syscall.Errno(1): // S_FALSE: this thread had it already
		defer windows.CoUninitialize()
	case syscall.Errno(0x80010106): // RPC_E_CHANGED_MODE: it has COM another way, which serves
	default:
		return fmt.Errorf("start COM: %w", err)
	}
	var link unsafe.Pointer
	if hr, _, _ := coCreateInstance.Call(uintptr(unsafe.Pointer(&clsidShellLink)), 0, clsctxInproc, uintptr(unsafe.Pointer(&iidIShellLinkW)), uintptr(unsafe.Pointer(&link))); hr != 0 {
		return fmt.Errorf("make a shell link: 0x%08x", hr)
	}
	defer comCall(link, unknownRelease)
	text := func(value string) uintptr {
		p, _ := windows.UTF16PtrFromString(value)
		return uintptr(unsafe.Pointer(p))
	}
	target, directory := text(s.Target), text(s.Directory)
	if hr := comCall(link, shellLinkSetPath, target); hr != 0 {
		return fmt.Errorf("shortcut target: 0x%08x", hr)
	}
	comCall(link, shellLinkSetDir, directory)
	comCall(link, shellLinkSetIcon, target, 0)
	var file unsafe.Pointer
	if hr := comCall(link, unknownQuery, uintptr(unsafe.Pointer(&iidIPersistFile)), uintptr(unsafe.Pointer(&file))); hr != 0 {
		return fmt.Errorf("save a shell link: 0x%08x", hr)
	}
	defer comCall(file, unknownRelease)
	if hr := comCall(file, persistFileSave, text(s.Path), 1); hr != 0 {
		return fmt.Errorf("save %s: 0x%08x", s.Path, hr)
	}
	return nil
}

func rootKey(root string) registry.Key {
	if root == "HKLM" {
		return registry.LOCAL_MACHINE
	}
	return registry.CURRENT_USER
}

// The 64-bit view, as SetRegView 64.
const view = registry.WOW64_64KEY

func writeValues(values []Value) error {
	for _, v := range values {
		key, _, err := registry.CreateKey(rootKey(v.Root), v.Key, registry.SET_VALUE|view)
		if err != nil {
			return fmt.Errorf("%s\\%s: %w", v.Root, v.Key, err)
		}
		if v.IsDWord {
			err = key.SetDWordValue(v.Name, v.DWord)
		} else {
			err = key.SetStringValue(v.Name, v.Text)
		}
		key.Close()
		if err != nil {
			return fmt.Errorf("%s\\%s %s: %w", v.Root, v.Key, v.Name, err)
		}
	}
	return nil
}

func readValue(root, path, name string) string {
	key, err := registry.OpenKey(rootKey(root), path, registry.QUERY_VALUE|view)
	if err != nil {
		return ""
	}
	defer key.Close()
	value, _, _ := key.GetStringValue(name)
	return value
}

// deleteTree removes a key with everything under it, as DeleteRegKey does.
func deleteTree(root registry.Key, path string) {
	key, err := registry.OpenKey(root, path, registry.ENUMERATE_SUB_KEYS|view)
	if err == nil {
		names, _ := key.ReadSubKeyNames(-1)
		key.Close()
		for _, name := range names {
			deleteTree(root, path+`\`+name)
		}
	}
	_ = registry.DeleteKey(root, path)
}

func removeRegistry(r Removal) {
	for _, restore := range r.Restore {
		previous := readValue(r.Root, restore.Key, restore.Backup)
		_ = writeValues([]Value{{Root: r.Root, Key: restore.Key, Text: previous}})
	}
	for _, key := range r.Keys {
		deleteTree(rootKey(r.Root), key)
	}
}

// associationsChanged tells Explorer to read the associations again.
func associationsChanged() {
	const assocChanged, idList = 0x08000000, 0
	shChangeNotify.Call(assocChanged, idList, 0, 0)
}

// open hands a file or program to the shell, as a double-click would.
func open(file string) error {
	path, err := windows.UTF16PtrFromString(file)
	if err != nil {
		return err
	}
	verb, _ := windows.UTF16PtrFromString("open")
	return windows.ShellExecute(0, verb, path, nil, nil, windows.SW_SHOWNORMAL)
}

// launch starts the installed application as the person who signed in, not as the
// administrator the installer may be running as: Explorer starts it.
func launch(exe string) error {
	explorer, err := windows.UTF16PtrFromString("explorer.exe")
	if err != nil {
		return err
	}
	argument, err := windows.UTF16PtrFromString(`"` + exe + `"`)
	if err != nil {
		return err
	}
	return windows.ShellExecute(0, nil, explorer, argument, nil, windows.SW_SHOWNORMAL)
}

// message shows a message box, when there is someone to see it.
func message(title, text string, flags uint32) int32 {
	t, _ := windows.UTF16PtrFromString(title)
	m, _ := windows.UTF16PtrFromString(text)
	result, _ := windows.MessageBox(0, m, t, flags)
	return result
}
