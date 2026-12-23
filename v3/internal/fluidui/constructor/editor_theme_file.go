package constructor

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/skins"
)

// themeFilePath is the project's own theme a family names, or "" for a built-in look.
func (e *Editor) themeFilePath(family string) string {
	if family == "" || !viewdoc.IsViewFile(e.Path) {
		return ""
	}
	path := filepath.Join(filepath.Dir(e.Path), skins.ThemesDir, family+skins.ThemeExtension)
	if _, err := os.Stat(path); err != nil {
		return ""
	}
	return path
}

// themeSection is where an edit goes: tokens apply to both appearances, and the
// file's dark section is what the canvas shows while Constructor is in dark.
func (e *Editor) themeSection() string {
	if e.themeTarget.Dark {
		return "dark"
	}
	return "tokens"
}

// readThemeToken finds a token's text in a theme file, as the section would apply it.
func readThemeToken(path, section, token string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	var file map[string]map[string]any
	// A section that is not an object is the parser's to complain about.
	_ = json.Unmarshal(data, &file)
	if value, ok := file[section][token].(string); ok {
		return value
	}
	if value, ok := file["tokens"][token].(string); ok {
		return value
	}
	return ""
}

// writeThemeToken sets one token and leaves everything else in the file as data.
// JSON objects have no order, so keys come back sorted.
func writeThemeToken(path, section, token, value string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var file map[string]json.RawMessage
	if err := json.Unmarshal(data, &file); err != nil {
		return fmt.Errorf("%s: %w", filepath.Base(path), err)
	}
	tokens := map[string]json.RawMessage{}
	if raw, ok := file[section]; ok {
		if err := json.Unmarshal(raw, &tokens); err != nil {
			return fmt.Errorf("%s: %s: %w", filepath.Base(path), section, err)
		}
	}
	if tokens[token], err = json.Marshal(value); err != nil {
		return err
	}
	if file[section], err = json.Marshal(tokens); err != nil {
		return err
	}
	if data, err = json.Marshal(file); err != nil {
		return err
	}
	var indented bytes.Buffer
	if err := json.Indent(&indented, data, "", "  "); err != nil {
		return err
	}
	indented.WriteByte('\n')
	return writeFileAtomically(path, indented.Bytes())
}

// themeFileWidgets edits the look's own file. Each change goes straight to the file
// and the canvas, as nothing else shows what a colour looks like on the design.
// clearOverride takes away what this view says over the file's own value.
func (e *Editor) themeFileWidgets(parent, path string, width float64, y *float64, clearOverride func()) []*fluidui.Widget {
	name := filepath.Base(path)
	section, theme := e.themeSection(), e.designTheme()
	apply := func(token, value string) {
		if err := writeThemeToken(path, section, token, value); err != nil {
			e.report(err)
			return
		}
		clearOverride()
		if _, err := e.reloadStyle(); err != nil {
			e.Status = err.Error()
			return
		}
		e.Status = "Saved " + name
	}
	var defs []*fluidui.Widget
	label := func(id, text string) {
		defs = append(defs, &fluidui.Widget{ID: id + ":label", Parent: parent, Kind: fluidui.TextKind, Text: text, Size: 11, Weight: 500, Flex: absolute(0, *y, width, 18)})
		*y += 21
	}
	colour := func(id, text, token string, initial color.NRGBA) {
		label(id, text)
		picker := fluidui.NewColorPicker(fluidui.ColorPickerOptions{Color: initial, Compact: true, OnCommit: func(c color.NRGBA) {
			apply(token, fluidui.FormatHexColor(c, false))
		}})
		fields := picker.Widgets(e.UI, id, parent)
		fields[0].Flex = absolute(0, *y, width, 32)
		fields[0].Flex.Direction, fields[0].Flex.Gap = fluidui.Row, 6
		defs = append(defs, fields...)
		*y += 46
	}
	colour("theme:primary", "Primary colour", "primary", theme.Primary)
	colour("theme:background", "Background", "background", theme.Background)
	label("theme:radius", "Corner radius")
	shown := strings.TrimSuffix(readThemeToken(path, section, "radius"), "px")
	field := &fluidui.Widget{ID: "theme:radius", Parent: parent, Kind: fluidui.InputKind, Text: shown, Placeholder: "From the look it extends", Flex: absolute(0, *y, width, 32)}
	field.OnEvent = func(ev fluidui.Event) {
		input, ok := e.UI.Lookup(field.ID)
		if !ok || ev.Type != fluidui.Commit && ev.Type != fluidui.Blur || input.Text == shown {
			return
		}
		number, err := strconv.ParseFloat(strings.TrimSpace(input.Text), 64)
		if err != nil || !viewdoc.Finite(number) || number < 0 || number > 16384 {
			e.Status = "Corner radius: enter a finite number between 0 and 16384"
			return
		}
		shown = input.Text
		e.inspectorFocus = e.UI.Focused()
		apply("radius", strconv.FormatFloat(number, 'f', -1, 64)+"px")
	}
	defs = append(defs, field)
	*y += 46
	note := "Saved to " + name + " as you change it."
	if section == "dark" {
		note = "Saved to the dark part of " + name + ", for the dark appearance."
	}
	defs = append(defs, &fluidui.Widget{ID: "theme:note", Parent: parent, Kind: fluidui.TextKind, Text: note, Size: 10, Flex: absolute(0, *y, width, 32)})
	*y += 35
	return defs
}
