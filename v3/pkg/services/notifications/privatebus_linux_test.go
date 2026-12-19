//go:build linux && !android

package notifications

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// privateBusAddress is empty when dbus-daemon is not installed.
var privateBusAddress string

// TestMain guarantees that no test in this package can reach the desktop's
// session bus (godbus would otherwise discover /run/user/<uid>/bus even with
// DBUS_SESSION_BUS_ADDRESS unset) and so can never raise a real notification.
func TestMain(m *testing.M) {
	os.Exit(runWithPrivateBus(m))
}

func runWithPrivateBus(m *testing.M) int {
	dir, err := os.MkdirTemp("", "wails-bus")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer os.RemoveAll(dir)
	os.Setenv("DBUS_SESSION_BUS_ADDRESS", "unix:path="+filepath.Join(dir, "absent"))
	os.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, "config"))

	// No <servicedir>, so nothing can be activated on this bus.
	config := filepath.Join(dir, "bus.conf")
	err = os.WriteFile(config, []byte(`<busconfig><type>session</type><listen>unix:dir=`+dir+`</listen>
<policy context="default"><allow send_destination="*" eavesdrop="true"/><allow eavesdrop="true"/><allow own="*"/></policy></busconfig>`), 0o600)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	cmd := exec.Command("dbus-daemon", "--config-file="+config, "--nofork", "--print-address")
	out, err := cmd.StdoutPipe()
	if err == nil && cmd.Start() == nil {
		defer func() { _ = cmd.Process.Kill(); _ = cmd.Wait() }()
		if line, err := bufio.NewReader(out).ReadString('\n'); err == nil {
			privateBusAddress = strings.TrimSpace(line)
			os.Setenv("DBUS_SESSION_BUS_ADDRESS", privateBusAddress)
		}
	}
	return m.Run()
}
