package setupui

import (
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/setupwizard"
)

func TestStartShowsReadyOrMissingAndBackSkipsTheCheck(t *testing.T) {
	for scenario, want := range map[string]string{"": stepDepsReady, "missing": stepDepsMissing} {
		app, _, _ := newTestApp(t, scenario)
		if app.canGoBack() {
			t.Fatal("Back shows on the splash")
		}
		app.start()
		if app.Step() != want {
			t.Fatalf("%q: after Let's Start the step is %s, want %s", scenario, app.Step(), want)
		}
		app.navigate(stepCrossPlatform)
		app.back()
		app.back()
		if app.Step() != stepSplash {
			t.Fatalf("%q: Back went to %s, want the splash, passing over the check", scenario, app.Step())
		}
	}
}

func TestLeavingThePlatformStepLoadsTheDefaults(t *testing.T) {
	app, fixture, _ := newTestApp(t, "")
	app.Open(stepCrossPlatform)
	app.toMobile()
	if app.Step() != stepMobileOptions {
		t.Fatalf("step %s, want %s", app.Step(), stepMobileOptions)
	}
	if !slices.Contains(fixture.Called(), "Defaults") || app.defaults.Get().Author.Name != "Ada Lovelace" {
		t.Fatalf("the defaults were not loaded: %v, %+v", fixture.Called(), app.defaults.Get().Author)
	}
}

func TestTheTemplateStepSavesAsTheWebDoes(t *testing.T) {
	cases := []struct {
		name          string
		ts, chosen    bool
		interfaces    bool
		wantTemplate  string
		wantInterface bool
	}{
		{"TypeScript classes", true, true, false, "react", false},
		{"JavaScript always uses interfaces", false, true, false, "react-js", true},
		{"Skip keeps the template", true, false, true, "vanilla", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			app, fixture, _ := newTestApp(t, "")
			app.Open(stepTemplateSelect)
			app.loadDefaults()
			app.preferTS.Set(c.ts)
			app.useInterfaces.Set(c.interfaces)
			app.framework.Set("react")
			app.saveTemplate(c.chosen)
			saved := fixture.SavedDefaults()
			if saved.Project.DefaultTemplate != c.wantTemplate || saved.Project.UseInterfaces != c.wantInterface {
				t.Fatalf("saved %q, interfaces %v; want %q, %v", saved.Project.DefaultTemplate, saved.Project.UseInterfaces, c.wantTemplate, c.wantInterface)
			}
			if app.Step() != stepComplete {
				t.Fatalf("step %s, want %s", app.Step(), stepComplete)
			}
		})
	}
}

func TestFinishCompletesOnce(t *testing.T) {
	app, fixture, _ := newTestApp(t, "")
	app.Open(stepComplete)
	app.finish()
	app.finish()
	if n := countOf(fixture.Called(), "Complete"); n != 1 || !app.Finished() {
		t.Fatalf("Complete called %d times, finished %v", n, app.Finished())
	}
}

func TestSigningSavesTheFormAndTakesTheTeamIDFromTheIdentity(t *testing.T) {
	app, fixture, _ := newTestApp(t, "")
	s := app.signing
	s.load()
	s.selectIdentity("Developer ID Application: Ada Lovelace (ABCD1234EF)")
	if s.teamID.Get() != "ABCD1234EF" {
		t.Fatalf("team ID %q", s.teamID.Get())
	}
	s.teamID.Set("MANUAL1234")
	s.selectIdentity("0123456789ABCDEF0123456789ABCDEF01234567")
	if s.teamID.Get() != "MANUAL1234" {
		t.Fatalf("a Team ID typed by hand was lost: %q", s.teamID.Get())
	}
	s.certPath.Set("/keys/app.pfx")
	s.gpgKeyID.Set("4AEE18F83AFDEB23")
	if !s.save() {
		t.Fatal(s.saveError.Get())
	}
	saved, _ := fixture.Signing()
	if saved.Windows.CertificatePath != "/keys/app.pfx" || saved.Linux.GPGKeyID != "4AEE18F83AFDEB23" || saved.Darwin.TeamID != "MANUAL1234" {
		t.Fatalf("saved %+v", saved)
	}
}

func TestCombinedInstallCommand(t *testing.T) {
	missing := []setupwizard.DependencyStatus{
		{InstallCommand: "sudo dnf install gtk4-devel"},
		{InstallCommand: "sudo dnf install webkitgtk6.0-devel"},
		{InstallCommand: "brew install node"},
	}
	if got := combinedInstallCommand(missing); got != "sudo dnf install gtk4-devel webkitgtk6.0-devel" {
		t.Fatalf("got %q", got)
	}
	if got := combinedInstallCommand(nil); got != "" {
		t.Fatalf("got %q for nothing missing", got)
	}
}

func TestSystemRowsLeaveOutEmptyValuesAndSortExtras(t *testing.T) {
	app, _, _ := newTestApp(t, "")
	rows := systemRows(app.system.Get())
	var labels []string
	for _, row := range rows {
		labels = append(labels, row[0])
	}
	want := []string{"OS", "Architecture", "CPU", "GPU", "Memory", "Go", "Wails", "Desktop Environment", "XDG_SESSION_TYPE"}
	if !slices.Equal(labels, want) {
		t.Fatalf("rows %v, want %v", labels, want)
	}
}

func countOf(list []string, s string) int {
	n := 0
	for _, v := range list {
		if v == s {
			n++
		}
	}
	return n
}

func TestLeavingTheLastPageFinishesSetup(t *testing.T) {
	app, fixture, _ := newTestApp(t, "")
	app.Open(stepTemplateSelect)
	if app.Leave() {
		t.Fatal("leaving before the last page finished setup")
	}
	app.Open(stepComplete)
	if !app.Leave() || countOf(fixture.Called(), "Complete") != 1 {
		t.Fatalf("leaving the last page did not finish setup: %v", fixture.Called())
	}
}

func TestChoosingAKeyWithNoFileExportsIt(t *testing.T) {
	app, fixture, _ := newTestApp(t, "keys")
	s := app.signing
	s.load()
	s.platform.Set("linux")
	s.view.Set("identity")
	s.gpgKeyID.Set("4AEE18F83AFDEB23")
	s.autoExport()
	// The export may be running from the view's watcher instead: wait for it.
	for deadline := time.Now().Add(5 * time.Second); s.gpgKeyPath.Get() == "" && time.Now().Before(deadline); {
		time.Sleep(10 * time.Millisecond)
	}
	if countOf(fixture.Called(), "ExportGPGKey") != 1 || s.gpgKeyPath.Get() == "" {
		t.Fatalf("the key was not exported: %v, path %q", fixture.Called(), s.gpgKeyPath.Get())
	}
}

// The web wizard exports a key configured by ID only when the Linux form shows
// its notice: opening the signing status, or another platform's form, does not.
func TestOpeningSigningExportsNothing(t *testing.T) {
	app, fixture, _ := newTestApp(t, "keys")
	s := app.signing
	s.gpgKeyID.Set("4AEE18F83AFDEB23")
	for _, platform := range []string{"darwin", "windows", "linux"} {
		s.platform.Set(platform)
		s.view.Set("status")
		s.load()
		s.autoExport()
	}
	s.platform.Set("darwin")
	s.view.Set("identity")
	s.autoExport()
	if n := countOf(fixture.Called(), "ExportGPGKey"); n != 0 {
		t.Fatalf("exported %d times without the Linux form showing: %v", n, fixture.Called())
	}
}

// An export for a key the user has since moved away from changes nothing.
func TestAnExportForAnEarlierKeyIsIgnored(t *testing.T) {
	app, fixture, _ := newTestApp(t, "keys")
	s := app.signing
	s.platform.Set("linux")
	s.view.Set("identity")
	s.gpgKeyID.Set("BBBBBBBBBBBBBBBB")
	s.export("4AEE18F83AFDEB23", "")
	if n := countOf(fixture.Called(), "ExportGPGKey"); n != 0 || s.gpgKeyPath.Get() != "" {
		t.Fatalf("an export for a key no longer chosen ran (%d) or applied its path %q", n, s.gpgKeyPath.Get())
	}
}

// A failed save keeps the choices on the page, with the reason, instead of
// finishing with defaults new projects will not get.
func TestAFailedSaveStaysOnTheTemplatePage(t *testing.T) {
	app, fixture, _ := newTestApp(t, "savefail")
	app.Open(stepTemplateSelect)
	app.saveTemplate(true)
	if app.step.Get() != stepTemplateSelect || app.defaultsError.Get() == "" {
		t.Fatalf("after a failed save: step %q, error %q", app.step.Get(), app.defaultsError.Get())
	}
	if countOf(fixture.Called(), "Complete") != 0 {
		t.Fatal("setup finished although the defaults were not saved")
	}
}

// Back pressed twice at once (the button and Escape) goes back one step at a
// time and never past the start.
func TestBackPressedTwiceAtOnce(t *testing.T) {
	for range 10 {
		app, _, _ := newTestApp(t, "")
		app.Open(stepCrossPlatform)
		var wg sync.WaitGroup
		for range 2 {
			wg.Add(1)
			go func() { defer wg.Done(); app.back() }()
		}
		wg.Wait()
		if step := app.step.Get(); step == stepCrossPlatform {
			t.Fatalf("Back did not move from %q", step)
		}
	}
}
