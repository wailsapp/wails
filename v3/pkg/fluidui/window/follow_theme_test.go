package window

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// TestARetainedViewCanFollowTheDesktop: FollowSystemTheme gives a retained view what
// Content gives a window, so the desktop's light or dark chooses its theme, and a shot
// with --dark draws it dark.
func TestARetainedViewCanFollowTheDesktop(t *testing.T) {
	light, dark := fluidui.NeutralLight(), fluidui.NeutralDark()
	v := &View{UI: fluidui.NewUI()}
	v.FollowSystemTheme(light, dark)
	if v.Theme != light {
		t.Fatal("the view does not start light")
	}
	p := v.host.Preferences
	if p == nil || p.Fields&fluidui.PreferenceColorScheme == 0 || p.Light != light || p.Dark != dark {
		t.Fatalf("preferences: %+v", p)
	}
	if got := shotTheme(v, true); got != dark {
		t.Fatal("a dark shot of the view is not dark")
	}
}
