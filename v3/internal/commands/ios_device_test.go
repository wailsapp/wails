package commands

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

// devicectl installs a bundle only as a .app, which a signed one is not published as.
func TestInstallableIOSApp(t *testing.T) {
	root := t.TempDir()
	signed := filepath.Join(root, "bin", "My App.app.signed")
	require.NoError(t, os.MkdirAll(filepath.Join(signed, "_CodeSignature"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(signed, "My App"), []byte("binary"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(signed, "_CodeSignature", "CodeResources"), []byte("seal"), 0o644))

	app, discard, err := installableIOSApp(root, signed)
	require.NoError(t, err)
	require.Equal(t, "My App.app", filepath.Base(app))
	data, err := os.ReadFile(filepath.Join(app, "_CodeSignature", "CodeResources"))
	require.NoError(t, err)
	require.Equal(t, "seal", string(data))
	info, err := os.Stat(filepath.Join(app, "My App"))
	require.NoError(t, err)
	if runtime.GOOS != "windows" {
		require.Equal(t, os.FileMode(0o755), info.Mode().Perm())
	}
	require.DirExists(t, signed)
	discard()
	require.NoDirExists(t, filepath.Dir(app))
	require.DirExists(t, signed)

	// A bundle that is one already is installed from where it is.
	plain := filepath.Join(root, "bin", "My App.app")
	app, discard, err = installableIOSApp(root, plain)
	require.NoError(t, err)
	require.Equal(t, plain, app)
	discard()

	_, _, err = installableIOSApp(root, filepath.Join(root, "missing.app.signed"))
	require.Error(t, err)
	entries, err := os.ReadDir(filepath.Join(root, ".wails", "run"))
	require.NoError(t, err)
	require.Empty(t, entries, "a copy that failed is left")
}

// A tool that fails before the application runs is not the application exiting, which
// is left without a message.
func TestDeployErrorIsReported(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the test's tool is a shell")
	}
	_, failure := runManifestTool(context.Background(), t.TempDir(), "sh", "-c", "echo not recognized >&2; exit 3")
	var exit *exec.ExitError
	require.ErrorAs(t, failure, &exit)
	err := deployError("install iOS application", failure)
	require.ErrorContains(t, err, "install iOS application")
	require.ErrorContains(t, err, "not recognized")
	require.False(t, errors.As(err, &exit))
	require.ErrorIs(t, deployError("install iOS application", context.Canceled), context.Canceled)
}

// A fakeDevice is one of devicectl's list, as its JSON has it.
type fakeDevice struct{ name, udid, platform, reality, pairing, tunnel string }

func TestIOSDeployDeviceChoosesAConnectedDevice(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("the task runs on macOS")
	}
	watch := fakeDevice{"A Person’s Apple Watch", "WATCH", "watchOS", "", "paired", "connected"}
	phone := fakeDevice{"A Person’s iPhone", "PHONE", "iOS", "physical", "paired", "disconnected"}
	older := fakeDevice{"iPad", "IPAD", "iPadOS", "", "paired", "connected"} // an Xcode that does not say what is real
	away := fakeDevice{"Old iPhone", "AWAY", "iOS", "physical", "paired", "unavailable"}
	stranger := fakeDevice{"iPhone", "STRANGER", "iOS", "physical", "unpaired", "connected"}
	simulator := fakeDevice{"iPhone 17 Pro", "SIMULATOR", "iOS", "simulated", "paired", "connected"}
	for name, test := range map[string]struct {
		given   string
		devices []fakeDevice
		broken  bool
		want    string // the device, or
		says    string // why there is none
	}{
		"behind a watch and simulators": {devices: []fakeDevice{watch, simulator, phone, simulator}, want: "PHONE"},
		"an iPad, of an older Xcode":    {devices: []fakeDevice{away, older}, want: "IPAD"},
		"given":                         {given: "GIVEN", devices: []fakeDevice{phone, older}, want: "GIVEN"},
		"given, with no list":           {given: "GIVEN", broken: true, want: "GIVEN"},
		"none connected":                {devices: []fakeDevice{watch, away, stranger, simulator}, says: "No connected device"},
		"no devices":                    {says: "No connected device"},
		"two":                           {devices: []fakeDevice{phone, older}, says: "More than one device"},
		"no list":                       {broken: true, says: "Cannot list devices"},
	} {
		t.Run(name, func(t *testing.T) {
			for _, taskfile := range []string{
				"_build_assets_fluidui/ios/Taskfile.yml", "../../examples/ios/build/ios/Taskfile.yml", "../../examples/mobile/build/ios/Taskfile.yml",
			} {
				installed, output, err := runDeployDevice(t, taskfile, test.given, test.devices, test.broken)
				if test.want != "" {
					require.NoError(t, err, "%s: %s", taskfile, output)
					require.Equal(t, test.want, installed, taskfile)
					continue
				}
				require.Error(t, err, taskfile)
				require.Contains(t, output, test.says, taskfile)
				require.Empty(t, installed, taskfile)
				if test.says == "More than one device" {
					require.Contains(t, output, "  PHONE  A Person’s iPhone\n  IPAD  iPad\n", taskfile)
				}
			}
		})
	}
}

// runDeployDevice runs the task's script with an xcrun of the test's own, and returns
// the device it installed on.
func runDeployDevice(t *testing.T, taskfile, given string, devices []fakeDevice, broken bool) (installed, output string, err error) {
	t.Helper()
	data, err := os.ReadFile(taskfile)
	require.NoError(t, err)
	var tasks struct {
		Tasks map[string]yaml.Node `yaml:"tasks"`
	}
	require.NoError(t, yaml.Unmarshal(data, &tasks))
	task := tasks.Tasks["deploy-device"]
	var deploy struct {
		Cmds []string `yaml:"cmds"`
	}
	require.NoError(t, task.Decode(&deploy))
	require.Len(t, deploy.Cmds, 1)

	type object = map[string]any
	list := []object{}
	for _, d := range devices {
		hardware := object{"platform": d.platform, "udid": d.udid}
		if d.reality != "" {
			hardware["reality"] = d.reality
		}
		list = append(list, object{"hardwareProperties": hardware, "deviceProperties": object{"name": d.name},
			"connectionProperties": object{"pairingState": d.pairing, "tunnelState": d.tunnel}})
	}
	dir := t.TempDir()
	encoded, err := json.Marshal(object{"result": object{"devices": list}})
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "devices.json"), encoded, 0o644))
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "My App.app"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "My App.app", "Info.plist"),
		[]byte(`<plist version="1.0"><dict><key>CFBundleIdentifier</key><string>com.example.app</string></dict></plist>`), 0o644))
	listing := `cp "` + dir + `/devices.json" "$5"`
	if broken {
		listing = "exit 1"
	}
	stub := "#!/bin/sh\ncase \"$*\" in\n*'list devices'*) " + listing + " ;;\n*'install app'*) echo \"$6\" > '" + dir + "/installed' ;;\nesac\n"
	require.NoError(t, os.WriteFile(filepath.Join(dir, "xcrun"), []byte(stub), 0o755))

	script := strings.NewReplacer("{{.DEVICE_ID}}", given, "{{.BIN_DIR}}", dir, "{{.APP_NAME}}", "My App", "{{.BUNDLE_ID}}", "com.example.app").Replace(deploy.Cmds[0])
	require.NotContains(t, script, "{{")
	command := exec.Command("sh", "-c", script)
	command.Env = append(os.Environ(), "PATH="+dir+":"+os.Getenv("PATH"), "TMPDIR="+dir)
	out, err := command.CombinedOutput()
	if data, readErr := os.ReadFile(filepath.Join(dir, "installed")); readErr == nil {
		installed = strings.TrimSpace(string(data))
	}
	left, globErr := filepath.Glob(filepath.Join(dir, "tmp.*"))
	require.NoError(t, globErr)
	require.Empty(t, left, "the list is left behind")
	return installed, string(out), err
}
