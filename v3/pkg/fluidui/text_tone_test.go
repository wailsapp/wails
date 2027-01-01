package fluidui

import (
	"image/color"
	"strings"
	"testing"
)

func paintedColors(t *testing.T, theme Theme, tree Element) map[string]color.Color {
	t.Helper()
	view := NewUI()
	view.MeasureWidget = func(*Widget) (float64, float64) { return 200, 20 }
	if err := view.AddTree(idFlexColumn("root", tree).Width(Px(400))); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(Rect{W: 400, H: 300}); err != nil {
		t.Fatal(err)
	}
	r, probe := themeProbeRenderer(t, theme)
	view.Draw(r)
	return probe.text
}

// Muted follows the theme: no colour is written into the widget.
func TestMutedTextFollowsTheTheme(t *testing.T) {
	for name, theme := range map[string]Theme{"light": NeutralLight(), "dark": NeutralDark()} {
		t.Run(name, func(t *testing.T) {
			painted := paintedColors(t, theme, idFlexColumn("column",
				idText("plain", "plain"),
				idText("quiet", "quiet").FontSize(12).Muted(),
				idNewTypography("prose", "prose", TypographyProps{}).Muted(),
			))
			if painted["plain"] != color.Color(theme.Foreground) {
				t.Fatalf("plain text painted %v", painted["plain"])
			}
			for _, text := range []string{"quiet", "prose"} {
				if painted[text] != color.Color(theme.MutedForeground) {
					t.Fatalf("%s painted %v, want %v", text, painted[text], theme.MutedForeground)
				}
			}
		})
	}
}

func TestAToneColoursText(t *testing.T) {
	theme := NeutralDark()
	painted := paintedColors(t, theme, idText("done", "done").Tone(ToneSuccess))
	if painted["done"] != color.Color(toneColors[ToneSuccess][1]) {
		t.Fatalf("painted %v", painted["done"])
	}
}

func TestTypographyBindsText(t *testing.T) {
	count := NewProperty("1 note")
	view := mountTree(t, idNewTypography("count", "", TypographyProps{Style: MutedText}).BindText(count))
	if got := widget(t, view, "count").Text; got != "1 note" {
		t.Fatalf("got %q", got)
	}
	count.Set("2 notes")
	view.Flush()
	if got := widget(t, view, "count").Text; got != "2 notes" {
		t.Fatalf("got %q", got)
	}
}

func TestABindingErrorNamesTheWidget(t *testing.T) {
	err := NewUI().AddTree(idNewTypography("count", "", TypographyProps{}).BindChecked(NewProperty(false)))
	if err == nil || !strings.Contains(err.Error(), "a typography cannot bind checked") {
		t.Fatalf("got %v", err)
	}
	custom := &Widget{ID: "drawn", Kind: CustomKind}
	if got := kindName(custom); got != "custom element" {
		t.Fatal(got)
	}
}
