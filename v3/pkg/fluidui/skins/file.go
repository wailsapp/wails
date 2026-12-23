package skins

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"image/color"
	"io/fs"
	"path"
	"reflect"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"github.com/wailsapp/wails/v3/internal/fluidui/hints"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// ThemesDir holds a project's theme files, inside its views directory.
const ThemesDir = "themes"

// ThemeExtension ends a theme file's name. The rest of the name is the value
// theme.family uses to choose it.
const ThemeExtension = ".theme.json"

// themeFile is a family as data. Tokens apply to both appearances, and each value
// may be written plainly or in the Design Tokens form {"$value": ...}.
type themeFile struct {
	Extends string                     `json:"extends"`
	Tokens  map[string]json.RawMessage `json:"tokens"`
	Light   map[string]json.RawMessage `json:"light"`
	Dark    map[string]json.RawMessage `json:"dark"`
	Metrics map[string]json.RawMessage `json:"metrics"`
	Motion  map[string]json.RawMessage `json:"motion"`
}

// Resolve finds a family by name: a built-in, or a theme file in fsys beneath dir.
// Reading the file each time is what lets a running application restyle itself.
func Resolve(fsys fs.FS, dir, name string) (Family, error) {
	if family, ok := Lookup(name); ok {
		return family, nil
	}
	file := path.Join(dir, ThemesDir, name+ThemeExtension)
	data, err := fs.ReadFile(fsys, file)
	if errors.Is(err, fs.ErrNotExist) {
		families := Families(fsys, dir)
		return Family{}, fmt.Errorf("unknown family %q; use one of %s, or add %s%s", name, strings.Join(families, ", "), file, hints.DidYouMean(name, families))
	}
	if err != nil {
		return Family{}, err
	}
	family, err := ParseTheme(name, data)
	if err != nil {
		return Family{}, fmt.Errorf("%s: %w", file, err)
	}
	return family, nil
}

// Families lists what theme.family can name: the built-ins, then the theme files
// in fsys beneath dir.
func Families(fsys fs.FS, dir string) []string {
	names := []string{Borealis, Australis}
	entries, _ := fs.ReadDir(fsys, path.Join(dir, ThemesDir))
	for _, entry := range entries {
		if name, ok := strings.CutSuffix(entry.Name(), ThemeExtension); ok && !entry.IsDir() {
			names = append(names, name)
		}
	}
	return names
}

// ParseTheme builds a family from a theme file's contents.
func ParseTheme(name string, data []byte) (Family, error) {
	var file themeFile
	decoder := json.NewDecoder(strings.NewReader(string(data)))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&file); err != nil {
		return Family{}, errors.New("invalid theme: " + describeDecode(data, err))
	}
	// A decoder stops after the first value, so a stray bracket would pass.
	if rest := bytes.TrimLeft(data[decoder.InputOffset():], " \t\r\n"); len(rest) > 0 {
		line, column := hints.Position(data, len(data)-len(rest))
		return Family{}, fmt.Errorf("invalid theme: line %d, column %d: unexpected text after the end of the theme", line, column)
	}
	base, ok := Lookup(file.Extends)
	if !ok {
		return Family{}, fmt.Errorf("extends: unknown family %q; use %s or %s%s", file.Extends, Borealis, Australis, hints.DidYouMean(file.Extends, []string{Borealis, Australis}))
	}
	family := Family{Name: name, Light: base.Light, Dark: base.Dark}
	for _, mode := range []struct {
		name   string
		tokens map[string]json.RawMessage
		theme  *fluidui.Theme
	}{{"light", file.Light, &family.Light}, {"dark", file.Dark, &family.Dark}} {
		merged := make(map[string]json.RawMessage, len(file.Tokens)+len(mode.tokens))
		for key, value := range file.Tokens {
			merged[key] = value
		}
		for key, value := range mode.tokens {
			merged[key] = value
		}
		if failed, err := applyColors(mode.theme, merged); err != nil {
			// A shared token is wrong in the place it was written.
			if _, own := mode.tokens[failed]; !own {
				return Family{}, fmt.Errorf("tokens: %w", err)
			}
			return Family{}, fmt.Errorf("%s: %w", mode.name, err)
		}
		if err := mode.theme.Validate(); err != nil {
			return Family{}, fmt.Errorf("%s: %w", mode.name, err)
		}
	}
	skin := fileSkin{Skin: base.Skin, metrics: base.Skin.Metrics(), motion: copyMotion(base.Skin.Motion())}
	if err := applyMetrics(&skin.metrics, file.Metrics); err != nil {
		return Family{}, fmt.Errorf("metrics: %w", err)
	}
	if err := applyMotion(skin.motion, file.Motion); err != nil {
		return Family{}, fmt.Errorf("motion: %w", err)
	}
	family.Skin = skin
	if _, pure := base.Skin.(interface{ PaintsOnlyFromArguments() }); pure {
		family.Skin = pureFileSkin{skin}
	}
	return family, nil
}

// fileSkin paints exactly as its base and changes only sizes and timings.
type fileSkin struct {
	fluidui.Skin
	metrics fluidui.Metrics
	motion  *fluidui.MotionTheme
}

func (s fileSkin) Metrics() fluidui.Metrics     { return s.metrics }
func (s fileSkin) Motion() *fluidui.MotionTheme { return s.motion }

// OwnsSelectionIndicator keeps the base's selection painting, which embedding the
// Skin interface alone would lose.
func (s fileSkin) OwnsSelectionIndicator(kind fluidui.Kind) bool {
	owner, ok := s.Skin.(fluidui.SelectionIndicatorSkin)
	return ok && owner.OwnsSelectionIndicator(kind)
}

// pureFileSkin keeps the paint reuse of a base that allows it.
type pureFileSkin struct{ fileSkin }

func (pureFileSkin) PaintsOnlyFromArguments() {}

func copyMotion(motion *fluidui.MotionTheme) *fluidui.MotionTheme {
	if motion == nil {
		return fluidui.DefaultMotion()
	}
	copied := *motion
	return &copied
}

// fieldName turns a Go field name into its token name: CardForeground is cardForeground.
func fieldName(name string) string {
	return string(unicode.ToLower(rune(name[0]))) + name[1:]
}

// ColorTokens lists the names a theme file may set for its colours.
func ColorTokens() []string {
	return sortedNames(reflect.TypeOf(fluidui.Theme{}), func(field reflect.StructField) bool {
		return field.Type == reflect.TypeOf(color.NRGBA{}) || field.Name == "Radius"
	}, "chart1", "chart2", "chart3", "chart4", "chart5")
}

// MetricTokens lists the names a theme file may set under metrics.
func MetricTokens() []string {
	return sortedNames(reflect.TypeOf(fluidui.Metrics{}), func(reflect.StructField) bool { return true })
}

// MotionTokens lists the names a theme file may set under motion.
func MotionTokens() []string {
	return sortedNames(reflect.TypeOf(fluidui.MotionTheme{}), func(field reflect.StructField) bool {
		return field.Type == reflect.TypeOf(fluidui.Transition{})
	})
}

func sortedNames(kind reflect.Type, include func(reflect.StructField) bool, extra ...string) []string {
	names := append([]string{}, extra...)
	for i := range kind.NumField() {
		if field := kind.Field(i); include(field) {
			names = append(names, fieldName(field.Name))
		}
	}
	sort.Strings(names)
	return names
}

func unknownToken(name string, valid []string) error {
	return fmt.Errorf("unknown token %q%s; use one of %s", name, hints.DidYouMean(name, valid), strings.Join(valid, ", "))
}

// describeDecode words a failed decode of a theme file. An unknown field is the
// decoder's only untyped error, and it is usually a misspelt section.
func describeDecode(data []byte, err error) string {
	message := hints.JSON(data, err)
	if field, ok := strings.CutPrefix(message, "unknown field "); ok {
		name := strings.Trim(field, `"`)
		sections := []string{"extends", "tokens", "light", "dark", "metrics", "motion"}
		if hint := hints.DidYouMean(name, sections); hint != "" {
			return message + hint
		}
		return message + "; use " + strings.Join(sections, ", ")
	}
	return message
}

// tokenValue unwraps {"$value": ...}, the Design Tokens form of a value.
func tokenValue(raw json.RawMessage) (any, error) {
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		return nil, err
	}
	if token, ok := value.(map[string]any); ok {
		if wrapped, ok := token["$value"]; ok {
			return wrapped, nil
		}
	}
	return value, nil
}

var alias = regexp.MustCompile(`^\{([A-Za-z0-9]+)\}$`)

// resolveToken follows aliases such as {primary} through the set being read.
func resolveToken(tokens map[string]json.RawMessage, name string) (any, error) {
	seen := map[string]bool{name: true}
	for {
		value, err := tokenValue(tokens[name])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		text, isText := value.(string)
		match := alias.FindStringSubmatch(text)
		if !isText || match == nil {
			return value, nil
		}
		name = match[1]
		if seen[name] {
			return nil, fmt.Errorf("alias cycle through %q", name)
		}
		seen[name] = true
		if _, ok := tokens[name]; !ok {
			return nil, fmt.Errorf("alias to %q, which is not set here%s", name, hints.DidYouMean(name, sortedKeys(tokens)))
		}
	}
}

// applyColors returns the name of the token it could not apply.
func applyColors(theme *fluidui.Theme, tokens map[string]json.RawMessage) (string, error) {
	valid := ColorTokens()
	target := reflect.ValueOf(theme).Elem()
	for _, name := range sortedKeys(tokens) {
		// Checked first: a misspelt name's value is rarely what its error is about.
		if name == "" || !slices.Contains(valid, fieldName(name)) {
			return name, unknownToken(name, valid)
		}
		value, err := resolveToken(tokens, name)
		if err != nil {
			return name, err
		}
		if name == "radius" {
			radius, err := pixels(value)
			if err != nil {
				return name, fmt.Errorf("radius: %w", err)
			}
			theme.Radius = radius
			continue
		}
		parsed, err := parseColor(value)
		if err != nil {
			return name, fmt.Errorf("%s: %w", name, err)
		}
		if strings.HasPrefix(name, "chart") {
			index, err := strconv.Atoi(strings.TrimPrefix(name, "chart"))
			if err != nil || index < 1 || index > len(theme.Chart) {
				return name, unknownToken(name, valid)
			}
			theme.Chart[index-1] = parsed
			continue
		}
		field := tokenField(target, name)
		if !field.IsValid() || field.Type() != reflect.TypeOf(color.NRGBA{}) {
			return name, unknownToken(name, valid)
		}
		field.Set(reflect.ValueOf(parsed))
	}
	return "", nil
}

func applyMetrics(metrics *fluidui.Metrics, tokens map[string]json.RawMessage) error {
	target := reflect.ValueOf(metrics).Elem()
	for _, name := range sortedKeys(tokens) {
		field := tokenField(target, name)
		if !field.IsValid() {
			return unknownToken(name, MetricTokens())
		}
		value, err := resolveToken(tokens, name)
		if err != nil {
			return err
		}
		size, err := pixels(value)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		field.SetFloat(size)
	}
	return nil
}

func applyMotion(motion *fluidui.MotionTheme, tokens map[string]json.RawMessage) error {
	target := reflect.ValueOf(motion).Elem()
	for _, name := range sortedKeys(tokens) {
		field := tokenField(target, name)
		if !field.IsValid() || field.Type() != reflect.TypeOf(fluidui.Transition{}) {
			return unknownToken(name, MotionTokens())
		}
		value, err := resolveToken(tokens, name)
		if err != nil {
			return err
		}
		seconds, err := duration(value)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		timing := field.Interface().(fluidui.Transition)
		timing.Duration, timing.Spring = seconds, nil
		field.Set(reflect.ValueOf(timing))
	}
	return nil
}

// tokenField finds the Go field a token sets. The result is invalid for a name
// that has none, including an empty one.
func tokenField(target reflect.Value, name string) reflect.Value {
	if name == "" {
		return reflect.Value{}
	}
	return target.FieldByName(strings.ToUpper(name[:1]) + name[1:])
}

func sortedKeys(tokens map[string]json.RawMessage) []string {
	keys := make([]string, 0, len(tokens))
	for key := range tokens {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func parseColor(value any) (color.NRGBA, error) {
	text, ok := value.(string)
	if !ok || !strings.HasPrefix(text, "#") {
		return color.NRGBA{}, fmt.Errorf("want a #rrggbb colour, not %v", value)
	}
	hex := text[1:]
	if len(hex) == 3 || len(hex) == 4 {
		var doubled strings.Builder
		for _, digit := range hex {
			doubled.WriteRune(digit)
			doubled.WriteRune(digit)
		}
		hex = doubled.String()
	}
	if len(hex) == 6 {
		hex += "ff"
	}
	bits, err := strconv.ParseUint(hex, 16, 32)
	if len(hex) != 8 || err != nil {
		return color.NRGBA{}, fmt.Errorf("want a #rrggbb colour, not %q", text)
	}
	return color.NRGBA{R: uint8(bits >> 24), G: uint8(bits >> 16), B: uint8(bits >> 8), A: uint8(bits)}, nil
}

// measure reads a number, "12px" or {"value": 12, "unit": "px"}.
func measure(value any, units ...string) (float64, string, error) {
	switch typed := value.(type) {
	case float64:
		return typed, "", nil
	case string:
		for _, unit := range units {
			if number, found := strings.CutSuffix(typed, unit); found {
				parsed, err := strconv.ParseFloat(number, 64)
				return parsed, unit, err
			}
		}
	case map[string]any:
		number, isNumber := typed["value"].(float64)
		unit, isUnit := typed["unit"].(string)
		for _, allowed := range units {
			if isNumber && isUnit && unit == allowed {
				return number, unit, nil
			}
		}
	}
	return 0, "", fmt.Errorf("want a number or a value in %s, not %v", strings.Join(units, " or "), value)
}

func pixels(value any) (float64, error) {
	size, _, err := measure(value, "px")
	return size, err
}

// duration returns seconds. Plain numbers are milliseconds, like "120ms".
func duration(value any) (float64, error) {
	amount, unit, err := measure(value, "ms", "s")
	if unit == "s" {
		return amount, err
	}
	return amount / 1000, err
}
