//go:build linux

package commands

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/internal/dev"
	"github.com/wailsapp/wails/v3/internal/devruntime"
	"github.com/wailsapp/wails/v3/internal/report"
	"github.com/wailsapp/wails/v3/internal/wake/manifest"
	"github.com/wailsapp/wails/v3/internal/wake/pipeline"
)

// A fake adb. Behaviour is steered with CHAR_* variables; `pidof` reports a
// process once and then none, so log attachment ends by itself.
const charADB = `args="$*"
case " $CHAR_ADB_FAIL " in *" $CHAR_ANY "*) ;; esac
if [ -n "$CHAR_ADB_FAIL" ]; then case "$args" in *$CHAR_ADB_FAIL*) echo "adb broke"; exit 1;; esac; fi
case "$args" in
  "devices -l") printf 'List of devices attached\n%s\n' "${CHAR_DEVICES:-phone device model:Pixel_9}";;
  *"ro.product.cpu.abilist"*) echo "${CHAR_ABI:-x86_64,x86}";;
  *"am start"*)
    address=""; token=""; previous=""
    for a in "$@"; do
      case "$previous" in *READY_URL) address="$a";; *READY_TOKEN) token="$a";; esac
      previous="$a"
    done
    if [ -n "$CHAR_READY" ]; then curl -s -X POST -H "Authorization: Bearer $token" "$address" >/dev/null; fi;;
  *"pidof"*) if [ -f "$CHAR_LOG.pid" ]; then exit 1; fi; : > "$CHAR_LOG.pid"; echo 4242;;
  *"logcat"*) exec sleep 30;;
esac`

func charMobileRun(artifact string) manifestPipelineRun {
	key := pipeline.NodeKey("package")
	return manifestPipelineRun{
		Plan: pipeline.Plan{
			Artifacts: []pipeline.NodeKey{key},
			Nodes: map[pipeline.NodeKey]pipeline.Node{key: {
				Key: key, Output: artifact, Artifact: pipeline.ArtifactIdentity{Format: "apk"},
				Spec: pipeline.PackageSpec{Format: "apk", Project: manifest.Project{Identifier: "com.example.char"}},
			}},
		},
		Results: map[pipeline.NodeKey]pipeline.Result{},
	}
}

func charMarkReady(t *testing.T, process dev.Process) {
	t.Helper()
	values := map[string]string{}
	for _, entry := range process.(*mobileDevProcess).ready.Environment() {
		key, value, _ := strings.Cut(entry, "=")
		values[key] = value
	}
	request, err := http.NewRequest(http.MethodPost, values[devruntime.AddressEnv], nil)
	require.NoError(t, err)
	request.Header.Set("Authorization", "Bearer "+values[devruntime.TokenEnv])
	response, err := http.DefaultClient.Do(request)
	require.NoError(t, err)
	require.NoError(t, response.Body.Close())
}

// charCalls returns the fake-tool log with ports, tokens and paths removed.
func charCalls(t *testing.T, log string, scrub ...string) string {
	t.Helper()
	text := strings.NewReplacer(scrub...).Replace(charRead(t, log))
	var result []string
	for _, line := range strings.Split(text, "\n") {
		fields := strings.Fields(line)
		for index, field := range fields {
			switch {
			case strings.HasPrefix(field, "tcp:") && field != "tcp:5173":
				fields[index] = "tcp:<ready-port>"
			case strings.HasPrefix(field, "http://127.0.0.1:") && strings.HasSuffix(field, "/ready"):
				fields[index] = "http://127.0.0.1:<port>/ready"
			case len(field) == 64:
				fields[index] = "<token>"
			case strings.HasPrefix(field, "--pid="):
				fields[index] = "--pid=<pid>"
			case strings.Contains(field, "/launch-"):
				fields[index] = "<stage>/" + filepath.Base(field)
			}
		}
		result = append(result, strings.Join(fields, " "))
	}
	return strings.Join(result, "\n")
}

func charNewDevOutput() *dev.Output { return dev.NewOutput(io.Discard, report.Normal) }

func TestCharMobileDevValidation(t *testing.T) {
	var transcript strings.Builder
	for _, c := range []struct {
		host    string
		options DevOptions
	}{
		{"linux", DevOptions{Target: "bad"}},
		{"linux", DevOptions{Target: "android/arm64", Profile: "p"}},
		{"linux", DevOptions{Target: "ios/arm64"}},
		{"darwin", DevOptions{Target: "ios/amd64"}},
		{"linux", DevOptions{Target: "android/arm64", Host: "0.0.0.0"}},
		{"linux", DevOptions{Target: "android/arm64", Destination: "device"}},
		{"darwin", DevOptions{Target: "ios/arm64", Emulator: "e"}},
		{"darwin", DevOptions{Target: "ios/arm64", Destination: "bad"}},
		{"darwin", DevOptions{Target: "ios/arm64", Destination: "device", Host: "127.0.0.1"}},
		{"darwin", DevOptions{Target: "ios/arm64", Destination: "device", Host: "192.0.2.1"}},
		{"darwin", DevOptions{Target: "ios/arm64", Destination: "device", Host: "192.0.2.1", Device: "d"}},
		{"linux", DevOptions{Target: "android/arm64", Plan: true}},
	} {
		charHostOS(t, c.host)
		cleanup, err := configureMobileDev(context.Background(), &c.options, nil, &dev.Operations{})
		fmt.Fprintf(&transcript, "%s %s dest=%q host=%q device=%q plan=%v: %s\n", c.host, c.options.Target, c.options.Destination, c.options.Host, c.options.Device, c.options.Plan, charErr(err))
		if err == nil {
			cleanup()
		}
	}
	charSnapshot(t, "mobile_dev_validation.txt", transcript.String())
}

func TestCharMobileDevBuildOptions(t *testing.T) {
	loaded := &manifest.Loaded{}
	loaded.Config.Selected = manifest.Profile{Name: "release"}
	var transcript strings.Builder
	for _, c := range []struct{ target, destination string }{{"android/arm64", ""}, {"ios/arm64", "simulator"}, {"ios/arm64", "device"}} {
		goos, arch, _ := strings.Cut(c.target, "/")
		got := mobileDevBuildOptions(context.Background(), &DevOptions{Destination: c.destination, Tags: "a,b"}, loaded, goos, arch, "http://u", 7)
		fmt.Fprintf(&transcript, "%s %s: verb=%s os=%q arch=%q dev=%v tags=%v env=%v formats=%v profile=%+v\n",
			c.target, c.destination, got.Verb, got.TargetOS, got.TargetArch, got.Development, got.Tags, got.Environment, got.Formats, got.Loaded.Config.Selected)
	}
	assert.Equal(t, "release", loaded.Config.Selected.Name)
	charSnapshot(t, "mobile_dev_build_options.txt", transcript.String())
}

func TestCharAndroidDevLaunch(t *testing.T) {
	dir, log := charTools(t)
	charStub(t, dir, "adb", charADB)
	root := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(root, ".wails", "dev"), 0o755))
	artifact := charWrite(t, filepath.Join(root, "bin", "app.apk"), "apk")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ops := &dev.Operations{
		Build: nil,
	}
	options := &DevOptions{Target: "android/amd64", Device: "phone"}
	cleanup, err := configureMobileDev(ctx, options, charNewDevOutput(), ops)
	require.NoError(t, err)
	defer cleanup()
	require.NoError(t, ops.ValidateTarget("", ""))

	run := charMobileRun("bin/app.apk")
	path, err := ops.BinaryPath(root, run, "android", "amd64")
	require.NoError(t, err)
	assert.Equal(t, artifact, path)

	process, err := ops.StartApp(root, path, "http://127.0.0.1:5173", 5173, nil)
	require.NoError(t, err)
	mobile := process.(*mobileDevProcess)
	assert.True(t, mobile.NeedsStopBeforeReplacement())
	assert.NotEqual(t, artifact, mobile.artifact)
	assert.Equal(t, "apk", charRead(t, mobile.artifact))
	charMarkReady(t, process)
	require.NoError(t, ops.WaitReady(ctx, process, 10*time.Second))
	require.Eventually(t, func() bool { return strings.Contains(charRead(t, log), "logcat") }, 10*time.Second, 20*time.Millisecond)
	select {
	case <-process.Done():
	case <-time.After(10 * time.Second):
		t.Fatal("log attachment did not end after the application exited")
	}
	process.Stop(time.Second)
	process.Stop(time.Second)
	scrub := []string{root, "<root>"}
	calls := charCalls(t, log, scrub...)
	// Log attachment runs concurrently with the test; keep only ordered calls.
	var ordered []string
	for _, line := range strings.Split(calls, "\n") {
		if !strings.Contains(line, "devices -l") && !strings.Contains(line, "pidof") && !strings.Contains(line, "logcat") {
			ordered = append(ordered, line)
		}
	}
	charSnapshot(t, "mobile_dev_android_calls.txt", strings.Join(ordered, "\n"))

	// Restoring relaunches the staged APK; the app reports ready itself.
	t.Setenv("CHAR_READY", "1")
	restored, err := ops.RestoreApp(ctx, root, process, "http://127.0.0.1:5173", 5173)
	require.NoError(t, err)
	restored.Stop(time.Second)
	restored.(*mobileDevProcess).Discard()
	assert.NoFileExists(t, restored.(*mobileDevProcess).artifact)

	t.Setenv("CHAR_READY", "")
	cancelled, stop := context.WithCancel(ctx)
	stop()
	_, err = ops.RestoreApp(cancelled, root, process, "http://127.0.0.1:5173", 5173)
	assert.ErrorIs(t, err, context.Canceled)

	for _, failure := range []string{"install", "reverse", "shell"} {
		require.NoError(t, os.WriteFile(log, nil, 0o644))
		t.Setenv("CHAR_ADB_FAIL", failure)
		_, err := ops.StartApp(root, artifact, "http://127.0.0.1:5173", 5173, nil)
		assert.ErrorContains(t, err, "adb broke", failure)
	}
	t.Setenv("CHAR_ADB_FAIL", "")
	_, err = ops.StartApp(root, filepath.Join(root, "absent.apk"), "u", 1, nil)
	assert.Error(t, err)
	_, err = launchAndroidDev(ctx, charNewDevOutput(), "phone", root, artifact, nil, nil, 1, "")
	assert.EqualError(t, err, "Android development plan has no application identifier")

	process.(*mobileDevProcess).Discard()
	cleanup()
	entries, err := os.ReadDir(filepath.Join(root, ".wails", "dev"))
	require.NoError(t, err)
	assert.Empty(t, entries)
}

func TestCharAndroidDevTargetValidation(t *testing.T) {
	dir, _ := charTools(t)
	charStub(t, dir, "adb", charADB)
	validate := func(options DevOptions) error {
		ops := &dev.Operations{}
		cleanup, err := configureMobileDev(context.Background(), &options, charNewDevOutput(), ops)
		require.NoError(t, err)
		defer cleanup()
		_, err = ops.BinaryPath(t.TempDir(), manifestPipelineRun{}, "android", "amd64")
		assert.EqualError(t, err, "development build produced no installable android artifact")
		return ops.ValidateTarget("", "")
	}
	assert.NoError(t, validate(DevOptions{Target: "android/amd64"}))
	assert.EqualError(t, validate(DevOptions{Target: "android/arm64"}), "device architecture is amd64; use --target android/amd64")
	assert.ErrorContains(t, validate(DevOptions{Target: "android/amd64", Device: "other"}), "Android device other is not connected")
	t.Setenv("CHAR_ADB_FAIL", "abilist")
	assert.Error(t, validate(DevOptions{Target: "android/amd64"}))
}

// charIOSTools fakes xcrun and PlistBuddy and pretends the host is macOS.
func charIOSTools(t *testing.T) (log string) {
	t.Helper()
	dir, log := charTools(t)
	charHostOS(t, "darwin")
	previous := plistBuddyPath
	t.Cleanup(func() { plistBuddyPath = previous })
	plistBuddyPath = charStub(t, dir, "PlistBuddy", `[ -z "$CHAR_PLIST_FAIL" ] || exit 1; echo com.example.ios`)
	charStub(t, dir, "xcrun", `if [ -n "$CHAR_XCRUN_FAIL" ]; then case "$*" in *$CHAR_XCRUN_FAIL*) echo "xcrun broke"; exit 1;; esac; fi
case "$*" in
  "simctl list devices booted -j") printf '%s' "${CHAR_SIMS}";;
  *--console*) env | grep ^SIMCTL_CHILD_ | sed 's/=.*//' | sort >> "$CHAR_LOG.env"; exec sleep 30;;
esac`)
	t.Setenv("CHAR_SIMS", `{"devices":{"com.apple.CoreSimulator.SimRuntime.iOS-18":[{"udid":"SIM-1"}],"watchOS":[{"udid":"W"}]}}`)
	return log
}

func TestCharIOSSimulatorSelection(t *testing.T) {
	log := charIOSTools(t)
	device, err := selectIOSDevSimulator(context.Background(), "")
	require.NoError(t, err)
	assert.Equal(t, "SIM-1", device)
	device, err = selectIOSDevSimulator(context.Background(), "CHOSEN")
	require.NoError(t, err)
	assert.Equal(t, "CHOSEN", device)
	charSnapshot(t, "mobile_ios_simulator_calls.txt", charRead(t, log))

	t.Setenv("CHAR_SIMS", `{"devices":{"iOS":[{"udid":"a"},{"udid":"b"}]}}`)
	_, err = selectIOSDevSimulator(context.Background(), "")
	assert.EqualError(t, err, "multiple iOS simulators are booted; select one with --device")
	t.Setenv("CHAR_SIMS", `{"devices":{}}`)
	_, err = selectIOSDevSimulator(context.Background(), "")
	assert.ErrorContains(t, err, "no iOS simulator is booted")
	t.Setenv("CHAR_SIMS", `nonsense`)
	_, err = selectIOSDevSimulator(context.Background(), "")
	assert.Error(t, err)
	t.Setenv("CHAR_XCRUN_FAIL", "list")
	_, err = selectIOSDevSimulator(context.Background(), "")
	assert.ErrorContains(t, err, "xcrun broke")
}

func TestCharIOSDevLaunch(t *testing.T) {
	for _, destination := range []string{"simulator", "device"} {
		t.Run(destination, func(t *testing.T) {
			log := charIOSTools(t)
			root := t.TempDir()
			require.NoError(t, os.MkdirAll(filepath.Join(root, ".wails", "dev"), 0o755))
			artifact := filepath.Join(root, "bin", "app.app.signed")
			charWrite(t, filepath.Join(artifact, "Info.plist"), "plist")
			// The readiness listener binds the host, so use loopback even for
			// the device path; validation of the LAN address is bypassed here.
			options := &DevOptions{Target: "ios/arm64", Destination: destination, Device: "DEV", Host: "127.0.0.1"}
			ops := &dev.Operations{}
			launchOptions := *options
			launchOptions.Plan = false
			if destination == "device" {
				options.Host = "192.0.2.1"
			}
			cleanup, err := configureMobileDev(context.Background(), options, charNewDevOutput(), ops)
			require.NoError(t, err)
			defer cleanup()
			require.NoError(t, ops.ValidateTarget("", ""))
			options.Host = "127.0.0.1"

			process, err := ops.StartApp(root, artifact, "http://127.0.0.1:5173", 5173, []string{"--flag", "value"})
			require.NoError(t, err)
			assert.Equal(t, "app.app", filepath.Base(process.(*mobileDevProcess).artifact))
			require.Eventually(t, func() bool { return strings.Contains(charRead(t, log), "--console") }, 10*time.Second, 20*time.Millisecond)
			if destination == "simulator" {
				require.Eventually(t, func() bool { return strings.Contains(charRead(t, log+".env"), "TOKEN") }, 10*time.Second, 20*time.Millisecond)
				charSnapshot(t, "mobile_dev_ios_child_env.txt", charRead(t, log+".env"))
			}
			process.Stop(time.Second)
			// The environment is a JSON map argument holding a port and token.
			calls := charCalls(t, log, root, "<root>")
			lines := strings.Split(calls, "\n")
			for index, line := range lines {
				if before, rest, ok := strings.Cut(line, "--environment-variables {"); ok {
					_, after, _ := strings.Cut(rest, "} ")
					lines[index] = before + "--environment-variables <json> " + after
				}
			}
			charSnapshot(t, "mobile_dev_ios_"+destination+"_calls.txt", strings.Join(lines, "\n"))

			for _, failure := range []string{"install", "console-never"} {
				if failure == "install" {
					t.Setenv("CHAR_XCRUN_FAIL", failure)
					_, err = ops.StartApp(root, artifact, "u", 1, nil)
					assert.ErrorContains(t, err, "xcrun broke")
				}
			}
			t.Setenv("CHAR_PLIST_FAIL", "1")
			_, err = ops.StartApp(root, artifact, "u", 1, nil)
			assert.ErrorContains(t, err, "PlistBuddy")
		})
	}
}

func TestCharTrackMobileDevArtifact(t *testing.T) {
	root := t.TempDir()
	charWrite(t, filepath.Join(root, "bin", "app.apk"), "one")
	loaded := &manifest.Loaded{}
	loaded.Config.Root = root
	buildErr, readyErr := error(nil), error(nil)
	ops := &dev.Operations{
		Build: func(context.Context, *manifest.Loaded, string, string, string, int) (manifestPipelineRun, error) {
			run := charMobileRun("bin/app.apk")
			run.Results = nil
			return run, buildErr
		},
		BinaryPath: func(string, manifestPipelineRun, string, string) (string, error) { return "p", nil },
		WaitReady:  func(context.Context, dev.Process, time.Duration) error { return readyErr },
	}
	trackMobileDevArtifact(ops)
	build := func() manifestPipelineRun {
		run, err := ops.Build(context.Background(), loaded, "android", "arm64", "", 0)
		require.NoError(t, err)
		return run
	}
	first := build()
	assert.NotEmpty(t, mobileDevArtifactDigest(first))
	assert.True(t, ops.BackendChanged(first, "", ""), "nothing is active yet")
	_, err := ops.BinaryPath(root, first, "android", "arm64")
	require.NoError(t, err)
	readyErr = assert.AnError
	assert.Error(t, ops.WaitReady(context.Background(), nil, 0))
	assert.True(t, ops.BackendChanged(first, "", ""), "a failed launch stays eligible")
	readyErr = nil
	require.NoError(t, ops.WaitReady(context.Background(), nil, 0))
	assert.False(t, ops.BackendChanged(build(), "", ""))
	charWrite(t, filepath.Join(root, "bin", "app.apk"), "two")
	assert.True(t, ops.BackendChanged(build(), "", ""))
	assert.True(t, ops.BackendChanged(manifestPipelineRun{}, "", ""))

	require.NoError(t, os.Remove(filepath.Join(root, "bin", "app.apk")))
	_, err = ops.Build(context.Background(), loaded, "android", "arm64", "", 0)
	assert.Error(t, err)
	buildErr = assert.AnError
	_, err = ops.Build(context.Background(), loaded, "android", "arm64", "", 0)
	assert.ErrorIs(t, err, assert.AnError)
}

// charRunBuild replaces the native build used by `wails3 run` for mobile.
func charRunBuild(t *testing.T, result error) {
	t.Helper()
	previous := mobileRunPipeline
	t.Cleanup(func() { mobileRunPipeline = previous })
	mobileRunPipeline = func(manifestRunOptions) (manifestPipelineRun, error) { return manifestPipelineRun{}, result }
}

func TestCharRunAndroidApplication(t *testing.T) {
	dir, log := charTools(t)
	charStub(t, dir, "adb", charADB)
	loaded := &manifest.Loaded{}
	loaded.Config.Root = t.TempDir()
	plan := charMobileRun("bin/app.apk").Plan
	run := func(arch string, plan pipeline.Plan) error {
		_ = os.Remove(log + ".pid")
		require.NoError(t, os.WriteFile(log, nil, 0o644))
		return runMobileApplication(context.Background(), &RunOptions{}, manifest.Run{}, manifestRunOptions{Loaded: loaded}, plan, "/out/app.apk", "android", arch)
	}
	charRunBuild(t, nil)
	_, err := charOutput(t, func() error { return run("amd64", plan) })
	require.NoError(t, err)
	var ordered []string
	for _, line := range strings.Split(charCalls(t, log), "\n") {
		if strings.Contains(line, "install") || strings.Contains(line, "am ") {
			ordered = append(ordered, line)
		}
	}
	charSnapshot(t, "mobile_run_android_calls.txt", strings.Join(ordered, "\n")+"\n")
	assert.EqualError(t, run("arm64", plan), "device architecture is amd64; use --target android/amd64")
	assert.EqualError(t, run("universal", pipeline.Plan{}), "Android plan has no APK application identity")
	charRunBuild(t, assert.AnError)
	assert.ErrorIs(t, run("amd64", plan), assert.AnError)
}

func TestCharRunIOSApplication(t *testing.T) {
	log := charIOSTools(t)
	loaded := &manifest.Loaded{}
	loaded.Config.Root = t.TempDir()
	charRunBuild(t, nil)
	settings := manifest.Run{Args: []string{"one"}, Environment: map[string]string{"KEY": "va lue"}}
	var transcript strings.Builder
	run := func(label, destination, failure string) {
		require.NoError(t, os.WriteFile(log, nil, 0o644))
		t.Setenv("CHAR_XCRUN_FAIL", failure)
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		// The fake console command sleeps; failing it instead ends the run.
		err := runMobileApplication(ctx, &RunOptions{Destination: destination, Device: "DEV"}, settings, manifestRunOptions{Loaded: loaded}, pipeline.Plan{}, "/out/app.app", "ios", "arm64")
		message := charErr(err)
		fmt.Fprintf(&transcript, "## %s\n%serror: %s\n", label, charRead(t, log), strings.ReplaceAll(message, filepath.Dir(plistBuddyPath), "<tools>"))
	}
	run("simulator", "", "--console")
	run("device", "device", "--console")
	run("simulator install fails", "", "install")
	t.Setenv("CHAR_PLIST_FAIL", "1")
	run("no bundle identifier", "", "--console")
	charRunBuild(t, assert.AnError)
	run("build fails", "", "--console")
	charSnapshot(t, "mobile_run_ios.txt", transcript.String())
	run("no simulator", "", "bootstatus")
}

func TestCharConfigureRunTarget(t *testing.T) {
	var transcript strings.Builder
	for _, c := range []struct {
		host, goos string
		options    RunOptions
	}{
		{"linux", "android", RunOptions{Destination: "device"}},
		{"linux", "android", RunOptions{Device: "a", Emulator: "b"}},
		{"linux", "android", RunOptions{}},
		{"linux", "ios", RunOptions{}},
		{"darwin", "ios", RunOptions{Emulator: "e"}},
		{"darwin", "ios", RunOptions{Destination: "x"}},
		{"darwin", "ios", RunOptions{Destination: "device"}},
		{"darwin", "ios", RunOptions{Destination: "device", Device: "d"}},
		{"linux", "linux", RunOptions{Device: "d"}},
		{"linux", "linux", RunOptions{}},
	} {
		charHostOS(t, c.host)
		build := manifestRunOptions{Loaded: &manifest.Loaded{}, TargetOS: c.goos, TargetArch: "arm64"}
		err := configureRunTarget(&c.options, c.goos, "arm64", manifest.Run{}, &build)
		fmt.Fprintf(&transcript, "%s %s %+v: err=%s os=%q formats=%v profile=%+v\n", c.host, c.goos, c.options, charErr(err), build.TargetOS, build.Formats, build.Loaded.Config.Selected)
	}
	assert.Error(t, configureRunTarget(&RunOptions{}, "android", "arm64", manifest.Run{Args: []string{"a"}}, &manifestRunOptions{}))
	charSnapshot(t, "run_targets.txt", transcript.String())
}

func TestCharAndroidToolWrappers(t *testing.T) {
	dir, log := charTools(t)
	charStub(t, dir, "adb", charADB)
	charStub(t, dir, "emulator", `[ -z "$CHAR_EMULATOR_FAIL" ] || { echo nope; exit 1; }; printf 'zulu\n\nalpha\n'`)
	ctx := context.Background()
	avds, err := listAndroidAVDs(ctx)
	require.NoError(t, err)
	assert.Equal(t, []string{"alpha", "zulu"}, avds)
	t.Setenv("CHAR_EMULATOR_FAIL", "1")
	_, err = listAndroidAVDs(ctx)
	assert.ErrorContains(t, err, "list Android emulators: nope")

	require.NoError(t, stopAndroidEmulator(ctx, "emulator-1"))
	abi, err := androidDeviceABI(ctx, "phone")
	require.NoError(t, err)
	assert.Equal(t, "amd64", abi)
	t.Setenv("CHAR_ABI", "armeabi")
	_, err = androidDeviceABI(ctx, "phone")
	assert.ErrorContains(t, err, `unsupported ABI list "armeabi"`)
	t.Setenv("CHAR_ABI", "arm64-v8a")
	abi, err = androidDeviceABI(ctx, "phone")
	require.NoError(t, err)
	assert.Equal(t, "arm64", abi)

	state, found, err := androidDeviceConnectionState(ctx, "phone")
	require.NoError(t, err)
	assert.True(t, found)
	assert.Equal(t, "device", state)
	_, found, err = androidDeviceConnectionState(ctx, "missing")
	require.NoError(t, err)
	assert.False(t, found)

	t.Setenv("CHAR_ADB_FAIL", "emu")
	assert.ErrorContains(t, stopAndroidEmulator(ctx, "emulator-1"), "adb broke")
	t.Setenv("CHAR_ADB_FAIL", "devices")
	_, _, err = androidDeviceConnectionState(ctx, "phone")
	assert.ErrorContains(t, err, "list Android devices: adb broke")
	t.Setenv("CHAR_ADB_FAIL", "pidof")
	_, err = androidApplicationProcessID(ctx, "phone", "pkg")
	assert.ErrorContains(t, err, "adb pidof: adb broke")
	assert.Contains(t, charRead(t, log), "adb -s emulator-1 emu kill")

	charStub(t, dir, "adb", `case "$*" in *blank*) exit 0;; *) echo junk;; esac`)
	pid, err := androidApplicationProcessID(ctx, "phone", "blank")
	require.NoError(t, err)
	assert.Empty(t, pid)
	_, err = androidApplicationProcessID(ctx, "phone", "pkg")
	assert.ErrorContains(t, err, `adb returned invalid process ID "junk"`)
}

func TestCharAttachAndroidApplication(t *testing.T) {
	dir, log := charTools(t)
	charStub(t, dir, "adb", charADB)
	_, err := charOutput(t, func() error {
		return attachAndroidApplication(context.Background(), androidDevice{Serial: "phone"}, "com.example.char")
	})
	require.NoError(t, err)
	assert.Contains(t, charRead(t, log), "logcat --pid=4242 -v brief")
}

func TestCharBuildAndroidDevelopmentAPKErrors(t *testing.T) {
	t.Chdir(t.TempDir())
	_, _, err := buildAndroidDevelopmentAPK(context.Background(), "", "arm64")
	assert.Error(t, err)
	root, err := os.Getwd()
	require.NoError(t, err)
	require.NoError(t, manifest.WriteMinimal(root, manifest.Project{Name: "app", ProductName: "App", Identifier: "com.example.app", Version: "1.0.0"}))
	_, _, err = buildAndroidDevelopmentAPK(context.Background(), "missing", "arm64")
	assert.Error(t, err)
	operations := realAndroidDeployOperations()
	id, err := operations.packageID("")
	require.NoError(t, err)
	assert.Equal(t, "com.example.app", id)
}
