//go:build darwin && !ios && !server

package application

import (
	"encoding/xml"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/mac"
)

type darwinAutostart struct {
	app             *App
	fromLaunchAgent bool
}

func newAutostartImpl(app *App) autostartImpl {
	// Cleared so child processes don't inherit it.
	a := &darwinAutostart{app: app, fromLaunchAgent: os.Getenv(launchedAtLoginEnv) == "1"}
	_ = os.Unsetenv(launchedAtLoginEnv)
	app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*ApplicationEvent) { a.syncRelaunchOnLogin() })
	return a
}

// launchedAtLoginEnv is set by the LaunchAgent plist so a launchd login launch
// can be told apart from the user opening the app.
const launchedAtLoginEnv = "WAILS_LAUNCHED_AT_LOGIN"

func (a *darwinAutostart) launchedAtLogin() bool {
	return a.fromLaunchAgent || launchedAsLoginItem()
}

// strategy picks SMAppService when running from a bundled .app on macOS 13+,
// otherwise the LaunchAgent plist path. Both paths support unbundled binaries
// (LaunchAgent path) so xbar-style scripts in development still work.
func (a *darwinAutostart) strategy() AutostartStrategy {
	return detectAutostartStrategy()
}

// detectAutostartStrategy, appSandboxed and the smAppService*Fn hooks are
// variables so tests can exercise the SMAppService branches outside a bundle.
var detectAutostartStrategy = func() AutostartStrategy {
	if !runningFromAppBundle() {
		return AutostartStrategyLaunchAgent
	}
	if mac.GetBundleID() == "" {
		return AutostartStrategyLaunchAgent
	}
	major, _ := darwinMajorVersion()
	if major < 13 {
		return AutostartStrategyLaunchAgent
	}
	return AutostartStrategySMAppService
}

var appSandboxed = func() bool {
	return os.Getenv("APP_SANDBOX_CONTAINER_ID") != ""
}

var (
	smAppServiceRegisterFn   = smAppServiceRegister
	smAppServiceUnregisterFn = smAppServiceUnregister
)

func (a *darwinAutostart) enable(opts AutostartOptions) error {
	if err := validateAutostartIdentifier(opts.Identifier); err != nil {
		return err
	}
	defer a.syncRelaunchOnLogin()
	if a.strategy() != AutostartStrategySMAppService {
		return a.enableLaunchAgent(opts)
	}
	// SMAppService.mainAppService cannot pass arguments, so honour them with a
	// LaunchAgent, which a sandboxed app cannot write.
	if len(opts.Arguments) > 0 && !appSandboxed() {
		path, prev, err := a.writeLaunchAgent(opts)
		if err != nil {
			return err
		}
		// Unregister before removing older plists, so a failure leaves them intact.
		if err := unregisterSMAppService(); err != nil {
			return errors.Join(err, restoreLaunchAgent(path, prev))
		}
		return a.removeLaunchAgents(path, true)
	}
	if len(opts.Arguments) > 0 {
		a.app.warning("autostart: Arguments are ignored under the App Sandbox; use Autostart.LaunchedAtLogin to detect a login launch")
	}
	err := smAppServiceRegisterFn()
	if errors.Is(err, errSMAppServiceUnavailable) {
		return a.enableLaunchAgent(opts)
	}
	if err != nil {
		return fmt.Errorf("SMAppService register: %w", err)
	}
	// Drop a LaunchAgent left by an earlier Enable with Arguments, or the app would launch twice.
	if err := a.removeLaunchAgents("", true); err != nil {
		return errors.Join(err, unregisterSMAppService())
	}
	return nil
}

// unregisterSMAppService treats "unavailable" and "not registered" as success.
func unregisterSMAppService() error {
	err := smAppServiceUnregisterFn()
	if err == nil || errors.Is(err, errSMAppServiceUnavailable) || errors.Is(err, errSMAppServiceNotRegistered) {
		return nil
	}
	return fmt.Errorf("SMAppService unregister: %w", err)
}

func (a *darwinAutostart) disable() error {
	defer a.syncRelaunchOnLogin()
	// Try both paths and merge errors — a previous version may have used
	// the other strategy.
	var errs []error
	if a.strategy() == AutostartStrategySMAppService {
		if err := unregisterSMAppService(); err != nil {
			errs = append(errs, err)
		}
	}
	if err := a.removeLaunchAgents("", false); err != nil {
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}

// relaunchOnLoginDisabled is only read and written on the main thread.
var relaunchOnLoginDisabled bool

// syncRelaunchOnLogin stops "Reopen windows" restoring the app at login while autostart
// is registered, so only the registration launches it and LaunchedAtLogin is set.
func (a *darwinAutostart) syncRelaunchOnLogin() {
	if !runningFromAppBundle() {
		return
	}
	a.app.dispatchOnMainThread(func() {
		st, err := a.status()
		if err == nil && st.Enabled != relaunchOnLoginDisabled {
			relaunchOnLoginDisabled = st.Enabled
			setRelaunchOnLoginDisabled(st.Enabled)
		}
	})
}

func (a *darwinAutostart) status() (AutostartStatus, error) {
	if a.strategy() == AutostartStrategySMAppService {
		enabled, err := smAppServiceIsEnabled()
		// errSMAppServiceRequiresApproval means the user disabled the
		// login item in System Settings — semantically that's "not
		// enabled", not a hard error. Treat it like Unavailable so the
		// LaunchAgent fallback still gets a chance to find a legacy
		// entry from before the app was bundled.
		if err != nil &&
			!errors.Is(err, errSMAppServiceUnavailable) &&
			!errors.Is(err, errSMAppServiceRequiresApproval) {
			return AutostartStatus{}, fmt.Errorf("SMAppService status: %w", err)
		}
		if enabled {
			return AutostartStatus{
				Enabled:  true,
				Path:     mac.GetBundleID(),
				Strategy: AutostartStrategySMAppService,
			}, nil
		}
	}
	// LaunchAgent path: also checked when SMAppService said no, so a
	// previously-registered LaunchAgent doesn't disappear from view after an
	// upgrade to a bundled build.
	path, ok, err := a.findLaunchAgent()
	if err != nil {
		return AutostartStatus{}, err
	}
	if ok {
		return AutostartStatus{
			Enabled:  true,
			Path:     path,
			Strategy: AutostartStrategyLaunchAgent,
		}, nil
	}
	return AutostartStatus{}, nil
}

func (a *darwinAutostart) launchAgentsDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("autostart: %w", err)
	}
	return filepath.Join(home, "Library", "LaunchAgents"), nil
}

func (a *darwinAutostart) defaultLabel() string {
	if id := mac.GetBundleID(); id != "" {
		return id
	}
	return "wails.autostart." + autostartSlug(a.app.options.Name)
}

func (a *darwinAutostart) enableLaunchAgent(opts AutostartOptions) error {
	path, _, err := a.writeLaunchAgent(opts)
	if err != nil {
		return err
	}
	// A plist left under an earlier Identifier would launch the app a second time.
	return a.removeLaunchAgents(path, true)
}

func (a *darwinAutostart) writeLaunchAgent(opts AutostartOptions) (path string, prev []byte, err error) {
	exe, err := resolvedExecutable()
	if err != nil {
		return "", nil, err
	}
	dir, err := a.launchAgentsDir()
	if err != nil {
		return "", nil, err
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", nil, fmt.Errorf("autostart: create LaunchAgents dir: %w", err)
	}
	label := opts.Identifier
	if label == "" {
		label = a.defaultLabel()
	}
	path = filepath.Join(dir, label+".plist")
	body, err := launchAgentPlist(label, exe, opts.Arguments)
	if err != nil {
		return "", nil, err
	}
	prev, _ = os.ReadFile(path)
	if err := writeFileAtomic(path, body, 0644); err != nil {
		return "", nil, fmt.Errorf("autostart: write plist: %w", err)
	}
	// Not bootstrapped: with RunAtLoad that would start a second instance now.
	return path, prev, nil
}

// restoreLaunchAgent puts back what writeLaunchAgent replaced, or removes the plist if it was new.
func restoreLaunchAgent(path string, prev []byte) error {
	var err error
	if prev != nil {
		err = writeFileAtomic(path, prev, 0644)
	} else if err = os.Remove(path); os.IsNotExist(err) {
		err = nil
	}
	if err != nil {
		return fmt.Errorf("autostart: restore plist: %w", err)
	}
	return nil
}

// removeLaunchAgents removes the autostart LaunchAgents except keep. Without
// autostartOnly it also falls back to an older registration (see registeredLaunchAgents).
func (a *darwinAutostart) removeLaunchAgents(keep string, autostartOnly bool) error {
	var paths []string
	var err error
	if autostartOnly {
		paths, _, err = a.findLaunchAgents()
	} else {
		paths, err = a.registeredLaunchAgents()
	}
	if err != nil {
		return err
	}
	var errs []error
	for _, path := range paths {
		if path == keep {
			continue
		}
		// Not booted out: that would SIGTERM an instance the agent launched.
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			errs = append(errs, fmt.Errorf("autostart: remove plist: %w", err))
		}
	}
	return errors.Join(errs...)
}

func (a *darwinAutostart) findLaunchAgent() (string, bool, error) {
	paths, err := a.registeredLaunchAgents()
	if err != nil || len(paths) == 0 {
		return "", false, err
	}
	return paths[0], true, nil
}

// registeredLaunchAgents returns autostart's own plists or, if there are none, the
// first other RunAtLoad plist for this executable, as an older custom Identifier would be.
func (a *darwinAutostart) registeredLaunchAgents() ([]string, error) {
	own, other, err := a.findLaunchAgents()
	if err != nil || len(own) > 0 || len(other) == 0 {
		return own, err
	}
	return other[:1], nil
}

var runAtLoadTrue = regexp.MustCompile(`<key>RunAtLoad</key>\s*<true\s*/>`)

// findLaunchAgents lists the plists in ~/Library/LaunchAgents that run the current
// executable. own were written by autostart: they carry the launchedAtLoginEnv key or
// use the default label. other are the remaining ones with RunAtLoad true.
func (a *darwinAutostart) findLaunchAgents() (own, other []string, err error) {
	dir, err := a.launchAgentsDir()
	if err != nil {
		return nil, nil, err
	}
	exe, err := resolvedExecutable()
	if err != nil {
		return nil, nil, err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil, nil
		}
		return nil, nil, fmt.Errorf("autostart: read LaunchAgents dir: %w", err)
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".plist") {
			continue
		}
		full := filepath.Join(dir, e.Name())
		data, err := os.ReadFile(full)
		if err != nil {
			continue
		}
		if plistFirstProgramArg(data) != exe {
			continue
		}
		switch {
		case strings.Contains(string(data), "<key>"+launchedAtLoginEnv+"</key>") || e.Name() == a.defaultLabel()+".plist":
			own = append(own, full)
		case runAtLoadTrue.Match(data):
			other = append(other, full)
		}
	}
	return own, other, nil
}

// runningFromAppBundle reports whether the current executable lives inside a
// .app bundle (path ends with .app/Contents/MacOS/<name>).
func runningFromAppBundle() bool {
	exe, err := resolvedExecutable()
	if err != nil {
		return false
	}
	macOSDir := filepath.Dir(exe)
	contentsDir := filepath.Dir(macOSDir)
	appDir := filepath.Dir(contentsDir)
	return filepath.Base(macOSDir) == "MacOS" &&
		filepath.Base(contentsDir) == "Contents" &&
		strings.HasSuffix(appDir, ".app")
}

// darwinMajorVersion is cached because status() runs at every startup.
var darwinMajorVersion = sync.OnceValues(func() (int, error) {
	out, err := exec.Command("sw_vers", "-productVersion").Output()
	if err != nil {
		return 0, err
	}
	ver := strings.TrimSpace(string(out))
	if i := strings.IndexByte(ver, '.'); i > 0 {
		ver = ver[:i]
	}
	return strconv.Atoi(ver)
})

// --- plist marshalling ------------------------------------------------------

func launchAgentPlist(label, exe string, args []string) ([]byte, error) {
	progArgs := append([]string{exe}, args...)
	var sb strings.Builder
	sb.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	sb.WriteString(`<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">` + "\n")
	sb.WriteString(`<plist version="1.0">` + "\n")
	sb.WriteString("  <dict>\n")
	sb.WriteString("    <key>Label</key>\n")
	sb.WriteString("    <string>" + xmlEscape(label) + "</string>\n")
	sb.WriteString("    <key>ProgramArguments</key>\n")
	sb.WriteString("    <array>\n")
	for _, a := range progArgs {
		sb.WriteString("      <string>" + xmlEscape(a) + "</string>\n")
	}
	sb.WriteString("    </array>\n")
	sb.WriteString("    <key>RunAtLoad</key>\n")
	sb.WriteString("    <true/>\n")
	sb.WriteString("    <key>KeepAlive</key>\n")
	sb.WriteString("    <false/>\n")
	sb.WriteString("    <key>EnvironmentVariables</key>\n")
	sb.WriteString("    <dict>\n")
	sb.WriteString("      <key>" + launchedAtLoginEnv + "</key>\n")
	sb.WriteString("      <string>1</string>\n")
	sb.WriteString("    </dict>\n")
	sb.WriteString("  </dict>\n")
	sb.WriteString("</plist>\n")
	return []byte(sb.String()), nil
}

func xmlEscape(s string) string {
	var b strings.Builder
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

// plistFirstProgramArg returns the first <string> element under the
// ProgramArguments array in a LaunchAgent plist. Empty string on any parse
// failure — we treat a malformed file as "not ours".
func plistFirstProgramArg(data []byte) string {
	dec := xml.NewDecoder(strings.NewReader(string(data)))
	dec.Strict = false
	var inDict, inArray, captureKey bool
	var lastKey string
	for {
		tok, err := dec.Token()
		if err != nil {
			return ""
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "dict":
				inDict = true
			case "key":
				if inDict {
					captureKey = true
				}
			case "array":
				if lastKey == "ProgramArguments" {
					inArray = true
				}
			case "string":
				if inArray {
					var s string
					if err := dec.DecodeElement(&s, &t); err == nil {
						return s
					}
					return ""
				}
			}
		case xml.CharData:
			if captureKey {
				lastKey = string(t)
				captureKey = false
			}
		case xml.EndElement:
			if t.Name.Local == "array" && inArray {
				return ""
			}
		}
	}
}
