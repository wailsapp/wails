package wailsui

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// The mobile hosts read each node's role by name: FluidUIView tells TalkBack
// which Android widget it is, and surface_ios.m gives VoiceOver its traits.
// Neither compiles on this host, so these read their sources.

const androidView = "../../commands/_build_assets_fluidui/android/app/src/main/java/com/wails/app/FluidUIView.java"

func readSource(t *testing.T, path string) string {
	t.Helper()
	source, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(source)
}

// androidClasses is FluidUIView.className's switch: role to widget class.
func androidClasses(t *testing.T) map[string]string {
	t.Helper()
	source := readSource(t, androidView)
	start := strings.Index(source, "private String className(")
	end := strings.Index(source[start:], "return scrollable")
	if start < 0 || end < 0 {
		t.Fatal("FluidUIView has no className switch")
	}
	classes := map[string]string{}
	var cases []string
	for _, line := range strings.Split(source[start:start+end], "\n") {
		line = strings.TrimSpace(line)
		if role, ok := strings.CutPrefix(line, "case \""); ok {
			cases = append(cases, strings.TrimSuffix(role, "\":"))
		}
		if class, ok := strings.CutPrefix(line, "return \""); ok && len(cases) > 0 {
			for _, role := range cases {
				classes[role] = strings.TrimSuffix(class, "\";")
			}
			cases = nil
		}
	}
	return classes
}

// TalkBack hears a heading and a status as text, a heading as a heading, and
// a menu bar title and a list box option as buttons, as it does a menu item.
func TestAndroidPresentsTheNewRoles(t *testing.T) {
	classes := androidClasses(t)
	for role, want := range map[fluidui.AccessibilityRole]string{
		fluidui.AccessibilityHeading:     "android.widget.TextView",
		fluidui.AccessibilityStatus:      "android.widget.TextView",
		fluidui.AccessibilityText:        "android.widget.TextView",
		fluidui.AccessibilityMenuBarItem: "android.widget.Button",
		fluidui.AccessibilityOption:      "android.widget.Button",
		fluidui.AccessibilityMenuItem:    "android.widget.Button",
	} {
		if got := classes[string(role)]; got != want {
			t.Errorf("%s is %q, want %q", role, got, want)
		}
	}
	for role := range classes {
		if !knownRole(fluidui.AccessibilityRole(role)) {
			t.Errorf("className names %q, which is not a role", role)
		}
	}
	source := readSource(t, androidView)
	for _, want := range []string{
		`info.setHeading("heading".equals(role));`,
		`} else if ("text".equals(role) || "heading".equals(role) || "status".equals(role)) {`,
	} {
		if !strings.Contains(source, want) {
			t.Errorf("FluidUIView does not have %s", want)
		}
	}
}

// VoiceOver hears a heading as a header, so its rotor finds it, a status as
// static text, and a menu bar title and a list box option as buttons.
func TestIOSPresentsTheNewRoles(t *testing.T) {
	source := readSource(t, "surface_ios.m")
	buttons := regexp.MustCompile(`if \(\[@\[([^\]]*)\] containsObject:role\] \|\| \[node\[@"clickable"\]`).FindStringSubmatch(source)
	if buttons == nil {
		t.Fatal("surface_ios.m has no list of button roles")
	}
	for _, role := range []fluidui.AccessibilityRole{fluidui.AccessibilityButton, fluidui.AccessibilityMenuItem, fluidui.AccessibilityMenuBarItem, fluidui.AccessibilityOption, fluidui.AccessibilityComboBox} {
		if !strings.Contains(buttons[1], `@"`+string(role)+`"`) {
			t.Errorf("%s is not a button to VoiceOver", role)
		}
	}
	for _, pattern := range []string{
		`\[role isEqualToString:@"heading"\]\) \{[^}]*traits \|= UIAccessibilityTraitHeader`,
		`\[@\[@"text", @"status"\] containsObject:role\]\) \{\s*traits \|= UIAccessibilityTraitStaticText;`,
	} {
		if !regexp.MustCompile(pattern).MatchString(source) {
			t.Errorf("surface_ios.m does not match %s", pattern)
		}
	}
	for _, role := range regexp.MustCompile(`@"([a-z-]+)"`).FindAllStringSubmatch(buttons[1], -1) {
		if !knownRole(fluidui.AccessibilityRole(role[1])) {
			t.Errorf("the button roles name %q, which is not a role", role[1])
		}
	}
}

func knownRole(role fluidui.AccessibilityRole) bool {
	for _, known := range fluidui.AccessibilityRoles() {
		if known == role {
			return true
		}
	}
	return false
}
