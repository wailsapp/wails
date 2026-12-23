package commands

import (
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/internal/dev"
)

// DelvePackage is what installs the debugger a debug run starts the application under.
const DelvePackage = "github.com/go-delve/delve/cmd/dlv@latest"

// errNoDelve is a debug run on a computer without Delve.
var errNoDelve = errors.New("--debug needs Delve, the Go debugger: install it with go install " + DelvePackage)

// debugLaunch is how a debug run starts the application: under Delve, which waits at
// address for a debugger to connect and say where to stop before the application runs.
type debugLaunch struct {
	delve, address string
}

// newDebugLaunch checks a debug run's address and finds Delve. The address must be
// on this computer: whoever connects to it can run any code as the application.
func newDebugLaunch(address string) (*debugLaunch, error) {
	if err := checkDebugAddress(address); err != nil {
		return nil, err
	}
	delve, err := FindDelve()
	if err != nil {
		return nil, err
	}
	return &debugLaunch{delve: delve, address: address}, nil
}

func checkDebugAddress(address string) error {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return fmt.Errorf("--debug takes host:port, such as 127.0.0.1:2345: %w", err)
	}
	if number, err := strconv.Atoi(port); err != nil || number <= 0 || number > 65535 {
		return fmt.Errorf("--debug port %q is not a port", port)
	}
	if host != "localhost" {
		if ip := net.ParseIP(host); ip == nil || !ip.IsLoopback() {
			return fmt.Errorf("--debug listens on this computer only, so its host is 127.0.0.1, ::1 or localhost, not %q", host)
		}
	}
	return nil
}

// FindDelve looks where go install puts dlv as well as on PATH, because a person's
// PATH does not always have that.
func FindDelve() (string, error) {
	name := "dlv"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	if path, err := exec.LookPath(name); err == nil {
		return path, nil
	}
	var folders []string
	if bin := os.Getenv("GOBIN"); bin != "" {
		folders = append(folders, bin)
	}
	if paths := os.Getenv("GOPATH"); paths != "" {
		for _, path := range filepath.SplitList(paths) {
			folders = append(folders, filepath.Join(path, "bin"))
		}
	}
	if output, err := exec.Command("go", "env", "GOBIN", "GOPATH").Output(); err == nil {
		lines := strings.Split(strings.TrimSpace(string(output)), "\n")
		if len(lines) > 0 && strings.TrimSpace(lines[0]) != "" {
			folders = append(folders, strings.TrimSpace(lines[0]))
		}
		if len(lines) > 1 {
			for _, path := range filepath.SplitList(strings.TrimSpace(lines[1])) {
				folders = append(folders, filepath.Join(path, "bin"))
			}
		}
	}
	if home, err := os.UserHomeDir(); err == nil {
		folders = append(folders, filepath.Join(home, "go", "bin"))
	}
	for _, folder := range folders {
		path := filepath.Join(folder, name)
		if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() {
			return path, nil
		}
	}
	return "", errNoDelve
}

// arguments runs binary under Delve with no terminal of its own, serving debuggers at
// the address. It holds the application before its first line until a debugger has
// said where to stop, so a breakpoint in startup code is not passed by. More than
// one debugger may come and go: Constructor connects again after each rebuild.
func (d *debugLaunch) arguments(binary string, args []string) []string {
	arguments := []string{"exec", "--headless", "--listen=" + d.address, "--api-version=2", "--accept-multiclient", binary}
	if len(args) > 0 {
		arguments = append(append(arguments, "--"), args...)
	}
	return arguments
}

// startManifestDebugApp starts the development binary under Delve. Its output is the
// application's, which Delve passes through, under the application's name.
func startManifestDebugApp(debug *debugLaunch, root, binaryPath, frontendURL string, port int, output *dev.Output, args ...string) (*manifestProcess, error) {
	ready, err := dev.NewReadiness()
	if err != nil {
		return nil, err
	}
	// No debuginfod: Delve would otherwise fetch debug information for the system's
	// libraries from the internet before the application's first line, which takes
	// minutes and tells a server which libraries this computer has.
	env := append([]string{wailsVitePort + "=" + strconv.Itoa(port), "FRONTEND_DEVSERVER_URL=" + frontendURL, "DEBUGINFOD_URLS="}, ready.Environment()...)
	var outputs []*dev.Output
	if output != nil {
		outputs = []*dev.Output{output}
	}
	var restartImage []byte
	if runtime.GOOS == "windows" {
		if restartImage, err = os.ReadFile(binaryPath); err != nil {
			ready.Close()
			return nil, err
		}
	}
	process, err := startManifestProcessLabelled(outputs, filepath.Base(binaryPath), root, debug.delve, env, debug.arguments(binaryPath, args)...)
	if err != nil {
		ready.Close()
		return nil, err
	}
	process.readiness, process.restartImage, process.binary, process.debug, process.args = ready, restartImage, binaryPath, debug, args
	followDebugTarget(process)
	go func() { <-process.done; ready.Close() }()
	return process, nil
}

// debugReadinessWait is how long a debug run waits for the application to say it is
// up: as long as it takes, because a breakpoint in its startup code holds it there.
const debugReadinessWait = 365 * 24 * time.Hour

// devDebugLaunch is the debug launch the options asked for, if any.
func devDebugLaunch(options ...*DevOptions) *debugLaunch {
	if len(options) == 0 || options[0] == nil {
		return nil
	}
	return options[0].debug
}
