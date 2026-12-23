//go:build linux

package doctor

import (
	"os"
	"strings"

	"github.com/wailsapp/wails/v3/internal/doctor/packagemanager"
	"github.com/wailsapp/wails/v3/internal/operatingsystem"
	"github.com/wailsapp/wails/v3/internal/usernssandbox"
)

func getInfo() (map[string]string, bool) {
	result := make(map[string]string)

	// Check session type (X11/Wayland)
	result["XDG_SESSION_TYPE"] = getSessionType()

	// Check desktop environment
	result["Desktop Environment"] = getDesktopEnvironment()

	// Check for NVIDIA driver
	result["NVIDIA Driver"] = getNvidiaDriverInfo()

	return result, true
}

func getSessionType() string {
	sessionType := os.Getenv("XDG_SESSION_TYPE")
	if sessionType == "" {
		return "unset"
	}
	return sessionType
}

func getDesktopEnvironment() string {
	de := os.Getenv("XDG_CURRENT_DESKTOP")
	if de == "" {
		return "unset"
	}
	return de
}

func getNvidiaDriverInfo() string {
	version, err := os.ReadFile("/sys/module/nvidia/version")
	if err != nil {
		return "N/A"
	}

	versionStr := strings.TrimSpace(string(version))

	srcVersion, err := os.ReadFile("/sys/module/nvidia/srcversion")
	if err != nil {
		return versionStr
	}

	return versionStr + " (" + strings.TrimSpace(string(srcVersion)) + ")"
}

func checkPlatformDependencies(result map[string]string, ok *bool, native bool) {
	info, _ := operatingsystem.Info()

	pm := packagemanager.Find(info.ID)
	deps, _ := packagemanager.Dependencies(pm)
	for _, dep := range deps {
		var status string

		// checkCommonDependencies decides npm by running it, so npm from nvm, Volta,
		// Homebrew or a Node.js download counts (#6779). The package manager only
		// gives the install command, kept for when npm is missing. A native project
		// has no web frontend, and checkCommonDependencies says it is not needed.
		if dep.Name == "npm" {
			if !native && !dep.Installed && dep.InstallCommand != "" {
				result[dep.Name] = "not installed. Install with: " + dep.InstallCommand
			}
			continue
		}

		switch true {
		case !dep.Installed:
			if dep.Optional {
				status = "[Optional] "
			} else {
				*ok = false
			}
			status += "not installed."
			if dep.InstallCommand != "" {
				status += " Install with: " + dep.InstallCommand
			}
		case dep.Version != "":
			status = dep.Version
		}

		result[dep.Name] = status
	}

	if !native {
		// A native project draws without WebKit, unless it opens a webview.
		checkWebKitSandbox(result, ok)
	}

	checkCommonDependencies(result, ok, native)
}

// webKitSandbox is replaced in tests: the answer depends on the machine.
var webKitSandbox = func() usernssandbox.Result { return usernssandbox.Check(usernssandbox.Env{}, true) }

// checkWebKitSandbox verifies bwrap can create a user namespace, which
// WebKitGTK's sandbox needs (https://github.com/wailsapp/wails/issues/6172).
func checkWebKitSandbox(result map[string]string, ok *bool) {
	const key = "WebKit sandbox (bwrap)"
	res := webKitSandbox()
	switch {
	case res.SandboxDisabled:
		result[key] = "[Warning] " + usernssandbox.DisableEnvVar + " is set: WebKit runs without its sandbox"
	case res.Status == usernssandbox.Blocked:
		*ok = false
		result[key] = "user namespaces blocked: " + res.Message() + "\n" + res.Advice()
	case res.Status == usernssandbox.Unknown:
		result[key] = "[Warning] " + res.Message() + "\n" + res.Advice()
	}
}
