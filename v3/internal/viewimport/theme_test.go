package viewimport

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

const stylesheet = `
@import "tailwindcss";
/* a comment with --primary: 1 2 3; inside */
:root {
  --radius: 0.625rem;
  --background: oklch(1 0 0);
  --foreground: oklch(0.145 0 0);
  --primary: oklch(0.205 0 0);
  --destructive: oklch(0.577 0.245 27.325);
  --border: oklch(0.922 0 0);
  --ring: var(--primary);
  --chart-1: oklch(0.646 0.222 41.116);
  --sidebar-primary-foreground: oklch(0.985 0 0);
  --font-sans: "Inter";
}
.dark {
  --background: oklch(0.145 0 0);
  --foreground: oklch(0.985 0 0);
  --primary: oklch(0.922 0 0);
  --border: oklch(1 0 0 / 10%);
  --ring: var(--primary);
}
@theme inline { --color-background: var(--background); }
`

func imported(t *testing.T, css string) (result struct {
	Extends             string
	Tokens, Light, Dark map[string]string
}) {
	t.Helper()
	theme, err := ImportTheme(css, "australis")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(theme.File, &result); err != nil {
		t.Fatalf("%s: %v", theme.File, err)
	}
	return result
}

func TestImportThemeConvertsShadcnVariables(t *testing.T) {
	theme := imported(t, stylesheet)
	for name, want := range map[string]string{"background": "#ffffff", "foreground": "#0a0a0a", "primary": "#171717", "border": "#e5e5e5"} {
		if got := theme.Light[name]; got != want {
			t.Errorf("light %s = %s, want %s", name, got, want)
		}
	}
	for name, want := range map[string]string{"background": "#0a0a0a", "primary": "#e5e5e5", "border": "#ffffff1a"} {
		if got := theme.Dark[name]; got != want {
			t.Errorf("dark %s = %s, want %s", name, got, want)
		}
	}
	for name, want := range map[string]string{"radius": "10px", "ring": "{primary}", "destructive": "#e7000b", "chart1": "#f54900", "sidebarPrimaryForeground": "#fafafa"} {
		if got := theme.Tokens[name]; got != want {
			t.Errorf("token %s = %s, want %s", name, got, want)
		}
	}
	if theme.Extends != "australis" {
		t.Fatalf("extends %q", theme.Extends)
	}
}

func TestImportThemeReportsWhatItSkipped(t *testing.T) {
	theme, err := ImportTheme(stylesheet, "australis")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(theme.Skipped, []string{"--font-sans"}) {
		t.Fatalf("skipped %v", theme.Skipped)
	}
}

func TestImportThemeReadsOlderForms(t *testing.T) {
	theme := imported(t, `:root { --primary: 222.2 47.4% 11.2%; --radius: 8px; --sidebar-background: #123456; --accent: hsl(210 40% 96%); --muted: rgb(10, 20, 30); }`)
	for name, want := range map[string]string{"primary": "#0f172a", "radius": "8px", "sidebar": "#123456", "accent": "#f1f5f9", "muted": "#0a141e"} {
		if got := theme.Tokens[name]; got != want {
			t.Errorf("%s = %s, want %s", name, got, want)
		}
	}
}

func TestImportThemeRejectsWhatItCannotRead(t *testing.T) {
	for name, test := range map[string]struct{ css, want string }{
		"no variables":  {`body { color: red; }`, ":root"},
		"bad colour":    {`:root { --primary: color-mix(in srgb, red, blue); }`, "--primary"},
		"bad reference": {`:root { --primary: var(--font-sans); }`, "--font-sans"},
		"bad radius":    {`:root { --radius: large; }`, "radius"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := ImportTheme(test.css, "australis")
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("err = %v, want %q", err, test.want)
			}
		})
	}
}
