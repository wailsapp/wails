package gpudevice

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
)

func TestHardwarePolicyRejectsSoftwareAndUnverifiedDevices(t *testing.T) {
	p := &Policy{library: gpu.GraphicsLibraryDirectX}
	hardware := Info{GraphicsLibrary: "DirectX", API: "Direct3D 11", Device: "AMD Radeon Graphics", VendorID: 0x1002, DeviceID: 0x164e}
	if err := p.validate(hardware, true); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name  string
		info  Info
		known bool
	}{
		{"software adapter", Info{GraphicsLibrary: "DirectX", API: "Direct3D 11", Device: "Microsoft Basic Render Driver", Software: true}, true},
		{"unknown device", hardware, false},
		{"backend fallback", Info{GraphicsLibrary: "OpenGL", API: "OpenGL", Device: "AMD Radeon"}, true},
		{"stale metadata", Info{GraphicsLibrary: "DirectX", API: "OpenGL", Device: "AMD Radeon"}, true},
		{"empty description", Info{GraphicsLibrary: "DirectX", API: "Direct3D 11"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := p.validate(tc.info, tc.known); err == nil {
				t.Fatal("unverified or software device accepted as hardware")
			}
		})
	}
	p.testOnlySoftware = true
	if err := p.validate(hardware, true); err == nil {
		t.Fatal("software test silently used hardware")
	}
	warp := Info{GraphicsLibrary: "DirectX", API: "Direct3D 11", Device: "Microsoft Basic Render Driver", Software: true}
	if err := p.validate(warp, true); err != nil {
		t.Fatal(err)
	}
}

func TestExplicitHardwareAndSoftwareConfiguration(t *testing.T) {
	for _, tc := range []struct {
		name        string
		goos        string
		software    bool
		env         map[string]string
		wantLibrary gpu.GraphicsLibrary
		wantDirectX string
		wantError   string
	}{
		{name: "Windows hardware default", goos: "windows", wantLibrary: gpu.GraphicsLibraryDirectX, wantDirectX: "version=11"},
		{name: "explicit D3D12", goos: "windows", env: map[string]string{"EBITENGINE_DIRECTX": "version=12,debug"}, wantLibrary: gpu.GraphicsLibraryDirectX, wantDirectX: "version=12,debug"},
		{name: "explicit WARP test", goos: "windows", software: true, wantLibrary: gpu.GraphicsLibraryDirectX, wantDirectX: "version=11,warp"},
		{name: "implicit WARP rejected", goos: "windows", env: map[string]string{"EBITENGINE_DIRECTX": "version=11,warp"}, wantError: "hardware GPU required"},
		{name: "spaced WARP rejected", goos: "windows", env: map[string]string{"EBITENGINE_DIRECTX": "version=11, warp "}, wantError: "hardware GPU required"},
		{name: "legacy WARP rejected", goos: "windows", env: map[string]string{"EBITEN_DIRECTX": "warp"}, wantError: "hardware GPU required"},
		{name: "wrong API rejected", goos: "windows", env: map[string]string{"EBITENGINE_GRAPHICS_LIBRARY": "opengl"}, wantError: "conflicting"},
		{name: "wrong D3D version", goos: "windows", env: map[string]string{"EBITENGINE_DIRECTX": "version=10"}, wantError: "unsupported"},
		{name: "macOS Metal", goos: "darwin", wantLibrary: gpu.GraphicsLibraryMetal},
		{name: "macOS software rejected", goos: "darwin", software: true, wantError: "unsupported"},
		{name: "Linux hardware", goos: "linux", wantLibrary: gpu.GraphicsLibraryOpenGL},
		{name: "Linux software test", goos: "linux", software: true, wantLibrary: gpu.GraphicsLibraryOpenGL},
		{name: "Linux implicit llvmpipe", goos: "linux", env: map[string]string{"GALLIUM_DRIVER": "llvmpipe"}, wantError: "hardware GPU required"},
		{name: "Linux implicit software", goos: "linux", env: map[string]string{"LIBGL_ALWAYS_SOFTWARE": "true"}, wantError: "hardware GPU required"},
		{name: "Linux software disabled", goos: "linux", env: map[string]string{"LIBGL_ALWAYS_SOFTWARE": "false"}, wantLibrary: gpu.GraphicsLibraryOpenGL},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, env, err := configuration(tc.goos, tc.software, func(key string) string { return tc.env[key] })
			if tc.wantError != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantError) {
					t.Fatalf("error=%v, want %q", err, tc.wantError)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if p.GraphicsLibrary() != tc.wantLibrary || env["EBITENGINE_DIRECTX"] != tc.wantDirectX {
				t.Fatalf("unexpected configuration: %+v env=%v", p, env)
			}
			if tc.software && tc.goos == "linux" && (env["LIBGL_ALWAYS_SOFTWARE"] != "true" || env["GALLIUM_DRIVER"] != "llvmpipe") {
				t.Fatalf("Linux software test did not explicitly select llvmpipe: %v", env)
			}
		})
	}
}

func TestSoftwareRendererNames(t *testing.T) {
	for _, name := range []string{"llvmpipe (LLVM 18.1)", "softpipe", "Microsoft Basic Render Driver", "ANGLE (Google, Vulkan SwiftShader)", "GDI Generic", "Mesa X11", "Software Rasterizer"} {
		if !softwareName(name) {
			t.Errorf("software renderer undetected: %s", name)
		}
	}
	for _, name := range []string{"AMD Radeon Graphics", "NVIDIA GeForce RTX 4080", "Mesa Intel(R) UHD Graphics", "Apple M3"} {
		if softwareName(name) {
			t.Errorf("hardware renderer classified as software: %s", name)
		}
	}
}

func TestLinuxSoftwareSelectsMesaDespiteNVIDIAEnvironment(t *testing.T) {
	nvidia := map[string]string{
		"__GLX_VENDOR_LIBRARY_NAME":      "nvidia",
		"__EGL_VENDOR_LIBRARY_FILENAMES": "/usr/share/glvnd/egl_vendor.d/10_nvidia.json",
		"__NV_PRIME_RENDER_OFFLOAD":      "1",
	}
	getenv := func(key string) string { return nvidia[key] }
	_, env, err := configuration("linux", true, getenv)
	if err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]string{
		"LIBGL_ALWAYS_SOFTWARE":          "true",
		"GALLIUM_DRIVER":                 "llvmpipe",
		"__GLX_VENDOR_LIBRARY_NAME":      "mesa",
		"__EGL_VENDOR_LIBRARY_FILENAMES": "/usr/share/glvnd/egl_vendor.d/50_mesa.json",
		"__NV_PRIME_RENDER_OFFLOAD":      "0",
	} {
		if env[key] != want {
			t.Errorf("%s=%q, want %q", key, env[key], want)
		}
	}
	_, hardware, err := configuration("linux", false, getenv)
	if err != nil {
		t.Fatal(err)
	}
	for key := range nvidia {
		if _, changed := hardware[key]; changed {
			t.Errorf("hardware policy modified vendor routing: %s", key)
		}
	}
}

func TestMesaVendorMustBeRegularFile(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "50_mesa.json")
	if err := validateMesaVendor(path); err == nil {
		t.Fatal("missing vendor configuration accepted")
	}
	if err := validateMesaVendor(directory); err == nil {
		t.Fatal("vendor configuration directory accepted")
	}
	if err := os.WriteFile(path, []byte(`{"file_format_version":"1.0.0","ICD":{"library_path":"libEGL_mesa.so.0"}}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := validateMesaVendor(path); err != nil {
		t.Fatal(err)
	}
}

// A mode offered to customers is not named as if it were for tests.
func TestInfoNamesSoftwareRenderingPlainly(t *testing.T) {
	got := Info{API: "Direct3D 11", Device: "Microsoft Basic Render Driver", Software: true, Verified: true}.String()
	if !strings.HasPrefix(got, "software rendering: Direct3D 11") || strings.Contains(strings.ToLower(got), "test") {
		t.Fatalf("%q", got)
	}
}

func TestInfoLeavesOutIDsItDoesNotKnow(t *testing.T) {
	unknown := Info{API: "OpenGL", Device: "Mesa", Verified: true}.String()
	if strings.Contains(unknown, "vendor=") || strings.Contains(unknown, "device_id=") {
		t.Fatalf("zero IDs printed: %q", unknown)
	}
	known := Info{API: "Direct3D 11", Device: "GPU", VendorID: 0x10de, DeviceID: 0x2684, Verified: true}.String()
	if !strings.Contains(known, "vendor=0x10de device_id=0x2684") {
		t.Fatalf("IDs missing: %q", known)
	}
}
