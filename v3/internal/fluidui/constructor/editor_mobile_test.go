package constructor

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/deploytargets"
	"github.com/wailsapp/wails/v3/internal/wake/events"
	"github.com/wailsapp/wails/v3/internal/wake/manifest"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const phoneProject = targetProject + "ios:\n  formats: [ipa]\nandroid:\n  formats: [aab]\n"

// fakeBuilds is a computer that can build for both phones, on which name is set.
func fakeBuilds(variable string) *deploytargets.Host {
	host := fakeTools("go", "java")
	host.OS = "darwin"
	host.Getenv = func(name string) string {
		switch name {
		case "ANDROID_HOME":
			return "/sdk"
		case variable:
			return "secret"
		}
		return ""
	}
	host.IsDir = func(path string) bool { return strings.HasPrefix(path, "/sdk") }
	host.Glob = func(string) ([]string, error) { return []string{"/sdk/ndk/29"}, nil }
	return host
}

// asks records what the buttons of a phone's page ask for.
type asks struct {
	profiles, built  []string
	packaged, signed []string
}

func listen(e *Editor) *asks {
	a := &asks{}
	e.OnPackageProfile = func(profile string) { a.profiles = append(a.profiles, profile) }
	e.OnBuildTarget = func(target string) { a.built = append(a.built, target) }
	e.OnPackageTarget = func(target string, formats []string) {
		a.packaged = append(a.packaged, target+" "+strings.Join(formats, ","))
	}
	e.OnSignTarget = func(target string, formats []string) {
		a.signed = append(a.signed, target+" "+strings.Join(formats, ","))
	}
	return a
}

func manifestText(t *testing.T, config string) string {
	t.Helper()
	data, err := os.ReadFile(config)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// TestNoPhoneIsOfferedForAGPUProject: FluidUI has no phone backend, so Deploy has no row,
// tab or page for iOS or Android, even for a project whose wails.yaml lists both, and
// a page asked for by name stays shut.
func TestNoPhoneIsOfferedForAGPUProject(t *testing.T) {
	if phonesOffered {
		t.Skip("phones are offered")
	}
	host := macTools("go", "java", "xcode") // where iOS would otherwise be offered
	for _, project := range []string{targetProject, phoneProject} {
		e, _ := targetFixture(t, project, "", host)
		for _, phone := range []string{"ios", "android"} {
			for _, id := range []string{"settings:target:" + phone + ":label", "settings:target:" + phone + ":add", "settings:target:" + phone + ":open"} {
				if _, shown := e.UI.Lookup(id); shown {
					t.Fatalf("Deploy shows %s", id)
				}
			}
			e.ShowTargets(phone)
			if e.targets.page == phone {
				t.Fatalf("the %s page opened", phone)
			}
		}
		openPage(t, e, "linux")
		for _, phone := range []string{"ios", "android"} {
			if _, shown := e.UI.Lookup("target:nav:" + phone); shown {
				t.Fatalf("the targets bar has %s", phone)
			}
		}
		if _, ok := e.UI.Lookup("settings:phones-note"); ok {
			t.Fatal("Deploy talks about phones")
		}
	}
}

func TestAPhoneIsAddedToAProjectInOneClick(t *testing.T) {
	if !phonesOffered {
		t.Skip("Deploy offers no phone: see phonesOffered")
	}
	e, config := targetFixture(t, targetProject, "", fakeBuilds(""))
	for _, page := range []struct{ id, format string }{{"ios", "ipa"}, {"android", "aab"}} {
		e.deployDirty = true
		e.Tick()
		layoutEditor(t, e, fluidui.Rect{W: 1280, H: 800})
		lookup(t, e, "settings:target:"+page.id+":add")
		if projectHasTarget(config, page.id) {
			t.Fatal("offering it changed the project")
		}
		pressWidget(t, e, "settings:target:"+page.id+":add")
		e.Tick()
		if !projectHasTarget(config, page.id) {
			t.Fatalf("%s was not added", page.id)
		}
		if e.targets.page != page.id {
			t.Fatalf("the %q page is open", e.targets.page)
		}
		chosen, err := chosenFormats(config)
		if err != nil || !slices.Contains(chosen, page.format) {
			t.Fatalf("chose %v %v", chosen, err)
		}
		e.ShowTargets("")
	}
	text := manifestText(t, config)
	if !strings.Contains(text, "language: French # le mien") || !strings.HasPrefix(text, "# my project") {
		t.Fatalf("the project lost what it had:\n%s", text)
	}
	loaded, err := manifest.Load(filepath.Dir(config), iosDeviceProfile)
	if err != nil {
		t.Fatalf("Wake refuses what was written: %v\n%s", err, text)
	}
	want := []manifest.ProfileTarget{{Target: "ios/arm64", Formats: []string{"ipa"}, Destination: "device"}}
	if !reflect.DeepEqual(loaded.Config.Selected.Targets, want) {
		t.Fatalf("the profile is %+v", loaded.Config.Selected.Targets)
	}
}

func TestThePageOfAPhoneNotAddedOffersOnlyThat(t *testing.T) {
	if !phonesOffered {
		t.Skip("Deploy offers no phone: see phonesOffered")
	}
	e, config := targetFixture(t, targetProject, "", fakeBuilds(""))
	openPage(t, e, "android")
	if _, shown := e.UI.Lookup(fieldWidgetID("android.minimum_sdk")); shown {
		t.Fatal("a field to fill in for something not added")
	}
	pressWidget(t, e, "target:add:android")
	e.Tick()
	if !projectHasTarget(config, "android") {
		t.Fatal("not added")
	}
	lookup(t, e, fieldWidgetID("android.minimum_sdk"))
}

func TestAddingAPhoneAllowsItsPlatform(t *testing.T) {
	project := strings.Replace(targetProject, "  version: 1.0.0\n", "  version: 1.0.0\n  supported_platforms: [windows]\n", 1)
	e, config := targetFixture(t, project, "", fakeBuilds(""))
	e.addPhone(deploytargets.Target{ID: "android", Label: "Android"}, config)
	loaded, err := manifest.Load(filepath.Dir(config), "")
	if err != nil {
		t.Fatal(err)
	}
	if got := loaded.Config.Project.SupportedPlatforms; !reflect.DeepEqual(got, []string{"windows", "android"}) {
		t.Fatalf("platforms %v", got)
	}
}

func TestAProjectOnATaskfileIsToldWhyNotRatherThanOffered(t *testing.T) {
	if !phonesOffered {
		t.Skip("Deploy offers no phone: see phonesOffered")
	}
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	e, _ := deployFixture(t)
	settleTools(t, e)
	e.deployDirty = true
	e.Tick()
	layoutEditor(t, e, fluidui.Rect{W: 1280, H: 800})
	lookup(t, e, "settings:target:android:wake")
	openPage(t, e, "android")
	if _, shown := e.UI.Lookup("target:add:android"); shown {
		t.Fatal("offered what would do nothing")
	}
	lookup(t, e, "target:phone-note")
}

func TestPackageForIOSWaitsForWhatADeviceNeeds(t *testing.T) {
	if !phonesOffered {
		t.Skip("Deploy offers no phone: see phonesOffered")
	}
	e, config := targetFixture(t, phoneProject, "", fakeBuilds(""))
	a := listen(e)
	openPage(t, e, "ios")
	if !lookup(t, e, "target:package").Disabled {
		t.Fatal("an .ipa nothing would install")
	}
	if !strings.Contains(lookup(t, e, "target:package:reason").Text, "Signing identity") {
		t.Fatal("no reason")
	}
	// The Simulator asks for neither, and says how it is made.
	pressWidget(t, e, "target:package:simulator")
	e.Tick()
	if !reflect.DeepEqual(a.built, []string{"ios/arm64"}) || e.targets.page != "" {
		t.Fatalf("built %v, page %q", a.built, e.targets.page)
	}
	openPage(t, e, "ios")
	leave(t, e, fieldWidgetID("ios.identity"), "Apple Distribution: Ada (ABCDE12345)")
	leave(t, e, fieldWidgetID("ios.provisioning_profile"), "signing/app.mobileprovision")
	if lookup(t, e, "target:package").Disabled {
		t.Fatal("nothing stands in the way")
	}
	if strings.Contains(manifestText(t, config), "profiles:") {
		t.Fatal("a profile before it was needed, in a project that had none")
	}
	pressWidget(t, e, "target:package")
	e.Tick()
	if !reflect.DeepEqual(a.profiles, []string{iosDeviceProfile}) {
		t.Fatalf("asked for %v", a.profiles)
	}
	if !strings.Contains(manifestText(t, config), "ios/arm64: {destination: device, formats: [ipa]}") {
		t.Fatal("an older project was not given the profile it builds")
	}
	// iOS signs as it assembles: a profile that asked to sign would be refused without
	// an identity, and is not needed with one.
	if strings.Contains(manifestText(t, config), "sign: true") {
		t.Fatal("signing belongs to the identity")
	}
}

func TestAProfileOfThePersonsOwnIsUsed(t *testing.T) {
	project := phoneProject + "profiles:\n  store:\n    targets:\n      ios/arm64:\n        destination: device\n        formats: [ipa]\n"
	_, config := targetFixture(t, project, "", fakeBuilds(""))
	if profile, err := deviceProfile(config); err != nil || profile != "store" {
		t.Fatalf("%q %v", profile, err)
	}
	if strings.Contains(manifestText(t, config), iosDeviceProfile) {
		t.Fatal("added a second")
	}
}

func TestAProfileThatTakesTheNameIsNotOverwritten(t *testing.T) {
	project := phoneProject + "profiles:\n  ios-device:\n    targets:\n      ios/arm64:\n        destination: simulator\n"
	_, config := targetFixture(t, project, "", fakeBuilds(""))
	before := manifestText(t, config)
	if _, err := deviceProfile(config); err == nil {
		t.Fatal("said nothing")
	}
	if manifestText(t, config) != before {
		t.Fatal("changed it")
	}
}

func TestPackageForAndroidAndSigningIt(t *testing.T) {
	if !phonesOffered {
		t.Skip("Deploy offers no phone: see phonesOffered")
	}
	e, _ := targetFixture(t, phoneProject, "", fakeBuilds("UPLOAD_PASSWORD"))
	a := listen(e)
	openPage(t, e, "android")
	if !lookup(t, e, "target:package:sign").Disabled {
		t.Fatal("signing with nothing to sign with")
	}
	pressWidget(t, e, "target:package")
	e.Tick()
	// A phone, not this computer: and only Wake's one production format.
	if !reflect.DeepEqual(a.packaged, []string{"android/arm64 aab"}) {
		t.Fatalf("asked for %v", a.packaged)
	}
	openPage(t, e, "android")
	leave(t, e, fieldWidgetID("android.certificate"), "signing/upload.jks")
	leave(t, e, fieldWidgetID("android.key_alias"), "upload")
	leave(t, e, fieldWidgetID("android.credential"), "NOT_THERE")
	if !strings.Contains(lookup(t, e, "target:package:reason").Text, "NOT_THERE is not set") {
		t.Fatal("no word about the password")
	}
	leave(t, e, fieldWidgetID("android.credential"), "UPLOAD_PASSWORD")
	pressWidget(t, e, "target:package:sign")
	e.Tick()
	if !reflect.DeepEqual(a.signed, []string{"android/arm64 aab"}) {
		t.Fatalf("asked for %v", a.signed)
	}
}

func TestAPhoneSaysWhichToolItLacks(t *testing.T) {
	if !phonesOffered {
		t.Skip("Deploy offers no phone: see phonesOffered")
	}
	host := fakeTools("go")
	host.OS = "darwin"
	host.Output = func(string, ...string) (string, error) { return "", os.ErrNotExist }
	e, _ := targetFixture(t, phoneProject, "", host)
	listen(e)
	openPage(t, e, "android")
	if !lookup(t, e, "target:package").Disabled {
		t.Fatal("packaging without Java")
	}
	if needs := lookup(t, e, "target:package:needs"); needs.Text != "Needs Java" {
		t.Fatalf("says %q", needs.Text)
	}
	pressWidget(t, e, "target:package:needs")
	if e.targets.page != pageTools {
		t.Fatalf("went to %q", e.targets.page)
	}
}

// TestIOSIsGreyedOutOffAMac: only a Mac builds for iOS, so on any other computer its
// tab, its page and its row are not offered, and its row says why. A Mac offers it, and
// Android, whose tools can be had anywhere, is offered everywhere.
func TestIOSIsGreyedOutOffAMac(t *testing.T) {
	if !phonesOffered {
		t.Skip("Deploy offers no phone: see phonesOffered")
	}
	for _, test := range []struct {
		name, manifest, system string
		greyed                 bool
	}{
		{"not added, on Linux", targetProject, "linux", true},
		{"added, on Linux", phoneProject, "linux", true},
		{"not added, on Windows", targetProject, "windows", true},
		{"not added, on a Mac", targetProject, "darwin", false},
		{"added, on a Mac", phoneProject, "darwin", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			host := fakeTools("go", "java", "xcode")
			host.OS = test.system
			e, _ := targetFixture(t, test.manifest, "", host)
			for _, id := range []string{"settings:target:ios:label", "settings:target:ios:open"} {
				if lookup(t, e, id).Disabled != test.greyed {
					t.Fatalf("%s disabled %v", id, !test.greyed)
				}
			}
			if needs, shown := e.UI.Lookup("settings:target:ios:needs"); test.greyed && (!shown || needs.Text != "Needs A Mac" || needs.Kind != fluidui.TextKind) {
				t.Fatalf("the row says %+v", needs)
			}
			if _, offered := e.UI.Lookup("settings:target:ios:add"); test.greyed && offered {
				t.Fatal("the row offers to add iOS")
			}
			openPage(t, e, "linux")
			if tab := lookup(t, e, "target:nav:ios"); tab.Disabled != test.greyed {
				t.Fatalf("the iOS tab disabled %v", tab.Disabled)
			}
			openPage(t, e, "ios")
			if (e.targets.page == "ios") == test.greyed {
				t.Fatalf("the iOS page is %q", e.targets.page)
			}
			if lookup(t, e, "target:nav:android").Disabled {
				t.Fatal("Android is greyed out")
			}
		})
	}
}

func TestAFormatTurnedOffCannotBePackaged(t *testing.T) {
	if !phonesOffered {
		t.Skip("Deploy offers no phone: see phonesOffered")
	}
	e, _ := targetFixture(t, targetProject+"android:\n  formats: []\n", "", fakeBuilds(""))
	listen(e)
	openPage(t, e, "android")
	if button := lookup(t, e, "target:package"); !button.Disabled || !strings.Contains(button.Tooltip, "aab") {
		t.Fatalf("%+v", button)
	}
}

// What a page offers has to be what Wake reads, and it refuses a word it does not know.
func TestEveryPhoneSettingIsOneWakeTakes(t *testing.T) {
	_, config := targetFixture(t, phoneProject, "", fakeBuilds(""))
	for _, path := range []string{"app.mobileprovision", "entitlements.plist", "Info.plist", "upload.jks"} {
		if err := os.WriteFile(filepath.Join(filepath.Dir(config), path), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	values := map[string]string{
		"ios.provisioning_profile": "app.mobileprovision", "ios.entitlements": "entitlements.plist", "ios.info_plist": "Info.plist",
		"ios.background_modes": "audio, fetch", "ios.minimum_version": "16.0", "android.certificate": "upload.jks",
		"ios.bundle_id": "com.example.phone", "android.application_id": "com.example.droid",
	}
	for _, target := range deploytargets.Targets() {
		if !target.Mobile {
			continue
		}
		for _, section := range target.Sections {
			for _, field := range section.Fields {
				value := values[field.ID]
				if value == "" {
					value = "x"
					if field.Kind == deploytargets.Number {
						value = strconv.Itoa(max(field.Min, 7))
					}
				}
				if err := setTargetValue(config, field, value); err != nil {
					t.Fatalf("%s: %v", field.ID, err)
				}
			}
		}
	}
	loaded, err := manifest.Load(filepath.Dir(config), "")
	if err != nil {
		t.Fatalf("%v\n%s", err, manifestText(t, config))
	}
	if ios := loaded.Config.Targets.IOS; ios.Identifier != "com.example.phone" || ios.BuildNumber != 7 || ios.ProductName != "x" {
		t.Fatalf("iOS %+v", ios)
	}
	if android := loaded.Config.Targets.Android; android.Identifier != "com.example.droid" || android.VersionCode != 7 || android.TargetSDK != 7 {
		t.Fatalf("Android %+v", android)
	}
}

func TestWhatIsMadeForAPhoneIsNotOpened(t *testing.T) {
	folder := t.TempDir()
	touch := func(name string) {
		if err := os.WriteFile(filepath.Join(folder, name), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	touch("notes.ipa")
	touch("notes.aab")
	touch("notes.signed.aab")
	touch("notes")
	if err := os.Mkdir(filepath.Join(folder, "notes.app"), 0o755); err != nil {
		t.Fatal(err)
	}
	touch("notes.app/Info.plist")
	for _, name := range []string{"notes.ipa", "notes.aab", "notes.signed.aab", "notes.app"} {
		if note, phone := phoneResultNote(filepath.Join(folder, name)); !phone || note == "" {
			t.Fatalf("%s: %q %v", name, note, phone)
		}
	}
	// A Mac's application keeps everything under Contents, and is opened as ever.
	mac := filepath.Join(folder, "mac.app")
	if err := os.MkdirAll(filepath.Join(mac, "Contents"), 0o755); err != nil {
		t.Fatal(err)
	}
	touch("mac.app/Contents/Info.plist")
	if _, phone := phoneResultNote(mac); phone {
		t.Fatal("a Mac application is a phone's")
	}
	files := madeFiles(folder, []string{"notes.app", "notes.ipa"})
	if files[0].name != "notes.ipa" || files[0].runnable || files[1].runnable {
		t.Fatalf("%+v", files)
	}
	// Android's library goes by the program's name, and is not one to hand anybody.
	if files := madeFiles(folder, []string{"notes", "notes.aab"}); len(files) != 1 || files[0].name != "notes.aab" {
		t.Fatalf("%+v", files)
	}
}

func TestWakesOwnReceiptIsNotSomethingMade(t *testing.T) {
	e, _ := targetFixture(t, targetProject, "", fakeTools("go"))
	e.pipeline.steps = []pipelineStep{{id: "compile"}}
	e.pipeline.owners = map[string]string{"publish:aab": "compile", "collect:artifacts": "compile"}
	e.pipeline.followEvent(events.Event{Kind: events.StepFinished, Step: "publish:aab", Output: "bin/notes.aab"})
	e.pipeline.followEvent(events.Event{Kind: events.StepFinished, Step: "collect:artifacts", Output: ".wails/artifacts/receipt.json"})
	if got := e.pipeline.published; !reflect.DeepEqual(got, []string{"bin/notes.aab"}) {
		t.Fatalf("published %v", got)
	}
}

func TestThePipelineNamesWhatAPhoneMakes(t *testing.T) {
	steps, _ := wakeSteps([]PlannedStep{
		{Step: events.Step{ID: "package:ios/arm64:ipa", Kind: wakePackage, Format: "ipa"}},
		{Step: events.Step{ID: "package:android/arm64:aab", Kind: wakePackage, Format: "aab"}},
	})
	if steps[0].label != "Android bundle" || steps[1].label != "iOS package" {
		t.Fatalf("%+v", steps)
	}
}
