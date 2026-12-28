package main

import (
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"github.com/wailsapp/wails/v3/internal/fileexplorer"
)

// reveal shows a file selected in the system's file manager, or a folder open in it.
// Asking takes longer than a frame, and a request nothing answers opens the folder.
func (r *projectRunner) reveal(path string) {
	if info, err := os.Stat(path); err != nil {
		r.show(filepath.Dir(path))
		return
	} else if info.IsDir() && filepath.Ext(path) != ".app" {
		r.show(path)
		return
	}
	go func() {
		if selectInFileManager(path) != nil {
			_ = openWithSystem(filepath.Dir(path))
		}
	}()
}

// selectInFileManager selects path. fileexplorer cannot do this on Linux, where it
// starts the file manager with the path, which opens the file instead, nor on Windows
// in a folder Explorer has not shown yet.
func selectInFileManager(path string) error {
	switch runtime.GOOS {
	case "linux":
		return exec.Command("dbus-send", fileManagerRequest(path)...).Run()
	case "windows":
		return selectFileOnWindows(path)
	case "darwin":
		// fileexplorer opens a folder rather than selecting it, and a .app is one: that
		// would start the app.
		return exec.Command("open", "-R", path).Run()
	}
	return fileexplorer.OpenFileManager(path, true)
}

// fileManagerRequest asks for org.freedesktop.FileManager1, which Thunar, Nautilus,
// Nemo, Dolphin and others answer.
func fileManagerRequest(path string) []string {
	location := url.URL{Scheme: "file", Path: path}
	return []string{"--session", "--print-reply", "--reply-timeout=3000", "--dest=org.freedesktop.FileManager1", "--type=method_call",
		"/org/freedesktop/FileManager1", "org.freedesktop.FileManager1.ShowItems", "array:string:" + location.String(), "string:"}
}
