package gallery

import (
	. "github.com/wailsapp/wails/v3/pkg/fluidui"
	"slices"
	"strconv"
)

func themeMode(t Theme) ThemeMode {
	if t.Dark {
		return DarkMode
	}
	return LightMode
}

func catalogThemePreset(theme Theme) ThemePreset {
	for _, preset := range ThemePresets() {
		candidate, _ := NewTheme(preset, themeMode(theme))
		candidate.Radius = theme.Radius
		if candidate == theme {
			return preset
		}
	}
	return "custom"
}

func (c *ComponentCatalog) themeControls() []Element {
	options := []SelectOption{{Value: "custom", Label: "Custom", Disabled: true}}
	for _, preset := range ThemePresets() {
		options = append(options, SelectOption{Value: string(preset), Label: preset.Label()})
	}
	palette := Select().ID("catalog-palette").Options(options).Value(string(catalogThemePreset(c.Theme))).OnChange(func(value string) {
		c.chooseTheme(ThemePreset(value), themeMode(c.Theme))
	}).Width(Px(208)).Height(Px(36)).NoShrink()
	radius := Select().ID("catalog-radius").Options(catalogRadiusOptions(c.Theme.Radius)).Value(strconv.FormatFloat(c.Theme.Radius, 'f', -1, 64)).OnChange(func(value string) {
		radius, err := strconv.ParseFloat(value, 64)
		if err != nil {
			c.themeError(err)
			return
		}
		next := c.Theme
		next.Radius = radius
		if err := c.SetTheme(next); err != nil {
			c.themeError(err)
		}
	}).Width(Px(142)).Height(Px(36)).NoShrink()
	mode := Button(themeModeLabel(c.Theme)).ID("catalog-theme").Variant(Outline).OnClick(func() {
		next := LightMode
		if !c.Theme.Dark {
			next = DarkMode
		}
		preset := catalogThemePreset(c.Theme)
		if preset == "custom" {
			preset = ThemeNeutral
		}
		c.chooseTheme(preset, next)
	})
	return []Element{palette, radius, mode}
}

func themeModeLabel(theme Theme) string {
	if theme.Dark {
		return "Light mode"
	}
	return "Dark mode"
}

func (c *ComponentCatalog) chooseTheme(preset ThemePreset, mode ThemeMode) {
	next, err := NewTheme(preset, mode)
	if err == nil {
		// Keep a radius adjustment on mode changes; a new preset supplies its own.
		if preset == catalogThemePreset(c.Theme) {
			next.Radius = c.Theme.Radius
		}
		err = c.SetTheme(next)
	}
	if err != nil {
		c.themeError(err)
	}
}

// SetTheme updates the catalogue without remounting its selected example. The
// mode button uses the selected built-in palette (Neutral for a custom value).
// Set OnThemeChange to game.SetTheme in an on-demand native host.
func (c *ComponentCatalog) SetTheme(theme Theme) error {
	if err := theme.Validate(); err != nil {
		return err
	}
	if c.OnThemeChange != nil {
		if err := c.OnThemeChange(theme); err != nil {
			return err
		}
	}
	return c.SetThemeState(theme)
}

// SetThemeState reflects a host preference change without invoking the user
// theme callback or marking an OS preference as overridden.
func (c *ComponentCatalog) SetThemeState(theme Theme) error {
	if err := theme.Validate(); err != nil {
		return err
	}
	c.Theme = theme
	c.syncThemeControls()
	return nil
}

func (c *ComponentCatalog) themeError(err error) {
	c.syncThemeControls()
	c.status(err.Error())
}

func (c *ComponentCatalog) syncThemeControls() {
	theme := c.Theme
	if w := byID(c.UI, "catalog-theme"); w != nil {
		w.Text = themeModeLabel(theme)
	}
	if w := byID(c.UI, "catalog-palette"); w != nil {
		w.Choice = string(catalogThemePreset(theme))
	}
	if w := byID(c.UI, "catalog-radius"); w != nil {
		w.Options = catalogRadiusOptions(theme.Radius)
		w.Choice = strconv.FormatFloat(theme.Radius, 'f', -1, 64)
	}
}

func catalogRadiusOptions(radius float64) []SelectOption {
	options := []SelectOption{
		{Value: "0", Label: "Square · 0"}, {Value: "4", Label: "Radius · 4"}, {Value: "8", Label: "Radius · 8"},
		{Value: "10", Label: "Radius · 10"}, {Value: "16", Label: "Radius · 16"},
	}
	value := strconv.FormatFloat(radius, 'f', -1, 64)
	if !slices.ContainsFunc(options, func(option SelectOption) bool { return option.Value == value }) {
		options = append(options, SelectOption{Value: value, Label: "Radius · " + value})
	}
	return options
}
