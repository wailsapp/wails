package testenv

import (
	"bufio"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/internal/ownedcmd"
)

// PrivateDBus starts a D-Bus daemon of the test's own and returns its address,
// or skips the test when dbus-daemon is not installed. The daemon stops when
// the test ends. Tests of the AT-SPI2 bridge use it as the accessibility bus,
// so nothing reaches the developer's session or screen reader.
//
// With accessibility set, it also points AT_SPI_BUS_ADDRESS at the daemon,
// for the process and for the apps the test starts.
func PrivateDBus(t testing.TB, accessibility bool) string {
	t.Helper()
	daemon, err := exec.LookPath("dbus-daemon")
	if err != nil {
		t.Skip("dbus-daemon is not installed")
	}
	dir := t.TempDir()
	config := filepath.Join(dir, "bus.conf")
	err = os.WriteFile(config, []byte(`<!DOCTYPE busconfig PUBLIC "-//freedesktop//DTD D-Bus Bus Configuration 1.0//EN"
 "http://www.freedesktop.org/standards/dbus/1.0/busconfig.dtd">
<busconfig>
  <type>session</type>
  <listen>unix:dir=`+dir+`</listen>
  <auth>EXTERNAL</auth>
  <policy context="default">
    <allow send_destination="*" eavesdrop="true"/>
    <allow eavesdrop="true"/>
    <allow own="*"/>
  </policy>
</busconfig>
`), 0o600)
	if err != nil {
		t.Fatal(err)
	}
	// The daemon dies with the test binary (ownedcmd) even when the binary is
	// killed before its cleanups run, so it never lingers holding descriptors
	// the binary inherited.
	cmd := ownedcmd.Command(context.Background(), daemon, "--config-file="+config, "--nofork", "--nopidfile", "--print-address=1")
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	wait, err := ownedcmd.Start(cmd)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cmd.Process.Kill(); wait() })
	line, err := bufio.NewReader(out).ReadString('\n')
	if err != nil {
		t.Fatalf("dbus-daemon printed no address: %v", err)
	}
	address := strings.TrimSpace(line)
	if accessibility {
		t.Setenv("AT_SPI_BUS_ADDRESS", address)
	}
	return address
}
