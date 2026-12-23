//go:build windows

package winsetup

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/windows"
)

// Main runs the installer, or the uninstaller, that this program was made as. It
// returns the exit code. It is called from main, on the program's first thread.
func Main() int {
	runtime.LockOSThread() // the dialogs live on the thread that made them
	defer runtime.UnlockOSThread()
	config, payload, err := resources()
	if err != nil {
		message("Setup", "This installer is damaged: "+err.Error(), windows.MB_OK|windows.MB_ICONERROR)
		return 2
	}
	args := ParseCommandLine(windows.UTF16PtrToString(windows.GetCommandLine()))
	major, machine := computer()
	if ok, code, why := config.Supports(major, machine); !ok {
		if !args.Silent {
			message(config.ProductName, why, windows.MB_OK|windows.MB_ICONERROR)
		}
		return code
	}
	if config.Uninstaller {
		return uninstallMain(config, args)
	}
	return installMain(config, payload, args)
}

func resources() (Config, []byte, error) {
	var config Config
	read := func(name string) ([]byte, error) {
		info, err := windows.FindResource(0, name, windows.RT_RCDATA)
		if err != nil {
			return nil, err
		}
		return windows.LoadResourceData(0, info)
	}
	data, err := read(ResourceConfig)
	if err != nil {
		return config, nil, fmt.Errorf("no configuration: %w", err)
	}
	if err := json.Unmarshal(data, &config); err != nil {
		return config, nil, err
	}
	if err := config.Validate(); err != nil {
		return config, nil, err
	}
	var payload []byte
	if !config.Uninstaller {
		if payload, err = read(ResourcePayload); err != nil {
			return config, nil, fmt.Errorf("no files: %w", err)
		}
	}
	return config, payload, nil
}

func installMain(config Config, payload []byte, args Arguments) int {
	f, err := folders(config.Machine())
	if err != nil {
		return fail(config, args, err)
	}
	directory := args.Directory
	if directory == "" {
		directory = config.DefaultDirectory(f)
	}
	if args.Silent {
		if err := install(config, payload, directory, f, nil); err != nil {
			return 2
		}
		return 0
	}
	return wizard(config, payload, directory, f)
}

func fail(config Config, args Arguments, err error) int {
	if !args.Silent {
		message(config.ProductName, err.Error(), windows.MB_OK|windows.MB_ICONERROR)
	}
	return 2
}

// errInUse is a file Windows will not let go of, which is the application running.
type errInUse struct{ product string }

func (e errInUse) Error() string {
	return "Close " + e.product + ", then try again."
}

func inUse(err error) bool {
	return errors.Is(err, windows.ERROR_SHARING_VIOLATION) || errors.Is(err, windows.ERROR_ACCESS_DENIED) || errors.Is(err, windows.ERROR_LOCK_VIOLATION)
}

// install does what the stock script's install section does, in its order: the
// WebView2 runtime if it is wanted, the files, the shortcuts, the associations and the
// uninstaller's entry. progress, if any, is told each file's bytes as they are written.
func install(config Config, payload []byte, directory string, f Folders, progress func(done, total int64)) error {
	archive, err := zip.NewReader(bytes.NewReader(payload), int64(len(payload)))
	if err != nil {
		return fmt.Errorf("read the installer's files: %w", err)
	}
	var total, done int64
	for _, file := range archive.File {
		total += int64(file.UncompressedSize64)
	}
	if config.WebView2 && !webView2Installed(config) {
		if err := runWebView2(archive); err != nil {
			return err
		}
	}
	if err := os.MkdirAll(directory, 0o755); err != nil {
		return err
	}
	for _, file := range archive.File {
		target, ok := PayloadTarget(directory, file.Name)
		if !ok || strings.HasSuffix(file.Name, "/") {
			done += int64(file.UncompressedSize64)
			continue
		}
		if err := extract(file, target, func(n int64) {
			done += n
			if progress != nil {
				progress(done, total)
			}
		}); err != nil {
			if inUse(err) {
				return errInUse{config.ProductName}
			}
			return fmt.Errorf("%s: %w", file.Name, err)
		}
	}
	for _, shortcut := range config.Shortcuts(directory, f) {
		if err := makeShortcut(shortcut); err != nil {
			return err
		}
	}
	if len(config.Associations)+len(config.Protocols) > 0 {
		previous := map[string]string{}
		for _, a := range config.Associations {
			ext := "." + strings.TrimPrefix(a.Ext, ".")
			previous[ext] = readValue(config.root(), `Software\Classes\`+ext, "")
		}
		if err := writeValues(config.AssociationValues(directory, previous)); err != nil {
			return err
		}
		associationsChanged()
	}
	return writeValues(config.UninstallValues(directory, uint32((total+1023)/1024)))
}

func extract(file *zip.File, target string, wrote func(int64)) error {
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	source, err := file.Open()
	if err != nil {
		return err
	}
	defer source.Close()
	out, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
	if err != nil {
		return err
	}
	buffer := make([]byte, 256<<10)
	for {
		n, readErr := source.Read(buffer)
		if n > 0 {
			if _, err := out.Write(buffer[:n]); err != nil {
				out.Close()
				return err
			}
			wrote(int64(n))
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			out.Close()
			return readErr
		}
	}
	return out.Close()
}

// webView2Installed looks where wails.webview2runtime does: the machine-wide key, and
// for an install by a user the user's own.
func webView2Installed(config Config) bool {
	const client = `{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}`
	if readValue("HKLM", `SOFTWARE\WOW6432Node\Microsoft\EdgeUpdate\Clients\`+client, "pv") != "" {
		return true
	}
	return !config.Machine() && readValue("HKCU", `Software\Microsoft\EdgeUpdate\Clients\`+client, "pv") != ""
}

func runWebView2(archive *zip.Reader) error {
	for _, file := range archive.File {
		if file.Name != WebView2Entry {
			continue
		}
		folder, err := os.MkdirTemp("", "webview2bootstrapper")
		if err != nil {
			return err
		}
		defer os.RemoveAll(folder)
		path := filepath.Join(folder, "MicrosoftEdgeWebview2Setup.exe")
		if err := extract(file, path, func(int64) {}); err != nil {
			return err
		}
		// As NSIS's ExecWait: the bootstrapper's own result does not stop the install,
		// which Windows 11 and an updated Windows 10 do not need it for.
		if err := exec.Command(path, "/silent", "/install").Run(); err != nil {
			var exit *exec.ExitError
			if !errors.As(err, &exit) {
				return fmt.Errorf("start the WebView2 runtime's installer: %w", err)
			}
		}
		return nil
	}
	return nil
}

func uninstallMain(config Config, args Arguments) int {
	self, err := os.Executable()
	if err != nil {
		return fail(config, args, err)
	}
	if args.From == "" {
		// A program cannot delete itself while it runs, so as NSIS's does, the
		// uninstaller starts a copy of itself from a temporary folder and leaves: the
		// copy can remove the folder only once this one has gone.
		return relaunch(self, filepath.Dir(self), args)
	}
	defer deleteLater(self)
	if !args.Silent && message(config.ProductName, "Remove "+config.ProductName+" from this computer?", windows.MB_YESNO|windows.MB_ICONQUESTION) != idYes {
		return 1
	}
	f, err := folders(config.Machine())
	if err != nil {
		return fail(config, args, err)
	}
	if err := uninstall(config, args.From, f); err != nil {
		return fail(config, args, err)
	}
	if !args.Silent {
		message(config.ProductName, config.ProductName+" was removed from this computer.", windows.MB_OK|windows.MB_ICONINFORMATION)
	}
	return 0
}

func relaunch(self, directory string, args Arguments) int {
	data, err := os.ReadFile(self)
	if err != nil {
		return 2
	}
	copy, err := os.CreateTemp("", "Un_*.exe")
	if err != nil {
		return 2
	}
	_, err = copy.Write(data)
	if closeErr := copy.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(copy.Name())
		return 2
	}
	line := ""
	if args.Silent {
		line = "/S "
	}
	command := exec.Command(copy.Name())
	command.Dir = filepath.Dir(copy.Name()) // not the install folder, which it removes
	command.SysProcAttr = &syscall.SysProcAttr{CmdLine: `"` + copy.Name() + `" ` + line + "/_?=" + directory}
	if err := command.Start(); err != nil {
		os.Remove(copy.Name())
		return 2
	}
	_ = command.Process.Release()
	return 0
}

// deleteLater removes the temporary copy once it has exited.
func deleteLater(self string) {
	command := exec.Command("cmd.exe")
	command.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NO_WINDOW, CmdLine: `cmd.exe /c ping -n 3 127.0.0.1 >nul & del /f /q "` + self + `"`}
	_ = command.Start()
}

// uninstall does what the stock script's uninstall section does: stop if the
// application is running, then remove its folder, its WebView2 data, its shortcuts and
// what it wrote to the registry.
func uninstall(config Config, directory string, f Folders) error {
	exe := join(directory, config.Executable)
	if err := os.Remove(exe); err != nil && !errors.Is(err, os.ErrNotExist) {
		if inUse(err) {
			return fmt.Errorf("Close %s, then uninstall it again.", config.ProductName)
		}
		return err
	}
	_ = os.RemoveAll(join(f.AppData, config.Executable))
	// The uninstaller that started this copy may take a moment to leave, and its file
	// with it.
	var err error
	for range 50 {
		if err = os.RemoveAll(directory); err == nil || !inUse(err) {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if err != nil {
		return err
	}
	if config.Machine() {
		_ = os.Remove(join(f.ProgramFiles, config.CompanyName)) // only if nothing else of the company's is there
	}
	for _, shortcut := range config.AllShortcuts(f) {
		_ = os.Remove(shortcut)
	}
	removeRegistry(config.Removal())
	if len(config.Associations)+len(config.Protocols) > 0 {
		associationsChanged()
	}
	return nil
}
