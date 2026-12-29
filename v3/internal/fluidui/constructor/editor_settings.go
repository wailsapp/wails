package constructor

import (
	"encoding/json"
	"errors"
	"image/color"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Settings are how a person likes Constructor, whatever project is open: its look, its
// sizes, and what the editor and the debugger show. They are kept beside the recent
// projects, in Constructor's state folder.
type Settings struct {
	// Look is "digital-wales", the colours of v3's branding, or "classic".
	Look string `json:"look"`
	// Appearance is "system", "light" or "dark".
	Appearance string `json:"appearance"`
	// TextScale sizes all of Constructor's text, 1 being its own.
	TextScale float64 `json:"textScale"`
	// EditorFontSize is the code editor's, in points; 0 is the default.
	EditorFontSize float64 `json:"editorFontSize"`
	// InterfaceFont and CodeFont are the faces Constructor draws in: "inter" and
	// "ioskeley" for its own, "manrope" for the bundled Manrope, or a font file. They
	// apply when it opens.
	InterfaceFont string `json:"interfaceFont,omitempty"`
	CodeFont      string `json:"codeFont,omitempty"`
	// Gradients colours the chrome's highlights with the brand's gradient.
	Gradients bool `json:"gradients"`
	// Lights are the chrome's lights, up to fluidui.MaxLights, as a view file's
	// theme writes them. None is the flat look.
	Lights []viewdoc.LightSettings `json:"chromeLights"`
	// InlineValues and HoverValues show a paused app's values beside the code and
	// under the pointer.
	InlineValues bool `json:"inlineValues"`
	HoverValues  bool `json:"hoverValues"`
	// PauseOnPanics and RuntimeGoroutines are how a debug run starts.
	PauseOnPanics     bool `json:"pauseOnPanics"`
	RuntimeGoroutines bool `json:"runtimeGoroutines"`
	// ReduceMotion stills the animation of panels, the stage pill and progress.
	ReduceMotion bool `json:"reduceMotion"`
	// HideTutorials leaves the tutorials off the Start screen. They are still in the
	// menu, and choosing them there shows them again.
	HideTutorials bool `json:"hideTutorials,omitempty"`
}

const (
	lookDigitalWales = "digital-wales"
	lookClassic      = "classic"
)

// DefaultSettings are Constructor as it comes.
func DefaultSettings() Settings {
	return Settings{Look: lookDigitalWales, Appearance: "system", TextScale: 1, Gradients: true, Lights: defaultLights(), InlineValues: true, HoverValues: true, InterfaceFont: fontInter, CodeFont: fontIoskeley}
}

// LoadSettings reads settings from path, with the defaults for anything it does not say.
// A missing file is the defaults.
func LoadSettings(path string) (Settings, error) {
	settings := DefaultSettings()
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return settings, nil
	}
	if err != nil {
		return settings, err
	}
	if err := json.Unmarshal(data, &settings); err != nil {
		return DefaultSettings(), err
	}
	return settings.valid(), nil
}

// valid is the settings with anything out of range put back to its default.
func (s Settings) valid() Settings {
	defaults := DefaultSettings()
	if s.Look != lookDigitalWales && s.Look != lookClassic {
		s.Look = defaults.Look
	}
	if s.Appearance != "system" && s.Appearance != "light" && s.Appearance != "dark" {
		s.Appearance = defaults.Appearance
	}
	if s.TextScale < .8 || s.TextScale > 1.5 {
		s.TextScale = defaults.TextScale
	}
	if s.InterfaceFont == "" {
		s.InterfaceFont = defaults.InterfaceFont
	}
	if s.CodeFont == "" {
		s.CodeFont = defaults.CodeFont
	}
	s.Lights = validLights(s.Lights)
	if s.EditorFontSize != 0 && (s.EditorFontSize < 9 || s.EditorFontSize > 28) {
		s.EditorFontSize = 0
	}
	return s
}

// SetSettingsFile says where settings are kept, and takes them from there.
func (e *Editor) SetSettingsFile(path string) error {
	e.settingsFile = path
	settings, err := LoadSettings(path)
	e.ApplySettings(settings)
	return err
}

// ApplySettings makes Constructor as the settings say, and keeps them.
func (e *Editor) ApplySettings(s Settings) {
	s = s.valid()
	lookChanged := s.Look != e.settings.Look || s.lights() != e.own.Dark.Lights
	e.settings = s
	if lookChanged || e.own.Skin == nil {
		e.own = chromeStyle(s.Look)
		e.own.Light.Lights, e.own.Dark.Lights = s.lights(), s.lights()
		dark := e.themeTarget.Dark
		if dark {
			e.setTheme(e.own.Dark)
		} else {
			e.setTheme(e.own.Light)
		}
	}
	switch s.Appearance {
	case "light", "dark":
		e.ChooseAppearance(s.Appearance == "dark")
	default:
		e.FollowSystemAppearance()
	}
	e.reportBuild(e.UI.SetTextScale(s.TextScale))
	e.UI.ReducedMotion = s.ReduceMotion
	d := e.debug.ready()
	if d.session == nil {
		d.panics, d.showRuntime = s.PauseOnPanics, s.RuntimeGoroutines
	}
	if source := e.widgets[codeSource]; source != nil {
		source.Size = e.editorFontSize()
	}
	if !s.InlineValues {
		if source := e.widgets[codeSource]; source != nil {
			source.LineNotes = nil
		}
	}
	e.toolbarDirty, e.geometryDirty, e.inspectorDirty, e.libraryDirty, e.sceneDirty = true, true, true, true, true
	d.dirty = true
}

// saveSettings keeps the settings in their file.
func (e *Editor) saveSettings() {
	if e.settingsFile == "" {
		return
	}
	data, err := json.MarshalIndent(e.settings, "", "  ")
	if err == nil {
		if err = os.MkdirAll(filepath.Dir(e.settingsFile), 0o755); err == nil {
			err = writeFileAtomic(e.settingsFile, append(data, '\n'), 0o644)
		}
	}
	if err != nil {
		e.Status = "Settings not saved: " + err.Error()
	}
}

// changeSettings applies one change and keeps it.
func (e *Editor) changeSettings(change func(*Settings)) {
	next := e.settings
	change(&next)
	e.ApplySettings(next)
	e.saveSettings()
}

func (e *Editor) editorFontSize() float64 {
	if e.settings.EditorFontSize > 0 {
		return e.settings.EditorFontSize
	}
	return 0 // the field's own
}

// chromeStyle is Constructor's own look, by name.
func chromeStyle(look string) Style {
	style := constructorStyle()
	if look != lookDigitalWales {
		return style
	}
	style.Dark, style.Light = digitalWalesDark(style.Dark), digitalWalesLight(style.Light)
	return style
}

// faint is a colour at a fraction of its opacity.
func faint(c color.NRGBA, amount float64) color.NRGBA {
	c.A = uint8(float64(c.A) * amount)
	return c
}

// paintBrandWash is the page's background in the Digital Wales look: the theme's own,
// with the faintest glow of the mountain's colours across it. Nothing on it is a
// gradient a control could be mistaken for.
func (e *Editor) paintBrandWash(r *fluidui.Renderer) {
	if !e.branded() {
		return
	}
	// On charcoal a glow needs a little more to be seen at all. The picture is the same in
	// both themes, and only how much of it shows differs, so a change of theme makes no
	// new one: at the window's size that would cost several frames.
	strength := 1.
	if !e.Theme.Dark {
		strength = .375
	}
	r.WithOpacity(strength, func() {
		_ = r.FillGradient(e.bounds, 0, fluidui.Gradient{Kind: fluidui.AngledGradient, X0: 135, Stops: []fluidui.ColorStop{
			{Offset: 0, Color: faint(walesViolet, .08)}, {Offset: .5, Color: faint(walesViolet, 0)}, {Offset: 1, Color: faint(walesRed, .08)},
		}})
	})
}

// sheen is a fill lit from above: its top a shade lighter than its foot, as a
// surface under a soft light is. Unbranded, it is the plain fill.
//
// The light is white laid over the fill, fading from amount to nothing, which is the
// same as mixing the fill towards white by amount. Its colours do not depend on the
// theme, so its picture is made once for a size, not again for every frame of a change
// of theme, which at full-window sizes costs far more than a frame has.
func (e *Editor) sheen(r *fluidui.Renderer, b fluidui.Rect, radius float64, fill color.NRGBA, amount float64) {
	r.Fill(b, radius, fill)
	if !e.branded() {
		return
	}
	_ = r.FillGradient(b, radius, fluidui.Gradient{Kind: fluidui.AngledGradient, X0: 180, Stops: []fluidui.ColorStop{{Offset: 0, Color: faint(rgb(0xffffff), amount)}, {Offset: 1, Color: faint(rgb(0xffffff), 0)}}})
}

// panelSheen is light falling on a panel from above: the top of its card a shade
// brighter, fading out before its middle. It is laid over the card, under the content.
func (e *Editor) panelSheen(r *fluidui.Renderer, b fluidui.Rect) {
	if !e.branded() || !r.Theme.Dark || b.H < 24 { // (light panels are white already)
		return
	}
	amount := .045
	_ = r.FillGradient(b.Inset(1), 7, fluidui.Gradient{Kind: fluidui.AngledGradient, X0: 180, Stops: []fluidui.ColorStop{
		{Offset: 0, Color: faint(rgb(0xffffff), amount)}, {Offset: .45, Color: faint(rgb(0xffffff), 0)}, {Offset: 1, Color: faint(rgb(0xffffff), 0)},
	}})
}

// paintBrandLine is the navbar's foot in the brand's colours, barely there.
func (e *Editor) paintBrandLine(r *fluidui.Renderer, line fluidui.Rect) bool {
	if !e.branded() {
		return false
	}
	g := brandGradient()
	for i := range g.Stops {
		g.Stops[i].Color = faint(g.Stops[i].Color, .45)
	}
	return r.FillGradient(line, 0, g) == nil
}

func rgb(hex uint32) color.NRGBA {
	return color.NRGBA{R: uint8(hex >> 16), G: uint8(hex >> 8), B: uint8(hex), A: 255}
}

// The Digital Wales palette, from the v3 site's neon mountain: a night of indigo and
// violet, the ridges' red, the network's electric blue, and the sunset's amber.
var (
	walesRed     = rgb(0xe8364f) // the ridges, a little less neon than the picture
	walesMagenta = rgb(0xc03cff)
	walesViolet  = rgb(0x7b5cff)
	walesBlue    = rgb(0x3d7bff)
	walesCyan    = rgb(0x2ee6ff)
	walesAmber   = rgb(0xffa634)
	wailsRed     = rgb(0xdf1d1d) // hsl(0, 90%, 45%), the site's accent
)

// digitalWalesDark is the dark chrome: charcoal, softened so nothing glares in a long
// session, with the brand in its red and violet, and in gradients barely there.
func digitalWalesDark(base fluidui.Theme) fluidui.Theme {
	text, quiet := rgb(0xdcdee4), rgb(0x9ea4b0)
	red := rgb(0xc93a50) // the ridges' red, dimmed for the dark
	t := base
	t.Background, t.Foreground = rgb(0x212329), text
	t.Card, t.CardForeground = rgb(0x292c33), text
	t.Popover, t.PopoverForeground = rgb(0x31353d), text
	t.Primary, t.PrimaryForeground = red, rgb(0xf4f4f6)
	t.Secondary, t.SecondaryForeground = rgb(0x32363e), text
	t.Muted, t.MutedForeground = rgb(0x2d3037), quiet
	t.Accent, t.AccentForeground = rgb(0x37334b), rgb(0xe2dafa)
	t.Border, t.Input, t.Ring = rgb(0x3b3f48), rgb(0x474c57), rgb(0x9486f0)
	t.Chart = [5]color.NRGBA{rgb(0x5b83e0), rgb(0xa45fd6), red, rgb(0xd99a4a), rgb(0x45b9cc)}
	t.Sidebar, t.SidebarForeground = rgb(0x25272d), text
	t.SidebarPrimary, t.SidebarPrimaryForeground = red, rgb(0xf4f4f6)
	t.SidebarAccent, t.SidebarAccentForeground = rgb(0x32363e), rgb(0xe2dafa)
	t.SidebarBorder, t.SidebarRing = rgb(0x3b3f48), rgb(0x9486f0)
	t.Dark = true
	return t
}

// digitalWalesLight is the same colours by day: lavender whites, Wails red.
func digitalWalesLight(base fluidui.Theme) fluidui.Theme {
	t := base
	t.Background, t.Foreground = rgb(0xf7f7fc), rgb(0x17181c)
	t.Card, t.CardForeground = rgb(0xffffff), rgb(0x17181c)
	t.Popover, t.PopoverForeground = rgb(0xffffff), rgb(0x17181c)
	t.Primary, t.PrimaryForeground = wailsRed, rgb(0xffffff)
	t.Secondary, t.SecondaryForeground = rgb(0xeeeef8), rgb(0x17181c)
	t.Muted, t.MutedForeground = rgb(0xefeff7), rgb(0x585c72)
	t.Accent, t.AccentForeground = rgb(0xebe8fb), rgb(0x17181c)
	t.Border, t.Input, t.Ring = rgb(0xe2e2ef), rgb(0xd9d9ea), walesViolet
	t.Chart = [5]color.NRGBA{walesBlue, walesMagenta, wailsRed, walesAmber, rgb(0x0ea5c6)}
	t.Sidebar, t.SidebarForeground = rgb(0xf2f2fa), rgb(0x17181c)
	t.SidebarPrimary, t.SidebarPrimaryForeground = wailsRed, rgb(0xffffff)
	t.SidebarAccent, t.SidebarAccentForeground = rgb(0xebe8fb), rgb(0x17181c)
	t.SidebarBorder, t.SidebarRing = rgb(0xe2e2ef), walesViolet
	t.Dark = false
	return t
}

// brandGradient is the ridgeline's glow, red through magenta to the network's blue,
// left to right. It is kept to the background and hairlines, faintly: controls stay solid,
// so the look reads as the brand's and not as a gradient on everything.
func brandGradient() fluidui.Gradient {
	return fluidui.Gradient{Kind: fluidui.AngledGradient, X0: 90, Stops: []fluidui.ColorStop{
		{Offset: 0, Color: walesRed}, {Offset: .55, Color: walesMagenta}, {Offset: 1, Color: walesBlue},
	}}
}

// branded is whether the brand's subtle touches are drawn: the page's wash and the
// navbar's line.
func (e *Editor) branded() bool {
	return e.settings.Look == lookDigitalWales && e.settings.Gradients
}

// defaultLights are Constructor's as it comes: one normal white light from above.
func defaultLights() []viewdoc.LightSettings { return []viewdoc.LightSettings{{Intensity: 1}} }

// validLights are the lights with any that are off or wrong left out, at most
// fluidui.MaxLights of them. The settings file is Constructor's own, so a light it
// cannot draw is dropped rather than reported.
func validLights(lights []viewdoc.LightSettings) []viewdoc.LightSettings {
	valid := make([]viewdoc.LightSettings, 0, len(lights))
	for _, l := range lights {
		if l.Intensity > 0 && len(l.Issues()) == 0 && len(valid) < fluidui.MaxLights {
			valid = append(valid, l)
		}
	}
	return valid
}

// lights are the lights the chrome is lit by.
func (s Settings) lights() [fluidui.MaxLights]fluidui.Light {
	lights, _ := viewdoc.ToolkitLights(validLights(s.Lights), fluidui.Theme{})
	return lights
}
