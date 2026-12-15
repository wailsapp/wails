package setupui

import (
	"errors"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/internal/doctor"
	"github.com/wailsapp/wails/v3/internal/setupwizard"
)

// Fixture is a backend with made-up answers, for tests and pictures: it installs
// nothing, writes nothing and opens no terminal. Scenario chooses what it finds:
// "" finds everything installed, "missing" finds GTK and npm missing, "docker"
// finds Docker running with no image, "pulling" finds the image downloading, and
// "keys" finds GPG keys on the machine, and "savefail" cannot save the defaults.
type Fixture struct {
	Scenario string

	mu       sync.Mutex
	Calls    []string
	defaults setupwizard.GlobalDefaults
	signing  setupwizard.SigningDefaults
	finished bool
}

// NewFixture is a fixture backend for scenario.
func NewFixture(scenario string) *Fixture {
	f := &Fixture{Scenario: scenario, defaults: setupwizard.DefaultGlobalDefaults()}
	f.defaults.Author.Name = "Ada Lovelace"
	return f
}

func (f *Fixture) call(name string) {
	f.mu.Lock()
	f.Calls = append(f.Calls, name)
	f.mu.Unlock()
}

// Called lists the methods called, in order.
func (f *Fixture) Called() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.Calls...)
}

func (f *Fixture) State() setupwizard.WizardState {
	f.call("State")
	return setupwizard.WizardState{System: setupwizard.SystemInfo{
		OS: "linux", Arch: "amd64", WailsVersion: "v3.2.0-nightly.20261123", GoVersion: "go1.27.4",
		HomeDir: "/home/ada", OSName: "Fedora Linux", OSVersion: "43", GitName: "Ada Lovelace", GitEmail: "ada@example.com",
		Details: &doctor.SystemReport{Name: "Fedora Linux", Version: "43", Architecture: "amd64",
			CPU: "AMD Ryzen 9 3950X 16-Core Processor", GPU: "AD104 [GeForce RTX 4070 SUPER] (NVIDIA Corporation)", Memory: "64GB",
			Extras: map[string]string{"Desktop Environment": "KDE", "XDG_SESSION_TYPE": "wayland"}},
	}}
}

func (f *Fixture) CheckDependencies() []setupwizard.DependencyStatus {
	f.call("CheckDependencies")
	deps := []setupwizard.DependencyStatus{
		{Name: "gcc", Installed: true, Status: "installed", Required: true, Version: "15.2.1"},
		{Name: "pkg-config", Installed: true, Status: "installed", Required: true, Version: "2.3.0"},
		{Name: "gtk4", Installed: true, Status: "installed", Required: true, Version: "4.20.1"},
		{Name: "webkitgtk-6.0", Installed: true, Status: "installed", Required: true, Version: "2.50.1"},
		{Name: "npm", Installed: true, Status: "installed", Required: true, Version: "11.6.2"},
		{Name: "docker", Installed: true, Status: "installed", Required: false, ImageBuilt: false},
	}
	if f.Scenario == "missing" {
		deps[2] = setupwizard.DependencyStatus{Name: "gtk4", Status: "not_installed", Required: true,
			Message: "Required for desktop windows", InstallCommand: "sudo dnf install gtk4-devel", HelpURL: "https://v3.wails.io/getting-started/installation"}
		deps[3] = setupwizard.DependencyStatus{Name: "webkitgtk-6.0", Status: "not_installed", Required: true,
			Message: "Required for the webview", InstallCommand: "sudo dnf install webkitgtk6.0-devel"}
		deps[4] = setupwizard.DependencyStatus{Name: "npm", Status: "not_installed", Required: true,
			Message: "Required to build web frontends", HelpURL: "https://nodejs.org/en/download"}
	}
	return deps
}

func (f *Fixture) CheckMobileDependencies(ios, android bool) []setupwizard.DependencyStatus {
	f.call("CheckMobileDependencies")
	if ios {
		return []setupwizard.DependencyStatus{{Name: "Xcode", Status: "installed", Installed: true, Required: true, Version: "26.1"}}
	}
	return []setupwizard.DependencyStatus{
		{Name: "Java (JDK 17+)", Status: "installed", Installed: true, Required: true, Version: "21.0.13.1"},
		{Name: "Android SDK", Status: "installed", Installed: true, Required: true, Version: "/home/ada/Android/Sdk"},
		{Name: "Android NDK", Status: "needs_config", Required: true, Message: "Installed, but ANDROID_NDK_HOME is not set",
			ConfigCommand: "export ANDROID_NDK_HOME=$HOME/Android/Sdk/ndk/27.0.12077973"},
		{Name: "Android Emulator", Status: "not_installed", Required: false,
			Message: "No virtual device (AVD) exists yet — create one in Android Studio or with avdmanager", InstallCommand: "sdkmanager emulator"},
	}
}

func (f *Fixture) InstallDependency(command string) setupwizard.InstallResponse {
	f.call("InstallDependency")
	return setupwizard.InstallResponse{Success: true}
}

func (f *Fixture) docker() setupwizard.DockerStatus {
	status := setupwizard.DockerStatus{Installed: true, Running: true, ImageName: "ghcr.io/wailsapp/wails-cross", PullStatus: "idle"}
	switch f.Scenario {
	case "pulling":
		status.PullStatus, status.PullProgress, status.PullMessage = "pulling", 42, "Downloading"
	case "built":
		status.ImageBuilt = true
	case "nodocker":
		status = setupwizard.DockerStatus{PullStatus: "idle"}
	case "stopped":
		status.Running = false
	case "failed":
		status.PullStatus, status.PullError = "error", "pull access denied"
	}
	return status
}

func (f *Fixture) Docker() setupwizard.DockerStatus {
	f.call("Docker")
	return f.docker()
}

func (f *Fixture) DockerProgress() setupwizard.DockerStatus { return f.docker() }

func (f *Fixture) StartDockerPull() { f.call("StartDockerPull") }

func (f *Fixture) DockerLogs() string {
	f.call("DockerLogs")
	return "Error response from daemon: pull access denied"
}

func (f *Fixture) Defaults() (setupwizard.GlobalDefaults, error) {
	f.call("Defaults")
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.defaults, nil
}

func (f *Fixture) SaveDefaults(d setupwizard.GlobalDefaults) (string, error) {
	f.call("SaveDefaults")
	if f.Scenario == "savefail" {
		return "", errors.New("permission denied")
	}
	f.mu.Lock()
	f.defaults = d
	f.mu.Unlock()
	return "/home/ada/.config/wails/defaults.yaml", nil
}

// SavedDefaults is what SaveDefaults was last given.
func (f *Fixture) SavedDefaults() setupwizard.GlobalDefaults {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.defaults
}

func (f *Fixture) SigningStatus() setupwizard.SigningStatus {
	f.call("SigningStatus")
	status := setupwizard.SigningStatus{Host: "linux",
		Windows: setupwizard.WindowsSigningStatus{OpensslAvailable: true},
		Linux:   setupwizard.LinuxSigningStatus{GPGAvailable: true},
	}
	if f.Scenario == "keys" {
		status.Linux.GPGKeys = []setupwizard.GPGKeyInfo{{KeyID: "4AEE18F83AFDEB23", UID: "Ada Lovelace <ada@example.com>"}}
		status.Linux.HasGPGKey, status.Linux.GPGKeyID = true, "4AEE18F83AFDEB23"
	}
	return status
}

func (f *Fixture) Signing() (setupwizard.SigningDefaults, error) {
	f.call("Signing")
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.signing, nil
}

func (f *Fixture) SaveSigning(s setupwizard.SigningDefaults) error {
	f.call("SaveSigning")
	f.mu.Lock()
	f.signing = s
	f.mu.Unlock()
	return nil
}

func (f *Fixture) CreateNotarizationProfile(profileName, appleID, teamID string) setupwizard.NotarizeResult {
	f.call("CreateNotarizationProfile")
	return setupwizard.NotarizeResult{Error: "Notarization profiles can only be created on macOS"}
}

func (f *Fixture) NotarizationStatus() setupwizard.NotarizeStatus {
	return setupwizard.NotarizeStatus{State: "idle"}
}

func (f *Fixture) CancelNotarization() { f.call("CancelNotarization") }

// The made-up key and certificate are recorded in the signing defaults, as the
// real backend records the files it writes.

func (f *Fixture) CreateGPGKey(name, email, passphrase string) setupwizard.KeyResult {
	f.call("CreateGPGKey")
	return f.recordKey("4AEE18F83AFDEB23")
}

func (f *Fixture) ExportGPGKey(keyID, passphrase string) setupwizard.KeyResult {
	f.call("ExportGPGKey")
	return f.recordKey(keyID)
}

func (f *Fixture) recordKey(keyID string) setupwizard.KeyResult {
	path := "/home/ada/.wails/signing/" + keyID + ".asc"
	f.mu.Lock()
	f.signing.Linux.GPGKeyID, f.signing.Linux.GPGKeyPath = keyID, path
	f.mu.Unlock()
	return setupwizard.KeyResult{Success: true, KeyID: keyID, KeyPath: path}
}

func (f *Fixture) CreateWindowsCert(commonName, password string) setupwizard.CertResult {
	f.call("CreateWindowsCert")
	path := "/home/ada/.wails/signing/wails-codesign-selfsigned.pfx"
	f.mu.Lock()
	f.signing.Windows.CertificatePath = path
	f.mu.Unlock()
	return setupwizard.CertResult{Success: true, Path: path}
}

func (f *Fixture) Complete() (bool, time.Duration) {
	f.call("Complete")
	f.mu.Lock()
	f.finished = true
	f.mu.Unlock()
	return false, time.Minute
}

func (f *Fixture) BugReport(step string) (string, string) {
	f.call("BugReport")
	return "https://github.com/wailsapp/wails/issues/4904#issue-comment-box", "**What went wrong?**\n\n| Step | " + step + " |\n"
}
