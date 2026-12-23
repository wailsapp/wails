package setupui

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// newTestApp is the wizard on a fixture backend, its tree added to a UI with no
// window.
func newTestApp(t *testing.T, scenario string) (*App, *Fixture, *fluidui.UI) {
	t.Helper()
	fixture := NewFixture(scenario)
	app, err := New(fixture, Platform{})
	if err != nil {
		t.Fatal(err)
	}
	u := fluidui.NewUI()
	if err := u.AddTree(app.Content()); err != nil {
		t.Fatal(err)
	}
	return app, fixture, u
}

func TestTheWizardBuilds(t *testing.T) {
	newTestApp(t, "")
}

func TestThemeParses(t *testing.T) {
	family, err := Theme()
	if err != nil {
		t.Fatal(err)
	}
	if family.Light.Dark || !family.Dark.Dark {
		t.Fatalf("light and dark are swapped: %v %v", family.Light.Dark, family.Dark.Dark)
	}
}
