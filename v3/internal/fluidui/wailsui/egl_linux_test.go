//go:build linux && (cgo || purego || fluidui) && !gtk3 && !android && !server

package wailsui

import (
	"maps"
	"strings"
	"testing"
	"testing/fstest"
)

func TestEGLVendorSelection(t *testing.T) {
	manifest := strings.TrimPrefix(nvidiaEGL, "/")
	nvidia := &fstest.MapFile{Data: []byte("DRIVER=nvidia\n")}
	root := fstest.MapFS{
		manifest:                                 {Data: []byte(`{"ICD":{"library_path":"libEGL_nvidia.so.0"}}`)},
		"sys/class/drm/card1/device/uevent":      nvidia,
		"sys/class/drm/renderD128/device/uevent": nvidia,
		"sys/class/drm/card1-DP-1/status":        {Data: []byte("connected")},
	}
	env := map[string]string{"WAYLAND_DISPLAY": "wayland-0", "GSK_RENDERER": "gl"}
	lookup := func(key string) (string, bool) { v, ok := env[key]; return v, ok }
	if !useNvidiaEGL(root, lookup) {
		t.Fatal("did not recognize a single NVIDIA card on Wayland")
	}
	for key, value := range map[string]string{
		eglVendors: "", "__EGL_VENDOR_LIBRARY_DIRS": "/etc/custom", "GDK_BACKEND": "x11",
		"DRI_PRIME": "1", "LIBGL_ALWAYS_SOFTWARE": "1", "__NV_PRIME_RENDER_OFFLOAD": "1",
		"GSK_RENDERER": "vulkan", "WAYLAND_DISPLAY": "",
	} {
		prev, set := env[key]
		env[key] = value
		if useNvidiaEGL(root, lookup) {
			t.Errorf("changed EGL discovery with %s=%q", key, value)
		}
		if set {
			env[key] = prev
		} else {
			delete(env, key)
		}
	}
	for key, file := range map[string]*fstest.MapFile{
		manifest: nil, "sys/class/drm/card1/device/uevent": nil,
		"sys/class/drm/card2/device/uevent":      nvidia,
		"sys/class/drm/renderD129/device/uevent": {Data: []byte("DRIVER=i915\n")},
		"sys/class/drm/renderD128/device/uevent": {Data: []byte("DRIVER=nouveau\n")},
	} {
		fs := maps.Clone(root)
		if file == nil {
			delete(fs, key)
		} else {
			fs[key] = file
		}
		if useNvidiaEGL(fs, lookup) {
			t.Errorf("changed EGL discovery despite %s", key)
		}
	}
}
