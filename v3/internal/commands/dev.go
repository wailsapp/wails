package commands

import (
	"errors"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/internal/devrun"
	"github.com/wailsapp/wails/v3/internal/flags"
	"github.com/wailsapp/wails/v3/internal/wake/manifest"
	"gopkg.in/yaml.v3"
)

const defaultVitePort = 9245
const wailsVitePort = "WAILS_VITE_PORT"

// liveViewsEnv names the folder a development run reads its views from.
const liveViewsEnv = "WAILS_FLUIDUI_DIR"

type DevOptions struct {
	AppArgs         []string `name:"appargs" description:"Application arguments as one shell-quoted string; prefer -- followed by arguments"`
	applicationArgs []string
	Verbose         bool   `name:"verbose" description:"Stream build commands and output during development"`
	Quiet           bool   `name:"quiet" description:"Only show development failures"`
	Host            string `name:"host" description:"Frontend bind address (use this Mac’s LAN IP for a physical iOS device)"`
	Device          string `name:"device" description:"iOS device/simulator identifier or Android adb serial"`
	Emulator        string `name:"emulator" description:"Android Virtual Device to start or reuse"`
	Destination     string `name:"destination" description:"iOS destination: simulator (default) or device"`
	Fresh           bool   `name:"fresh" description:"Start every rebuild with nothing kept of the app's state"`
	flags.Common

	Config   string `description:"The config file including path" default:"./build/config.yml"`
	VitePort int    `name:"port" description:"Specify the vite dev server port"`
	Secure   bool   `name:"s" description:"Enable HTTPS"`
	Tags     string `name:"tags" description:"Additional development build tags to pass to the Go compiler (comma-separated)"`
	Profile  string `name:"profile" description:"Manifest profile to apply"`
	Target   string `name:"target" description:"Target platform and architecture"`
	Plan     bool   `name:"plan" description:"Print the finite development startup plan without starting a session"`
	Debug    string `name:"debug" description:"Build for debugging and run the app under Delve, which waits at this address on this computer (such as 127.0.0.1:2345) for a debugger"`
	debug    *debugLaunch
}

func Dev(options *DevOptions, args ...string) error {
	resolved, err := resolveApplicationArguments(options.AppArgs, args)
	if err != nil {
		return err
	}
	copyOptions := *options
	options = &copyOptions
	options.applicationArgs = resolved
	active, err := activeManifestProject()
	if err != nil {
		return err
	}
	if options.Debug != "" {
		if !active {
			return fmt.Errorf("--debug requires an active wails.yaml and WAILS_EXP_USE_WAKE=1")
		}
		if strings.HasPrefix(options.Target, "ios/") || strings.HasPrefix(options.Target, "android/") {
			return fmt.Errorf("--debug runs the app on this computer, not on a phone")
		}
		if options.debug, err = newDebugLaunch(options.Debug); err != nil {
			return err
		}
	}
	if active {
		claim, err := claimNativeProject(options.Config)
		if err != nil {
			return err
		}
		defer claim.Release()
		if nativeProject(options.Config) {
			// Views change while the application runs, and it follows them from here.
			os.Setenv(liveViewsEnv, viewsDirectory)
		}
		return runManifestDev(options, claim.Stopped())
	}
	if options.applicationArgs != nil {
		return fmt.Errorf("development application arguments require an active wails.yaml and WAILS_EXP_USE_WAKE=1")
	}
	if options.Profile != "" || options.Target != "" || options.Plan || options.Host != "" || options.Device != "" || options.Emulator != "" || options.Destination != "" || options.Verbose || options.Quiet {
		return fmt.Errorf("--profile, --target, --plan, --host, --device, --emulator, --destination, --verbose and --quiet require an active %s", "wails.yaml")
	}
	if err := refuseGTK3(options.Tags, options.Config); err != nil {
		return err
	}
	if err := prepareDevEnvironment(options); err != nil {
		return err
	}

	// Environment variables such as WAILS_MCP imply extra build tags. Export them
	// via EXTRA_TAGS so the project Taskfile includes them in dev builds.
	if tags := appendUniqueStrings(splitComma(options.Tags), envTags()...); len(tags) > 0 {
		os.Setenv("EXTRA_TAGS", mergeTags(os.Getenv("EXTRA_TAGS"), tags...))
	}

	claim, err := claimNativeProject(options.Config)
	if err != nil {
		return err
	}
	defer claim.Release()

	err = Watcher(&WatcherOptions{Config: options.Config, stop: claim.Stopped()})
	if errors.Is(err, os.ErrNotExist) && nativeProject(options.Config) {
		return fmt.Errorf("no %s here; run wails3 dev from a project directory", options.Config)
	}
	return err
}

// claimNativeProject keeps a project to one run, so that a second does not stack
// another window on the first.
func claimNativeProject(config string) (*devrun.Claim, error) {
	if !nativeProject(config) {
		return nil, nil
	}
	project, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	claim, err := devrun.Take(project)
	if err != nil {
		return nil, err
	}
	if claim == nil {
		return nil, nil
	}
	// The window goes back where the last run left it, whoever started that run:
	// Constructor's Run and a terminal's wails3 dev are the same work on the same project.
	// Only a terminal has asked to look at it now.
	claim.KeepWindows(os.Getenv(devrun.StayBehindEnv) == "")
	return claim, os.Setenv(devrun.WindowStateEnv, claim.WindowState())
}

// nativeProject reports what build/config.yml says. An unreadable config is left
// for the watcher to report, as it is for other projects.
func nativeProject(path string) bool {
	if manifest.NativeProject(".") {
		return true
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	var config struct {
		Native bool `yaml:"native"`
	}
	return yaml.Unmarshal(data, &config) == nil && config.Native
}

func prepareDevEnvironment(options *DevOptions) error {
	// Native projects have no frontend dev server to configure.
	if nativeProject(options.Config) {
		return nil
	}

	host := "localhost"

	// flag takes precedence over environment variable
	var port int
	if options.VitePort != 0 {
		port = options.VitePort
	} else if p, err := strconv.Atoi(os.Getenv(wailsVitePort)); err == nil {
		port = p
	} else {
		// Nobody asked for this port, so move past ones other projects are using.
		for port = defaultVitePort; port < defaultVitePort+100; port++ {
			if l, err := net.Listen("tcp", fmt.Sprintf("%s:%d", host, port)); err == nil {
				_ = l.Close()
				break
			}
		}
	}

	// check if port is already in use
	l, err := net.Listen("tcp", fmt.Sprintf("%s:%d", host, port))
	if err != nil {
		return err
	}
	if err = l.Close(); err != nil {
		return err
	}

	// Set environment variable for the dev:frontend task
	os.Setenv(wailsVitePort, strconv.Itoa(port))

	// Set url of frontend dev server
	if options.Secure {
		os.Setenv("FRONTEND_DEVSERVER_URL", fmt.Sprintf("https://%s:%d", host, port))
	} else {
		os.Setenv("FRONTEND_DEVSERVER_URL", fmt.Sprintf("http://%s:%d", host, port))
	}

	return nil
}
