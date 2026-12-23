package viewdoc

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestPrimaryCarriesItsTextAndFocusRing(t *testing.T) {
	theme, err := ThemeSettings{Primary: "#ffee00"}.Apply(fluidui.NeutralDark())
	if err != nil {
		t.Fatal(err)
	}
	if theme.PrimaryForeground != fluidui.RGB(0) || theme.Ring != theme.Primary || theme.SidebarPrimary != theme.Primary {
		t.Fatalf("theme = %+v", theme)
	}
}

func pointer(value float64) *float64 { return &value }

func TestAccentIsReadAsPrimaryAndNotWrittenBack(t *testing.T) {
	var theme ThemeSettings
	if err := json.Unmarshal([]byte(`{"family":"australis","mode":"dark","accent":"#112233","custom":1}`), &theme); err != nil {
		t.Fatal(err)
	}
	if theme.Primary != "#112233" || theme.Family != "australis" || theme.Mode != "dark" {
		t.Fatalf("theme = %+v", theme)
	}
	data, err := json.Marshal(theme)
	if err != nil {
		t.Fatal(err)
	}
	if !jsonEqual(t, data, `{"family":"australis","mode":"dark","primary":"#112233","custom":1}`) {
		t.Fatalf("saved as %s", data)
	}
}

func TestProjectSettingsDiagnostics(t *testing.T) {
	valid := ProjectSettings{
		Identity: AppIdentity{ProductName: "Notes", CompanyName: "Example", ProductIdentifier: "com.example.notes", Description: "Notes app", Version: "1.2.3"},
		Theme:    ThemeSettings{Primary: "#3b82f6", Radius: pointer(10)},
	}
	if issues := valid.Diagnostics(); len(issues) != 0 {
		t.Fatalf("valid settings reported issues: %v", issues)
	}
	invalid := ProjectSettings{
		Identity: AppIdentity{ProductName: "Two\nLines", ProductIdentifier: "not a reverse dns", Version: "next"},
		Theme:    ThemeSettings{Primary: "not-a-color", Radius: pointer(-1)},
	}
	issues := strings.Join(invalid.Diagnostics(), "\n")
	for _, want := range []string{"productName", "productIdentifier", "version", "primary", "radius"} {
		if !strings.Contains(issues, want) {
			t.Fatalf("diagnostics %q missing %q", issues, want)
		}
	}
}

func jsonEqual(t *testing.T, value json.RawMessage, want string) bool {
	t.Helper()
	var a, b any
	if err := json.Unmarshal(value, &a); err != nil {
		t.Fatalf("decode %s: %v", value, err)
	}
	if err := json.Unmarshal([]byte(want), &b); err != nil {
		t.Fatal(err)
	}
	return reflect.DeepEqual(a, b)
}
