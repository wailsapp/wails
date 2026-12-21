package deploytargets

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/internal/nsis"
)

// Step is one thing to do to get a tool: a command to copy, or words where there is no
// command to give.
type Step struct{ Label, Command string }

// Tool is something on this computer that a target may need.
type Tool struct {
	ID, Name string
	// Short is the name where a row has little room. Without one it is Name.
	Short string
	// Why is what it is for, in a line.
	Why string
	// Systems lists the host systems it applies to. Empty means all of them.
	Systems []string
	// Install has the steps for each host system.
	Install map[string][]Step
}

// Applies reports a tool that means something on this system.
func (t Tool) Applies(system string) bool {
	if len(t.Systems) == 0 {
		return true
	}
	for _, candidate := range t.Systems {
		if candidate == system {
			return true
		}
	}
	return false
}

const (
	toolGo       = "go"
	toolNSIS     = "nsis"
	toolXcodeCLI = "xcode-tools"
	toolXcode    = "xcode"
	toolDocker   = "docker"
	toolCross    = "cross-image"
	toolZig      = "zig"
	toolSignTool = "signtool"
	toolJava     = "java"
	toolSDK      = "android-sdk"
	toolPlatform = "android-platform"
	toolNDK      = "android-ndk"
	toolIdentity = "apple-identity"
	hostMac      = "mac"
	hostLinux    = "linux"
)

// androidPlatform is what the generated Gradle project compiles against.
const androidPlatform = "android-36"

// Android's packages, as sdkmanager names them. ndkPackage is the NDK Wails is tried with.
const (
	androidPackages = `sdkmanager "platform-tools" "platforms;android-36" "build-tools;36.0.0"`
	ndkPackage      = `sdkmanager "ndk;29.0.14206865"`
)

// Tools is everything the targets can need, in the order the help page shows it.
func Tools() []Tool {
	return []Tool{
		{ID: toolGo, Name: "Go", Why: "Compiles the app, for every target", Install: map[string][]Step{
			"darwin":  {{Command: "brew install go"}},
			"windows": {{Command: "winget install GoLang.Go"}},
			"linux":   {{Command: "sudo apt install golang-go"}, {Label: "Fedora", Command: "sudo dnf install golang"}},
		}},
		{ID: toolNSIS, Name: "NSIS", Why: "Makes a Windows installer from a project's own NSIS script, defines or language; the stock installer is made in Go", Install: map[string][]Step{
			"darwin":  {{Command: "brew install makensis"}},
			"windows": {{Command: "winget install NSIS.NSIS"}},
			"linux":   {{Command: "sudo apt install nsis"}, {Label: "Fedora", Command: "sudo dnf install mingw32-nsis"}},
		}},
		{ID: toolXcodeCLI, Name: "Xcode command line tools", Short: "Xcode tools", Why: "Sign and notarise on a Mac", Systems: []string{"darwin"}, Install: map[string][]Step{
			"darwin": {{Command: "xcode-select --install"}},
		}},
		{ID: toolXcode, Name: "Xcode", Why: "Builds for iOS, and has the Simulator. The command line tools alone are not enough", Systems: []string{"darwin"}, Install: map[string][]Step{
			"darwin": {
				{Label: "Install Xcode from the App Store, then"},
				{Command: "sudo xcode-select -s /Applications/Xcode.app"},
				{Label: "Accept its licence", Command: "sudo xcodebuild -license accept"},
				{Label: "And get the Simulator", Command: "xcodebuild -downloadPlatform iOS"},
			},
		}},
		{ID: toolIdentity, Name: "Apple signing identity", Short: "signing identity", Why: "Puts an app on a device or the App Store. The Simulator needs none", Systems: []string{"darwin"}, Install: map[string][]Step{
			"darwin": {
				{Label: "This takes an Apple Developer account, which nothing here can set up for you. Join at developer.apple.com, sign in under Xcode, Settings, Accounts, and Manage Certificates makes one. Download a provisioning profile for your App ID there too. Then list what you have"},
				{Command: "security find-identity -v -p codesigning"},
			},
		}},
		{ID: toolDocker, Name: "Docker or Podman", Short: "Docker", Why: "Cross-builds for Linux and macOS", Install: map[string][]Step{
			"darwin":  {{Command: "brew install --cask docker"}, {Label: "Or", Command: "brew install podman"}},
			"windows": {{Command: "winget install Docker.DockerDesktop"}},
			"linux":   {{Command: "sudo apt install docker.io"}, {Label: "Or", Command: "sudo apt install podman"}},
		}},
		{ID: toolCross, Name: "Wails cross-compile image", Short: "cross image", Why: "What Docker or Podman builds in", Install: map[string][]Step{
			"darwin":  {{Label: "Build it once, with Docker running"}, {Command: "wails3 task setup:docker"}},
			"windows": {{Label: "Build it once, with Docker running"}, {Command: "wails3 task setup:docker"}},
			"linux":   {{Label: "Build it once, with Docker running"}, {Command: "wails3 task setup:docker"}},
		}},
		{ID: toolZig, Name: "Zig", Why: "Cross-builds for Windows when the app uses C", Install: map[string][]Step{
			"darwin":  {{Command: "brew install zig"}},
			"windows": {{Command: "winget install zig.zig"}},
			"linux":   {{Label: "Download it from ziglang.org/download"}},
		}},
		{ID: toolSignTool, Name: "SignTool", Why: "Signs with a certificate in the Windows store", Systems: []string{"windows"}, Install: map[string][]Step{
			"windows": {{Command: "winget install Microsoft.WindowsSDK"}},
		}},
		{ID: toolJava, Name: "Java", Why: "Builds for Android: Gradle runs on it, and it signs an .aab", Install: map[string][]Step{
			"darwin":  {{Command: "brew install openjdk@21"}, {Label: "Homebrew leaves it off your PATH, so add it", Command: `echo 'export PATH="$(brew --prefix openjdk@21)/bin:$PATH"' >> ~/.zshrc`}},
			"windows": {{Command: "winget install Microsoft.OpenJDK.21"}},
			"linux":   {{Command: "sudo apt install openjdk-21-jdk"}, {Label: "Fedora", Command: "sudo dnf install java-21-openjdk-devel"}},
		}},
		{ID: toolSDK, Name: "Android SDK", Why: "Builds for Android, found through ANDROID_HOME. Gradle comes with each project, and downloads itself the first time", Install: map[string][]Step{
			"darwin": {
				{Command: "brew install --cask android-commandlinetools"},
				{Label: "Then set ANDROID_HOME, and start Constructor from a shell that has it", Command: `echo 'export ANDROID_HOME="$(brew --prefix)/share/android-commandlinetools"' >> ~/.zshrc`},
			},
			"windows": {{Label: "Install Android Studio, then set ANDROID_HOME to where it put the SDK"}, {Command: "winget install Google.AndroidStudio"}},
			"linux":   {{Label: "Install Android Studio from developer.android.com, then set ANDROID_HOME to where it put the SDK"}},
		}},
		{ID: toolPlatform, Name: "Android platform", Short: "Android platform", Why: "What Gradle compiles against, with its build tools", Install: map[string][]Step{
			"darwin":  {{Command: androidPackages}, {Label: "And accept the licences, or Gradle stops", Command: "sdkmanager --licenses"}},
			"windows": {{Command: androidPackages}, {Label: "And accept the licences, or Gradle stops", Command: "sdkmanager --licenses"}},
			"linux":   {{Command: androidPackages}, {Label: "And accept the licences, or Gradle stops", Command: "sdkmanager --licenses"}},
		}},
		{ID: toolNDK, Name: "Android NDK", Why: "Compiles the app for Android, found through ANDROID_NDK_HOME or the SDK", Install: map[string][]Step{
			"darwin":  {{Command: ndkPackage}},
			"windows": {{Command: ndkPackage}},
			"linux":   {{Command: ndkPackage}},
		}},
		{ID: hostMac, Name: "A Mac", Why: "Builds iOS apps, which only a Mac can, and from Windows, macOS apps that use a web view", Systems: []string{"linux", "windows"}},
		{ID: hostLinux, Name: "Linux", Why: "An AppImage takes GTK from the Linux it is made on. Elsewhere, set a Runtime root in its settings", Systems: []string{"darwin", "windows"}},
	}
}

// FindTool looks a tool up by ID.
func FindTool(id string) (Tool, bool) {
	for _, tool := range Tools() {
		if tool.ID == id {
			return tool, true
		}
	}
	return Tool{}, false
}

// Status is what a look for a tool found.
type Status struct {
	ID    string
	Found bool
	// Detail is its version or path when found, and what is wrong when something
	// is there that cannot be used.
	Detail string
}

// Host is what a look at this computer goes through, so that a test can be another
// computer. Output is bounded: something that hangs is reported as not there.
type Host struct {
	OS         string
	LookPath   func(string) (string, error)
	Output     func(name string, args ...string) (string, error)
	Getenv     func(string) string
	IsDir      func(string) bool
	Glob       func(string) ([]string, error)
	NSISFolder func() string
}

// probeWait is as long as any one question is given. Docker can hang when its daemon is
// not answering, and this runs in the background, so it can afford to be generous.
const probeWait = 8 * time.Second

// CurrentHost is this computer.
func CurrentHost() Host {
	return Host{
		OS: runtime.GOOS, LookPath: exec.LookPath, Getenv: os.Getenv, Glob: filepath.Glob, NSISFolder: nsis.Folder,
		IsDir: func(path string) bool {
			info, err := os.Stat(path)
			return err == nil && info.IsDir()
		},
		Output: func(name string, args ...string) (string, error) {
			ctx, cancel := context.WithTimeout(context.Background(), probeWait)
			defer cancel()
			output, err := exec.CommandContext(ctx, name, args...).Output()
			return strings.TrimSpace(string(output)), err
		},
	}
}

func firstLine(text string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(text), "\n")
	return strings.TrimSpace(line)
}

// Check looks for each tool at once, reporting each as it is known. It returns when
// all have been, so it belongs on a goroutine of its own. A tool that means nothing on
// this system is reported as found, so that nothing waits for it.
func Check(host Host, report func(Status)) {
	found := func(id, detail string) { report(Status{ID: id, Found: true, Detail: detail}) }
	lacking := func(id, detail string) { report(Status{ID: id, Detail: detail}) }
	version := func(id, tool string, args ...string) {
		path, err := host.LookPath(tool)
		if err != nil {
			lacking(id, "")
			return
		}
		output, err := host.Output(path, args...)
		if line := firstLine(output); err == nil && line != "" {
			found(id, line)
			return
		}
		found(id, path)
	}
	darwinOnly := func(id string, look func()) {
		if host.OS != "darwin" {
			found(id, "")
			return
		}
		look()
	}
	done := make(chan struct{})
	jobs := []func(){
		func() { version(toolGo, "go", "version") },
		func() { checkNSIS(host, found, lacking) },
		func() {
			darwinOnly(toolXcodeCLI, func() {
				if _, err := host.LookPath("codesign"); err != nil {
					lacking(toolXcodeCLI, "")
					return
				}
				path, err := host.Output("xcode-select", "-p")
				if err != nil || path == "" {
					lacking(toolXcodeCLI, "")
					return
				}
				found(toolXcodeCLI, path)
			})
		},
		func() {
			darwinOnly(toolXcode, func() {
				output, err := host.Output("xcodebuild", "-version")
				if err != nil {
					lacking(toolXcode, "")
					return
				}
				found(toolXcode, firstLine(output))
			})
		},
		func() { checkContainers(host, found, lacking) },
		func() { version(toolZig, "zig", "version") },
		func() {
			if host.OS != "windows" {
				found(toolSignTool, "")
				return
			}
			if path, err := host.LookPath("signtool.exe"); err == nil {
				found(toolSignTool, path)
				return
			}
			lacking(toolSignTool, "")
		},
		func() {
			darwinOnly(toolIdentity, func() {
				output, err := host.Output("security", "find-identity", "-v", "-p", "codesigning")
				if name := phoneIdentity(output); err == nil && name != "" {
					found(toolIdentity, name)
					return
				}
				lacking(toolIdentity, "")
			})
		},
		func() { checkJava(host, found, lacking) },
		func() { checkAndroid(host, found, lacking) },
		func() {
			switch host.OS {
			case "darwin":
				found(hostMac, "This Mac")
			default:
				lacking(hostMac, "")
			}
		},
		func() {
			if host.OS == "linux" {
				found(hostLinux, "This computer")
				return
			}
			lacking(hostLinux, "")
		},
	}
	for _, job := range jobs {
		go func() {
			job()
			done <- struct{}{}
		}()
	}
	for range jobs {
		<-done
	}
}

func checkNSIS(host Host, found, lacking func(id, detail string)) {
	if _, err := host.LookPath("makensis"); err == nil {
		output, err := host.Output("makensis", "-VERSION")
		if line := firstLine(output); err == nil && line != "" {
			found(toolNSIS, line)
			return
		}
		found(toolNSIS, "")
		return
	}
	if folder := host.NSISFolder(); folder != "" {
		found(toolNSIS, folder)
		return
	}
	lacking(toolNSIS, "")
}

func checkContainers(host Host, found, lacking func(id, detail string)) {
	any := false
	var problem string
	for _, runtimeName := range []string{"docker", "podman"} {
		if _, err := host.LookPath(runtimeName); err != nil {
			continue
		}
		any = true
		// The client alone is no use: without its server nothing can be built.
		if _, err := host.Output(runtimeName, "version", "--format", "{{.Server.Version}}"); err != nil {
			problem = "Installed, but " + runtimeName + " is not running"
			continue
		}
		found(toolDocker, runtimeName)
		for _, image := range []string{"ghcr.io/wailsapp/wails-cross:latest", "wails-cross"} {
			if _, err := host.Output(runtimeName, "image", "inspect", image); err == nil {
				found(toolCross, image)
				return
			}
		}
		lacking(toolCross, "")
		return
	}
	if !any {
		lacking(toolDocker, "")
		lacking(toolCross, "")
		return
	}
	lacking(toolDocker, problem)
	lacking(toolCross, "")
}

// phoneIdentity is the first identity in what security lists that can sign for a phone.
// The Developer ID a Mac app is signed with cannot.
func phoneIdentity(listing string) string {
	for _, line := range strings.Split(listing, "\n") {
		_, name, quoted := strings.Cut(line, `"`)
		name, _, closed := strings.Cut(name, `"`)
		if quoted && closed && (strings.HasPrefix(name, "Apple Development:") || strings.HasPrefix(name, "Apple Distribution:") || strings.HasPrefix(name, "iPhone ")) {
			return name
		}
	}
	return ""
}

// checkJava runs Java rather than finding it, because a Mac with none has a java that
// says so. It answers on stderr, so all a working one leaves is where it is.
func checkJava(host Host, found, lacking func(id, detail string)) {
	path, err := host.LookPath("java")
	if err != nil {
		lacking(toolJava, "")
		return
	}
	if _, err := host.Output(path, "-version"); err != nil {
		lacking(toolJava, "")
		return
	}
	found(toolJava, path)
}

func checkAndroid(host Host, found, lacking func(id, detail string)) {
	sdk := host.Getenv("ANDROID_HOME")
	if sdk == "" {
		sdk = host.Getenv("ANDROID_SDK_ROOT")
	}
	if sdk == "" || !host.IsDir(sdk) {
		lacking(toolSDK, "")
		lacking(toolPlatform, "")
	} else {
		found(toolSDK, sdk)
		if platform := filepath.Join(sdk, "platforms", androidPlatform); host.IsDir(platform) {
			found(toolPlatform, androidPlatform)
		} else {
			lacking(toolPlatform, "")
		}
	}
	if ndk := host.Getenv("ANDROID_NDK_HOME"); ndk != "" && host.IsDir(ndk) {
		found(toolNDK, ndk)
		return
	}
	if sdk != "" {
		matches, _ := host.Glob(filepath.Join(sdk, "ndk", "*"))
		for _, match := range matches {
			if host.IsDir(match) {
				found(toolNDK, match)
				return
			}
		}
	}
	lacking(toolNDK, "")
}

// Report is what is known so far. A tool not in it has not been looked for yet.
type Report map[string]Status

// Lacks reports a tool that was looked for and is not there. Until it is known, a tool
// is not held against anything.
func (r Report) Lacks(id string) bool {
	status, known := r[id]
	return known && !status.Found
}

// Project is what about a project changes what it needs.
type Project struct {
	// RuntimeRoot says an AppImage has a Linux to take GTK from.
	RuntimeRoot bool
	// Native says the project draws its own windows with FluidUI.
	Native bool
	// NSIS says the project's Windows installer asks for what only NSIS makes: a
	// script of its own, NSIS defines or another language. Otherwise the installer
	// is made in Go.
	NSIS bool
	// GoOnly holds the systems the project builds without cgo (CGO_ENABLED: "0"). Go
	// alone builds macOS and Linux that way, from any computer.
	GoOnly map[string]bool
}

// Missing is what stops something being made here.
type Missing struct {
	Tool   string
	Reason string
}

func lack(report Report, id string) []Missing {
	if !report.Lacks(id) {
		return nil
	}
	tool, _ := FindTool(id)
	name := tool.Short
	if name == "" {
		name = tool.Name
	}
	return []Missing{{Tool: id, Reason: "Needs " + name}}
}

// FormatFor is the target a format belongs to.
var FormatFor = map[string]string{"app": "darwin", "dmg": "darwin", "nsis": "windows", "msix": "windows", "deb": "linux", "rpm": "linux", "archlinux": "linux", "void": "linux", "appimage": "linux", "ipa": "ios", "aab": "android", "apk": "android"}

// Needs is what a format lacks here, the most useful first. It keeps to what Wake's
// planner asks of a host, in internal/wake/pipeline: a test holds the two together.
func Needs(report Report, host, format string, project Project) []Missing {
	target := FormatFor[format]
	missing := lack(report, toolGo)
	switch target {
	case "darwin", "linux":
		switch {
		case host == target, project.GoOnly[target]:
		case host == "windows":
			// Wake's containers do not run on a Windows host.
			if target == "darwin" {
				return append(missing, lack(report, hostMac)...)
			}
			return append(missing, lack(report, hostLinux)...)
		case report.Lacks(toolDocker):
			missing = append(missing, lack(report, toolDocker)...)
		default:
			missing = append(missing, lack(report, toolCross)...)
		}
	case "ios":
		if host != "darwin" {
			return append(missing, lack(report, hostMac)...)
		}
		missing = append(missing, lack(report, toolXcode)...)
	case "android":
		missing = append(missing, lack(report, toolJava)...)
		missing = append(missing, lack(report, toolSDK)...)
		missing = append(missing, lack(report, toolNDK)...)
	}
	return append(missing, FormatNeeds(report, host, format, project)...)
}

// FormatNeeds is what Needs asks of one format alone, leaving out what building for
// its platform asks of them all.
func FormatNeeds(report Report, host, format string, project Project) []Missing {
	switch format {
	case "nsis":
		if !project.NSIS {
			return nil // made in Go, on any computer
		}
		return lack(report, toolNSIS)
	case "appimage":
		if host != "linux" && !project.RuntimeRoot {
			return lack(report, hostLinux)
		}
	}
	return nil
}

// FieldNeeds is what a field lacks here beyond what its section does.
func FieldNeeds(report Report, field Field) []Missing {
	var missing []Missing
	for _, id := range field.Needs {
		missing = append(missing, lack(report, id)...)
	}
	return missing
}
