//go:build linux && (cgo || purego || fluidui) && !gtk3 && !android && !server

package wailsui

import (
	"io/fs"
	"os"
	"strconv"
	"strings"
	"sync"
)

const (
	eglVendors = "__EGL_VENDOR_LIBRARY_FILENAMES"
	nvidiaEGL  = "/usr/share/glvnd/egl_vendor.d/10_nvidia.json"
)

// GLVND normally opens every vendor at the first EGL call. On a Wayland
// desktop with only NVIDIA hardware this can load Mesa and LLVM just to
// enumerate devices. Restrict discovery only for that unambiguous case.
func selectEGLVendor() func() {
	if !useNvidiaEGL(os.DirFS("/"), os.LookupEnv) || os.Setenv(eglVendors, nvidiaEGL) != nil {
		return nil
	}
	// GLVND keeps its vendor list. Once GTK has created the GL context,
	// avoid passing our temporary selection to child processes.
	return sync.OnceFunc(func() {
		if os.Getenv(eglVendors) == nvidiaEGL {
			_ = os.Unsetenv(eglVendors)
		}
	})
}

func useNvidiaEGL(root fs.FS, lookup func(string) (string, bool)) bool {
	display, _ := lookup("WAYLAND_DISPLAY")
	backend, _ := lookup("GDK_BACKEND")
	renderer, _ := lookup("GSK_RENDERER")
	if display == "" || backend != "" && backend != "wayland" || renderer != "gl" {
		return false
	}
	for _, key := range []string{eglVendors, "__EGL_VENDOR_LIBRARY_DIRS", "__GLX_VENDOR_LIBRARY_NAME",
		"__NV_PRIME_RENDER_OFFLOAD", "__NV_PRIME_RENDER_OFFLOAD_PROVIDER", "DRI_PRIME",
		"LIBGL_ALWAYS_SOFTWARE", "GALLIUM_DRIVER", "MESA_LOADER_DRIVER_OVERRIDE", "GBM_BACKEND"} {
		if _, set := lookup(key); set {
			return false
		}
	}
	// Include render-only GPUs. Any unknown device or missing driver
	// evidence leaves normal EGL discovery intact.
	entries, err := fs.ReadDir(root, "sys/class/drm")
	if err != nil {
		return false
	}
	var cards, renders int
	for _, entry := range entries {
		name := entry.Name()
		if number, ok := strings.CutPrefix(name, "card"); ok {
			if _, err := strconv.ParseUint(number, 10, 32); err != nil {
				continue // connectors such as card1-DP-1
			}
			cards++
		} else if strings.HasPrefix(name, "renderD") {
			renders++
		} else {
			continue
		}
		device, err := fs.ReadFile(root, "sys/class/drm/"+name+"/device/uevent")
		if err != nil || !strings.Contains("\n"+string(device), "\nDRIVER=nvidia\n") {
			return false
		}
	}
	if cards != 1 || renders != 1 {
		return false
	}
	manifest, err := fs.Stat(root, strings.TrimPrefix(nvidiaEGL, "/"))
	return err == nil && manifest.Mode().IsRegular() && manifest.Size() > 0
}
