// Package gpudevice configures an explicit graphics backend and verifies the
// device the renderer actually created. Application defaults require hardware.
package gpudevice

import (
	"fmt"
	"os"
	"runtime"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
)

// Info is actual device evidence captured by the pinned Ebitengine driver patch.
// Verified means the initialised backend/device passed the requested policy; it
// does not mean that a frame has completed. Frame evidence is recorded separately.
type Info struct {
	GraphicsLibrary  string `json:"graphics_library"`
	API              string `json:"api"`
	Device           string `json:"device"`
	Vendor           string `json:"vendor,omitempty"`
	VendorID         uint32 `json:"vendor_id"`
	DeviceID         uint32 `json:"device_id"`
	Software         bool   `json:"software"`
	Verified         bool   `json:"verified"`
	TestOnlySoftware bool   `json:"test_only_software"`
}

func (i Info) String() string {
	kind := "hardware"
	if i.Software {
		kind = "software rendering"
	}
	// Only DirectX fills the IDs in. Where they are not known they are left out
	// rather than printed as zeros that look like a real answer.
	ids := ""
	if i.VendorID != 0 || i.DeviceID != 0 {
		ids = fmt.Sprintf(" vendor=0x%04x device_id=0x%04x", i.VendorID, i.DeviceID)
	}
	return fmt.Sprintf("%s: %s; device=%q%s verified=%t", kind, i.API, i.Device, ids, i.Verified)
}

// Policy must be configured before RunGame and verified inside the game's first
// Update or Draw, after Ebitengine has initialised its graphics device.
type Policy struct {
	library          gpu.GraphicsLibrary
	testOnlySoftware bool
	acceptSoftware   bool
}

// SoftwareEnv allows a software driver where no GPU exists, such as a virtual
// machine. It is a person's explicit choice, so it never applies by default.
const SoftwareEnv = "WAILS_FLUIDUI_SOFTWARE"

// SoftwareRequested reports whether SoftwareEnv is set.
func SoftwareRequested() bool { return os.Getenv(SoftwareEnv) == "1" }

// SoftwareAvailable reports whether this platform has a software renderer to allow.
// macOS has none: Metal hardware is required.
func SoftwareAvailable() bool { return runtime.GOOS != "darwin" }

// SoftwareRefused is the policy turning down a software device because nobody
// allowed one, which a person can do something about.
type SoftwareRefused struct{ API, Device string }

func (e *SoftwareRefused) Error() string {
	return fmt.Sprintf("hardware GPU required, but %s initialized software device %q; automatic software fallback is refused, so set %s=1 to allow it", e.API, e.Device, SoftwareEnv)
}

// Configure chooses DirectX on Windows, Metal on macOS and iOS, and OpenGL on Linux/BSD
// and Android (OpenGL ES).
// Software drivers are allowed only when testOnlySoftware is explicitly true.
// Windows uses Direct3D 11 by default; an explicit Direct3D 12 request is retained.
func Configure(testOnlySoftware bool) (*Policy, error) {
	return configure(testOnlySoftware, false)
}

// ConfigureAccepting asks for hardware as Configure(false) does, and accepts a
// software device if that is all there is. It is for a person's standing choice on a
// machine with no GPU: unlike SoftwareEnv it selects no software driver, so the same
// choice carried to a machine with a GPU gets the GPU.
func ConfigureAccepting() (*Policy, error) { return configure(false, true) }

func configure(testOnlySoftware, acceptSoftware bool) (*Policy, error) {
	var current gpu.DebugInfo
	gpu.ReadDebugInfo(&current)
	if current.GraphicsLibrary != gpu.GraphicsLibraryUnknown {
		return nil, fmt.Errorf("GPU policy must be configured before graphics initialisation")
	}
	policy, environment, err := configuration(runtime.GOOS, testOnlySoftware, os.Getenv)
	if err != nil {
		return nil, err
	}
	if runtime.GOOS == "linux" && testOnlySoftware {
		if err := validateMesaVendor(environment["__EGL_VENDOR_LIBRARY_FILENAMES"]); err != nil {
			return nil, err
		}
	}
	for key, value := range environment {
		if err := os.Setenv(key, value); err != nil {
			return nil, fmt.Errorf("configure GPU driver: %w", err)
		}
	}
	policy.acceptSoftware = acceptSoftware
	return policy, nil
}

// DriverVariables are what choosing a driver sets in this process's environment. A
// program started from here inherits them, and with them this process's choice.
var DriverVariables = []string{"EBITENGINE_GRAPHICS_LIBRARY", "EBITENGINE_DIRECTX", "LIBGL_ALWAYS_SOFTWARE", "GALLIUM_DRIVER",
	"__GLX_VENDOR_LIBRARY_NAME", "__EGL_VENDOR_LIBRARY_FILENAMES", "__NV_PRIME_RENDER_OFFLOAD"}

func configuration(goos string, testOnlySoftware bool, getenv func(string) string) (*Policy, map[string]string, error) {
	p := &Policy{testOnlySoftware: testOnlySoftware}
	env := map[string]string{}
	var desired string
	switch goos {
	case "windows":
		p.library, desired = gpu.GraphicsLibraryDirectX, "directx"
	case "darwin", "ios":
		if testOnlySoftware {
			return nil, nil, fmt.Errorf("--test-only-software is unsupported on Apple platforms; Metal hardware is required")
		}
		p.library, desired = gpu.GraphicsLibraryMetal, "metal"
	case "linux", "freebsd", "netbsd", "android":
		p.library, desired = gpu.GraphicsLibraryOpenGL, "opengl"
	default:
		return nil, nil, fmt.Errorf("verified GPU devices are unsupported on %s", goos)
	}
	requested := getenv("EBITENGINE_GRAPHICS_LIBRARY")
	if requested == "" {
		requested = getenv("EBITEN_GRAPHICS_LIBRARY")
	}
	if requested != "" && requested != "auto" && requested != desired {
		return nil, nil, fmt.Errorf("GPU policy requires %s on %s; unset conflicting graphics library %q", desired, goos, requested)
	}
	env["EBITENGINE_GRAPHICS_LIBRARY"] = desired
	if goos == "windows" {
		directx := getenv("EBITENGINE_DIRECTX")
		if directx == "" {
			directx = getenv("EBITEN_DIRECTX")
		}
		version := false
		for _, option := range strings.Split(directx, ",") {
			option = strings.TrimSpace(option)
			if option == "warp" && !testOnlySoftware {
				return nil, nil, fmt.Errorf("hardware GPU required: WARP was requested by the environment; use --test-only-software only for explicit software tests")
			}
			if strings.HasPrefix(option, "version=") {
				version = true
				if option != "version=11" && option != "version=12" {
					return nil, nil, fmt.Errorf("unsupported DirectX option %q: expected version=11 or version=12", option)
				}
			}
		}
		if testOnlySoftware {
			directx = "version=11,warp"
		} else if !version {
			directx = strings.Trim(directx+",version=11", ",")
		}
		env["EBITENGINE_DIRECTX"] = directx
	} else if p.library == gpu.GraphicsLibraryOpenGL {
		if testOnlySoftware {
			env["LIBGL_ALWAYS_SOFTWARE"] = "true"
			env["GALLIUM_DRIVER"] = "llvmpipe"
			if goos == "linux" {
				// Mesa software knobs do not affect a proprietary NVIDIA GLVND
				// context. Select Mesa itself before the graphics loop starts.
				env["__GLX_VENDOR_LIBRARY_NAME"] = "mesa"
				env["__EGL_VENDOR_LIBRARY_FILENAMES"] = "/usr/share/glvnd/egl_vendor.d/50_mesa.json"
				env["__NV_PRIME_RENDER_OFFLOAD"] = "0"
			}
		} else {
			value := strings.ToLower(getenv("LIBGL_ALWAYS_SOFTWARE"))
			if value == "true" || value == "1" || value == "yes" || softwareName(getenv("GALLIUM_DRIVER")) || softwareName(getenv("MESA_LOADER_DRIVER_OVERRIDE")) {
				return nil, nil, fmt.Errorf("hardware GPU required: software Mesa driver requested by environment; use --test-only-software only for explicit software tests")
			}
		}
	}
	return p, env, nil
}

func validateMesaVendor(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("--test-only-software requires Mesa EGL vendor configuration %q: %w", path, err)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("Mesa EGL vendor configuration is not a regular file: %s", path)
	}
	return nil
}

// GraphicsLibrary must also be passed to ebiten.RunGameOptions so backend
// selection cannot silently fall back to another API if initialisation fails.
func (p *Policy) GraphicsLibrary() gpu.GraphicsLibrary { return p.library }

// RequiresHardware reports whether a software device would be rejected.
func (p *Policy) RequiresHardware() bool { return !p.testOnlySoftware && !p.acceptSoftware }

// Verify reads actual driver evidence. It never substitutes a requested driver
// name, OS display-adapter listing, or environment variable for the live device.
func (p *Policy) Verify() (Info, error) {
	var d gpu.DebugInfo
	gpu.ReadDebugInfo(&d)
	info := Info{
		GraphicsLibrary:  d.GraphicsLibrary.String(),
		API:              d.GraphicsDevice.API,
		Device:           d.GraphicsDevice.Description,
		Vendor:           d.GraphicsDevice.Vendor,
		VendorID:         d.GraphicsDevice.VendorID,
		DeviceID:         d.GraphicsDevice.DeviceID,
		Software:         d.GraphicsDevice.Software || softwareName(d.GraphicsDevice.Description),
		TestOnlySoftware: p.testOnlySoftware,
	}
	if err := p.validate(info, d.GraphicsDevice.Known); err != nil {
		return info, err
	}
	info.Verified = true
	return info, nil
}

func (p *Policy) validate(info Info, known bool) error {
	if info.GraphicsLibrary != p.library.String() {
		return fmt.Errorf("GPU initialisation did not select required backend %s (actual %s)", p.library, info.GraphicsLibrary)
	}
	if !known || strings.TrimSpace(info.Device) == "" {
		return fmt.Errorf("GPU device could not be verified for %s; refusing to run without actual driver evidence", info.GraphicsLibrary)
	}
	validAPI := info.API == p.library.String()
	if p.library == gpu.GraphicsLibraryDirectX {
		validAPI = info.API == "Direct3D 11" || info.API == "Direct3D 12"
	}
	if !validAPI {
		return fmt.Errorf("GPU device evidence does not match backend %s (device API %q)", info.GraphicsLibrary, info.API)
	}
	if info.Software && !p.testOnlySoftware && !p.acceptSoftware {
		return &SoftwareRefused{API: info.API, Device: info.Device}
	}
	if !info.Software && p.testOnlySoftware {
		return fmt.Errorf("--test-only-software requested a software driver, but %s initialized hardware device %q", info.API, info.Device)
	}
	return nil
}

func softwareName(name string) bool {
	name = strings.ToLower(name)
	for _, marker := range []string{"llvmpipe", "softpipe", "swrast", "software", "swiftshader", "lavapipe", "gdi generic", "basic render", "mesa x11", "swr ("} {
		if strings.Contains(name, marker) {
			return true
		}
	}
	return false
}
