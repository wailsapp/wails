package constructor

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/deploytargets"
	"github.com/wailsapp/wails/v3/internal/wake/events"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const signingProject = `version: 3
project:
  name: notes
  product_name: Notes
  identifier: com.example.notes
  version: 1.0.0
darwin:
  formats: [dmg] # the disk image
windows:
  formats: [nsis]
linux:
  formats: [deb, rpm]
`

const (
	macIdentity = "signing:\n  darwin:\n    identity: \"Developer ID Application: Notes (TEAM123456)\"\n"
	macNotary   = macIdentity + "    keychainProfile: notes-notary\n"
)

// packageList is what Deploy shows for a system, by ID.
func packageList(e *Editor, config, system string) map[string]*fluidui.Widget {
	seen := map[string]*fluidui.Widget{}
	for _, def := range e.packageWidgets("form", filepath.Dir(config), config, system) {
		seen[def.ID] = def
	}
	return seen
}

func turnSign(t *testing.T, e *Editor, config, system string, on bool) {
	t.Helper()
	flag := packageList(e, config, system)["settings:sign"]
	if flag == nil || flag.Disabled {
		t.Fatalf("no switch to turn: %+v", flag)
	}
	flag.OnEvent(fluidui.Event{Type: fluidui.Change, ID: flag.ID, Value: on})
}

func TestSignIsOffUntilSomeoneTurnsItOn(t *testing.T) {
	e, config := targetFixture(t, signingProject, macIdentity, fakeTools())
	flag := packageList(e, config, "darwin")["settings:sign"]
	if flag == nil || flag.Kind != fluidui.SwitchKind || flag.Checked || flag.Disabled {
		t.Fatalf("the switch: %+v", flag)
	}
	if signingOn(config) {
		t.Fatal("a project that says nothing about signing signs")
	}
	if got := mustRead(t, config); string(got) != signingProject {
		t.Fatalf("looking changed the file:\n%s", got)
	}
}

func TestSignIsKeptAsAProfileWails3Builds(t *testing.T) {
	e, config := targetFixture(t, signingProject, macIdentity, fakeTools())
	turnSign(t, e, config, "darwin", true)
	want := signingProject + "profiles:\n  signed:\n    targets: {darwin/" + runtime.GOARCH + ": {formats: [dmg], sign: true}}\n"
	if got := string(mustRead(t, config)); got != want {
		t.Fatalf("wails.yaml:\n%s", got)
	}
	if !signingOn(config) || !packageList(e, config, "darwin")["settings:sign"].Checked {
		t.Fatal("what was written is not read back as on")
	}
	turnSign(t, e, config, "darwin", false)
	if got := string(mustRead(t, config)); got != signingProject {
		t.Fatalf("turning it off left:\n%s", got)
	}
	if signingOn(config) {
		t.Fatal("still on")
	}
}

func TestSignKeepsWhatElseAProjectsProfilesSay(t *testing.T) {
	const mine = signingProject + "profiles:\n  ios-device: # mine\n    targets:\n      ios/arm64: {destination: device, formats: [ipa]}\n"
	e, config := targetFixture(t, mine, macIdentity, fakeTools())
	turnSign(t, e, config, "darwin", true)
	got := string(mustRead(t, config))
	if !strings.HasPrefix(got, mine) || !strings.Contains(got, "\n  signed:\n    targets: {darwin/") || !signingOn(config) {
		t.Fatalf("wails.yaml:\n%s", got)
	}
	turnSign(t, e, config, "darwin", false)
	if got := string(mustRead(t, config)); got != mine {
		t.Fatalf("turning it off left:\n%s", got)
	}
}

func TestTheSignedProfileMakesWhatTheProjectMakes(t *testing.T) {
	system := map[string]string{"darwin": "darwin", "windows": "windows"}[runtime.GOOS]
	if system == "" {
		system = "linux"
	}
	globals := map[string]string{"darwin": macNotary, "windows": "signing:\n  windows:\n    thumbprint: ABCD\n", "linux": "signing:\n  linux:\n    gpgKeyPath: /keys/notes.asc\n"}[system]
	format := wakeDefaultFormats[system][0]
	if system == "linux" {
		format = "deb"
	}
	e, config := targetFixture(t, signingProject, globals, fakeTools())
	turnSign(t, e, config, system, true)
	// Notarizing is asked for when there is something to notarize with, and only then.
	if got := string(mustRead(t, config)); strings.Contains(got, "notarize: true") != (system == "darwin") {
		t.Fatalf("wails.yaml:\n%s", got)
	}
	flag := e.formatSwitch("settings:format:"+format, format, true, false, config)
	flag.OnEvent(fluidui.Event{Type: fluidui.Change, ID: flag.ID, Value: false})
	got := string(mustRead(t, config))
	if _, profile, _ := strings.Cut(got, "profiles:"); strings.Contains(profile, format) || !strings.Contains(profile, "sign: true") {
		t.Fatalf("the profile still makes %s:\n%s", format, got)
	}
}

func TestPackageBuildsTheSignedProfileWhileSignIsOn(t *testing.T) {
	e, config := targetFixture(t, signingProject, signingGlobals(runtime.GOOS), fakeTools())
	var asked []string
	e.OnPackage = func() { asked = append(asked, "package") }
	e.OnPackageProfile = func(profile string) { asked = append(asked, "build "+profile) }
	e.packageProject()
	turnSign(t, e, config, runtime.GOOS, true)
	e.packageProject()
	turnSign(t, e, config, runtime.GOOS, false)
	e.packageProject()
	if got := strings.Join(asked, ", "); got != "package, build signed, package" {
		t.Fatalf("Package ran %s", got)
	}
}

func TestThePipelinePlansTheSignedProfileWhileSignIsOn(t *testing.T) {
	e, config := targetFixture(t, signingProject, signingGlobals(runtime.GOOS), fakeTools())
	asked := make(chan string, 4)
	e.OnPlan = func(string, []string) ([]PlannedStep, error) {
		asked <- "formats"
		return nil, nil
	}
	e.OnPlanProfile = func(_, profile string) ([]PlannedStep, error) {
		asked <- profile
		return nil, nil
	}
	next := func() string {
		t.Helper()
		// The first tick may only take in the plan that was asked for before.
		for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); {
			e.pipeline.tick(time.Now())
			select {
			case plan := <-asked:
				return plan
			case <-time.After(10 * time.Millisecond):
			}
		}
		t.Fatal("nothing asked for the plan")
		return ""
	}
	if got := next(); got != "formats" {
		t.Fatalf("off, the plan is of %s", got)
	}
	turnSign(t, e, config, runtime.GOOS, true)
	if got := next(); got != signedProfile {
		t.Fatalf("on, the plan is of %s", got)
	}
}

func TestSignCannotBeTurnedOnWithNothingToSignWith(t *testing.T) {
	e, config := targetFixture(t, signingProject, "", fakeTools())
	for system, settings := range map[string]string{"darwin": "macOS settings", "windows": "Windows settings", "linux": "Linux settings"} {
		seen := packageList(e, config, system)
		if flag := seen["settings:sign"]; flag == nil || !flag.Disabled || flag.Checked {
			t.Fatalf("%s: %+v", system, flag)
		}
		if note := seen["settings:sign:gap"]; note == nil || !strings.Contains(note.Text, settings) || !strings.Contains(note.Text, "under Signing") {
			t.Fatalf("%s says %+v", system, note)
		}
		if seen["settings:sign:open"] == nil {
			t.Fatalf("%s has no way to its settings", system)
		}
	}
	// The project's own identity counts as much as the person's.
	if err := os.WriteFile(config, []byte(signingProject+"  signing:\n    certificate: keys/notes.asc\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	seen := packageList(e, config, "linux")
	if seen["settings:sign"].Disabled || seen["settings:sign:gap"] != nil {
		t.Fatalf("a project with a key: %+v, %+v", seen["settings:sign"], seen["settings:sign:gap"])
	}
	// Wake has no signer for an AppImage, and says so of the whole build.
	if err := setFormat(config, "appimage", true); err != nil {
		t.Fatal(err)
	}
	seen = packageList(e, config, "linux")
	if !seen["settings:sign"].Disabled || !strings.Contains(seen["settings:sign:gap"].Text, "AppImage") {
		t.Fatalf("with an AppImage: %+v", seen["settings:sign:gap"])
	}
}

func TestSignLeavesSomeonesOwnSignedProfileAlone(t *testing.T) {
	const mine = signingProject + "profiles:\n  signed:\n    targets:\n      darwin/arm64: {formats: [dmg], sign: true}\n      windows/amd64: {formats: [nsis], sign: true}\n"
	e, config := targetFixture(t, mine, macIdentity, fakeTools())
	if signingOn(config) {
		t.Fatal("a profile for two platforms is not what Package makes")
	}
	turnSign(t, e, config, "darwin", true)
	if got := string(mustRead(t, config)); got != mine || !strings.Contains(e.Status, "signed") {
		t.Fatalf("%q, and wails.yaml:\n%s", e.Status, got)
	}
}

func TestSignLeftOnWithoutAnIdentityCanStillBeTurnedOff(t *testing.T) {
	on := signingProject + "profiles:\n  signed:\n    targets:\n      darwin/arm64:\n        formats: [dmg]\n        sign: true\n"
	e, config := targetFixture(t, on, "", fakeTools())
	seen := packageList(e, config, "darwin")
	if flag := seen["settings:sign"]; !flag.Checked || flag.Disabled || seen["settings:sign:gap"] == nil {
		t.Fatalf("%+v, %+v", flag, seen["settings:sign:gap"])
	}
	turnSign(t, e, config, "darwin", false)
	if got := string(mustRead(t, config)); got != signingProject {
		t.Fatalf("turning it off left:\n%s", got)
	}
}

func TestAnOlderProjectSignsFromTheCommandLine(t *testing.T) {
	dir := packageProject(t)
	seen := packageList((&Editor{}).bind(), filepath.Join(dir, "build", "config.yml"), "darwin")
	if seen["settings:sign"] != nil || seen["settings:sign:wake"] == nil || !strings.Contains(seen["settings:sign:wake"].Tooltip, "wails3 sign") {
		t.Fatalf("%+v, %+v", seen["settings:sign"], seen["settings:sign:wake"])
	}
	if short := seen["settings:sharing"]; short == nil || short.Text != "Signed for this Mac only" {
		t.Fatalf("%+v", short)
	}
}

func TestSharingSaysWhatSignDoes(t *testing.T) {
	e, config := targetFixture(t, signingProject, macNotary, fakeTools())
	sharing := func(system string) string { return packageList(e, config, system)["settings:sharing"].Text }
	if got := sharing("darwin"); got != "Signed for this Mac only" {
		t.Fatalf("off: %q", got)
	}
	if got := sharing("windows"); got != "Not signed" {
		t.Fatalf("off: %q", got)
	}
	turnSign(t, e, config, "darwin", true)
	if got := sharing("darwin"); got != "Signed and notarized" {
		t.Fatalf("on, with a keychain profile: %q", got)
	}
	if got := sharing("windows"); got != "Signed" {
		t.Fatalf("on: %q", got)
	}
	if short, full := sharingNote("darwin", true, true, false); short != "Signed, not notarized" || !strings.Contains(full, "under Notarising") {
		t.Fatalf("%q, %q", short, full)
	}
	if short, _ := sharingNote("linux", true, true, false); short == "" {
		t.Fatal("signed Linux packages say nothing")
	}
}

func TestTheSignStepSaysWhatItSignsWith(t *testing.T) {
	what := func(step events.Step) string { return wakeLook(step).what }
	if got := what(events.Step{ID: "assemble:darwin/arm64:seal", Kind: wakeSign, Target: "darwin/arm64"}); got != "Ad hoc" {
		t.Fatalf("an unsigned build: %q", got)
	}
	for target, want := range map[string]string{"darwin/arm64": "Your identity", "windows/amd64": "Your certificate", "linux/amd64": "Your PGP key"} {
		if got := what(events.Step{ID: "package:" + target + ":x:sign", Kind: wakeSign, Target: target}); got != want {
			t.Fatalf("%s: %q", target, got)
		}
	}
	signed := []PlannedStep{{Step: events.Step{ID: "package:darwin/arm64:dmg:sign", Kind: wakeSign, Target: "darwin/arm64"}}}
	e, _ := targetFixture(t, signingProject, macIdentity, fakeTools())
	e.pipeline.showWakePlan(signed)
	if got := e.pipeline.steps[0].what; got != "Your identity" {
		t.Fatalf("without a keychain profile: %q", got)
	}
	e, _ = targetFixture(t, signingProject, macNotary, fakeTools())
	e.pipeline.showWakePlan(signed)
	if got := e.pipeline.steps[0].what; got != signedAndNotarized {
		t.Fatalf("with one: %q", got)
	}
}

func TestSigningSettingsSayWhatTurnsThemOn(t *testing.T) {
	for _, target := range deploytargets.Targets() {
		for _, section := range target.Sections {
			if section.ID == "signing" && !target.Mobile && !strings.Contains(section.Note, "Sign is on") {
				t.Fatalf("%s: %q", target.ID, section.Note)
			}
		}
	}
}

// signingGlobals are a person's settings to sign on a system with, as the signing
// tests give them: the one the tests run on has to have them for Sign to be turned on.
func signingGlobals(system string) string {
	if globals, ok := map[string]string{"darwin": macIdentity, "windows": "signing:\n  windows:\n    thumbprint: ABCD\n"}[system]; ok {
		return globals
	}
	return "signing:\n  linux:\n    gpgKeyPath: /keys/notes.asc\n"
}
