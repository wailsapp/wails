package viewdoc

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"math"
	"regexp"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui/skins"
)

// AppIdentity is the supported subset of the project's "config" object. All
// other config fields, including nested platform settings, are kept in Extra
// and round-trip through load, edit and save unchanged.
type AppIdentity struct {
	ProductName       string                     `json:"-"`
	CompanyName       string                     `json:"-"`
	ProductIdentifier string                     `json:"-"`
	Description       string                     `json:"-"`
	Version           string                     `json:"-"`
	FileAssociations  []string                   `json:"-"`
	URLSchemes        []string                   `json:"-"`
	Extra             map[string]json.RawMessage `json:"-"`
}

var appIdentityKeys = []string{"productName", "companyName", "productIdentifier", "description", "version", "fileAssociations", "urlSchemes"}

func (i AppIdentity) MarshalJSON() ([]byte, error) {
	type wire struct {
		ProductName       string   `json:"productName,omitempty"`
		CompanyName       string   `json:"companyName,omitempty"`
		ProductIdentifier string   `json:"productIdentifier,omitempty"`
		Description       string   `json:"description,omitempty"`
		Version           string   `json:"version,omitempty"`
		FileAssociations  []string `json:"fileAssociations,omitempty"`
		URLSchemes        []string `json:"urlSchemes,omitempty"`
	}
	return encodePreserved(wire{i.ProductName, i.CompanyName, i.ProductIdentifier, i.Description, i.Version, i.FileAssociations, i.URLSchemes}, i.Extra, appIdentityKeys)
}

func (i *AppIdentity) UnmarshalJSON(data []byte) error {
	type wire struct {
		ProductName       string   `json:"productName,omitempty"`
		CompanyName       string   `json:"companyName,omitempty"`
		ProductIdentifier string   `json:"productIdentifier,omitempty"`
		Description       string   `json:"description,omitempty"`
		Version           string   `json:"version,omitempty"`
		FileAssociations  []string `json:"fileAssociations,omitempty"`
		URLSchemes        []string `json:"urlSchemes,omitempty"`
	}
	var value wire
	extra, err := decodePreserved(data, &value, appIdentityKeys)
	if err == nil {
		*i = AppIdentity{ProductName: value.ProductName, CompanyName: value.CompanyName, ProductIdentifier: value.ProductIdentifier, Description: value.Description, Version: value.Version, FileAssociations: value.FileAssociations, URLSchemes: value.URLSchemes, Extra: extra}
	}
	return err
}

// ThemeSettings is the supported subset of the project's "theme" object. Family
// chooses the look and Mode the appearance. Primary is the brand colour, as any
// colour accepted by the Constructor style parser, and Radius the base corner
// radius. Both go over the family in both appearances, in the editor and in a
// running application alike. Radius is a pointer so a missing radius remains
// missing rather than becoming zero. Lights are the theme's lights, at most
// fluidui.MaxLights; none is the family's own, which is no light. A family whose
// skin draws no light ignores them.
type ThemeSettings struct {
	Family  string                     `json:"-"`
	Mode    string                     `json:"-"`
	Primary string                     `json:"-"`
	Radius  *float64                   `json:"-"`
	Lights  []LightSettings            `json:"-"`
	Extra   map[string]json.RawMessage `json:"-"`
}

// LightSettings is one of the "lights" of a project's theme: fluidui.Light as a
// view file writes it. Intensity is from 0, none, through 1, a normal light, to 2.
// Color is any colour the style parser reads, empty for white. Angle is in
// degrees clockwise from above; Height from just over 0, low, to 1, as high as it
// comes, which zero also means.
type LightSettings struct {
	Intensity float64 `json:"intensity"`
	Color     string  `json:"color,omitempty"`
	Angle     float64 `json:"angle,omitempty"`
	Height    float64 `json:"height,omitempty"`
}

// Issues are what is wrong with the light, if anything, each naming its field.
func (l LightSettings) Issues() []string {
	var issues []string
	if !Finite(l.Intensity) || l.Intensity < 0 || l.Intensity > 2 {
		issues = append(issues, fmt.Sprintf("intensity %v must be between 0 and 2", l.Intensity))
	}
	if !Finite(l.Angle) {
		issues = append(issues, fmt.Sprintf("angle %v must be a finite number of degrees", l.Angle))
	}
	if !Finite(l.Height) || l.Height < 0 || l.Height > 1 {
		issues = append(issues, fmt.Sprintf("height %v must be between 0 and 1", l.Height))
	}
	if l.Color != "" {
		if _, ok := parseColor(l.Color, fluidui.NeutralLight()); !ok {
			issues = append(issues, fmt.Sprintf("colour %q is not a supported colour", l.Color))
		}
	}
	return issues
}

// Light is the light as the toolkit draws it.
func (l LightSettings) Light(theme fluidui.Theme) (fluidui.Light, error) {
	if issues := l.Issues(); len(issues) > 0 {
		return fluidui.Light{}, errors.New(issues[0])
	}
	lighting := fluidui.Light{Intensity: l.Intensity, Angle: l.Angle, Height: l.Height}
	if l.Color != "" {
		lighting.Color, _ = parseColor(l.Color, theme)
	}
	return lighting, nil
}

// accent is what primary was once called. It is read and never written.
var themeSettingsKeys = []string{"family", "mode", "primary", "accent", "radius", "lights"}

// LightsIssues are what is wrong with a theme's lights, if anything.
func LightsIssues(lights []LightSettings) []string {
	var issues []string
	if len(lights) > fluidui.MaxLights {
		issues = append(issues, fmt.Sprintf("theme.lights has %d lights; the most is %d", len(lights), fluidui.MaxLights))
	}
	for i, light := range lights {
		for _, issue := range light.Issues() {
			issues = append(issues, fmt.Sprintf("theme.lights[%d].%s", i, issue))
		}
	}
	return issues
}

// ToolkitLights are lights as the toolkit draws them.
func ToolkitLights(lights []LightSettings, theme fluidui.Theme) ([fluidui.MaxLights]fluidui.Light, error) {
	var out [fluidui.MaxLights]fluidui.Light
	if issues := LightsIssues(lights); len(issues) > 0 {
		return out, errors.New(issues[0])
	}
	for i, light := range lights {
		out[i], _ = light.Light(theme)
	}
	return out, nil
}

func (s ThemeSettings) MarshalJSON() ([]byte, error) {
	type wire struct {
		Family  string          `json:"family,omitempty"`
		Mode    string          `json:"mode,omitempty"`
		Primary string          `json:"primary,omitempty"`
		Radius  *float64        `json:"radius,omitempty"`
		Lights  []LightSettings `json:"lights,omitempty"`
	}
	return encodePreserved(wire{s.Family, s.Mode, s.Primary, s.Radius, s.Lights}, s.Extra, themeSettingsKeys)
}

func (s *ThemeSettings) UnmarshalJSON(data []byte) error {
	type wire struct {
		Family  string          `json:"family,omitempty"`
		Mode    string          `json:"mode,omitempty"`
		Primary string          `json:"primary,omitempty"`
		Accent  string          `json:"accent,omitempty"`
		Radius  *float64        `json:"radius,omitempty"`
		Lights  []LightSettings `json:"lights,omitempty"`
	}
	var value wire
	extra, err := decodePreserved(data, &value, themeSettingsKeys)
	if err == nil {
		*s = ThemeSettings{Family: value.Family, Mode: value.Mode, Primary: cmp.Or(value.Primary, value.Accent), Radius: value.Radius, Lights: value.Lights, Extra: extra}
	}
	return err
}

// ProjectSettings is the identity and theme surface exposed by Constructor.
// Unknown fields in the underlying config and theme objects are retained.
type ProjectSettings struct {
	Identity AppIdentity
	Theme    ThemeSettings
}

// Settings decodes the project's config and theme objects. A missing or null
// object is treated as empty settings so older projects keep opening.
// Theme returns the family and mode a view file chooses, empty when it chooses
// none. A malformed value reads as empty, and loading the view reports it.
func (p *Project) Theme() (family, mode string) {
	var theme struct{ Family, Mode string }
	if p == nil || json.Unmarshal(p.Extra["theme"], &theme) != nil {
		return "", ""
	}
	return theme.Family, theme.Mode
}

// ThemeSettings decodes the project's theme object.
func (p *Project) ThemeSettings() (ThemeSettings, error) {
	var settings ThemeSettings
	if p == nil {
		return settings, fmt.Errorf("project is required")
	}
	if raw := p.Extra["theme"]; len(raw) > 0 && string(raw) != "null" {
		if err := json.Unmarshal(raw, &settings); err != nil {
			return settings, fmt.Errorf("theme: %w", err)
		}
	}
	return settings, nil
}

func (p *Project) Settings() (ProjectSettings, error) {
	var settings ProjectSettings
	if p == nil {
		return settings, fmt.Errorf("project is required")
	}
	if raw := p.Extra["config"]; len(raw) > 0 && string(raw) != "null" {
		if err := json.Unmarshal(raw, &settings.Identity); err != nil {
			return settings, fmt.Errorf("config: %w", err)
		}
	}
	theme, err := p.ThemeSettings()
	settings.Theme = theme
	return settings, err
}

// SetSettings writes the supported identity and theme fields back into the
// project's preserved config and theme objects. Unknown fields survive.
func (p *Project) SetSettings(settings ProjectSettings) error {
	if p == nil {
		return fmt.Errorf("project is required")
	}
	config, err := json.Marshal(settings.Identity)
	if err != nil {
		return err
	}
	theme, err := json.Marshal(settings.Theme)
	if err != nil {
		return err
	}
	if p.Extra == nil {
		p.Extra = map[string]json.RawMessage{}
	}
	// A view's project keeps its identity in build/config.yml, so a view that has no
	// config section should not gain an empty one.
	if _, present := p.Extra["config"]; present || string(config) != "{}" {
		p.Extra["config"] = config
	}
	p.Extra["theme"] = theme
	return nil
}

// Apply returns base with the supported theme values applied. Invalid values
// are returned as an error so hosts can report them and keep the base theme.
func (s ThemeSettings) Apply(base fluidui.Theme) (fluidui.Theme, error) {
	if s.Primary != "" {
		primary, ok := parseColor(s.Primary, base)
		if !ok {
			return base, fmt.Errorf("primary %q is not a supported colour", s.Primary)
		}
		ink := fluidui.ContrastingInk(primary)
		base.Primary, base.PrimaryForeground, base.Ring = primary, ink, primary
		base.SidebarPrimary, base.SidebarPrimaryForeground, base.SidebarRing = primary, ink, primary
	}
	if s.Radius != nil {
		if !Finite(*s.Radius) || *s.Radius < 0 || *s.Radius > 16384 {
			return base, fmt.Errorf("radius %v must be finite and between 0 and 16384", *s.Radius)
		}
		base.Radius = *s.Radius
	}
	if len(s.Lights) > 0 {
		lights, err := ToolkitLights(s.Lights, base)
		if err != nil {
			return base, err
		}
		base.Lights = lights
	}
	return base, base.Validate()
}

// Styled returns family with these settings over both of its appearances.
func (s ThemeSettings) Styled(family skins.Family) (skins.Family, error) {
	var err error
	if family.Light, err = s.Apply(family.Light); err != nil {
		return family, err
	}
	family.Dark, err = s.Apply(family.Dark)
	return family, err
}

var (
	reverseDNSIdentifier = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9]*(?:\.[A-Za-z0-9][A-Za-z0-9_-]*)+$`)
	appVersionPattern    = regexp.MustCompile(`^[0-9]+(?:\.[0-9]+){0,3}(?:[-+][0-9A-Za-z.-]+)?$`)
	urlSchemePattern     = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9+.-]*$`)
	fileExtensionPattern = regexp.MustCompile(`^\.[A-Za-z0-9][A-Za-z0-9._+-]*$`)
)

// NormalizeFileExtension trims an extension and makes it lower case. A leading
// period is required; values without one are returned unchanged so callers can
// report them as malformed.
func NormalizeFileExtension(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

// NormalizeURLScheme trims and lower-cases a URL scheme. The colon separator is
// not part of the scheme and is removed when present.
func NormalizeURLScheme(value string) string {
	return strings.ToLower(strings.TrimSuffix(strings.TrimSpace(value), ":"))
}

func validateFileExtension(value string) error {
	normalized := NormalizeFileExtension(value)
	if normalized == "" {
		return fmt.Errorf("must not be empty")
	}
	if !fileExtensionPattern.MatchString(normalized) {
		return fmt.Errorf("must be a single extension beginning with '.', such as .txt")
	}
	return nil
}

func validateURLScheme(value string) error {
	normalized := NormalizeURLScheme(value)
	if normalized == "" {
		return fmt.Errorf("must not be empty")
	}
	if !urlSchemePattern.MatchString(normalized) {
		return fmt.Errorf("must begin with a letter and contain only letters, digits, '+', '-', or '.', such as myapp")
	}
	return nil
}

// FileAssociationExtensions returns the declared extensions in a normalised,
// duplicate-free form suitable for Wails application options and rule matching.
func (s ProjectSettings) FileAssociationExtensions() []string {
	return normalizedEntries(s.Identity.FileAssociations, validateFileExtension, NormalizeFileExtension)
}

// URLSchemeNames returns the declared schemes in a normalised, duplicate-free
// form suitable for Wails package configuration and rule matching.
func (s ProjectSettings) URLSchemeNames() []string {
	return normalizedEntries(s.Identity.URLSchemes, validateURLScheme, NormalizeURLScheme)
}

func normalizedEntries(values []string, validate func(string) error, normalize func(string) string) []string {
	var result []string
	seen := map[string]bool{}
	for _, value := range values {
		if err := validate(value); err != nil {
			continue
		}
		normalized := normalize(value)
		if seen[normalized] {
			continue
		}
		seen[normalized] = true
		result = append(result, normalized)
	}
	return result
}

func (s ProjectSettings) associationDiagnostics() []string {
	var issues []string
	seenExtensions := map[string]int{}
	for i, value := range s.Identity.FileAssociations {
		if err := validateFileExtension(value); err != nil {
			issues = append(issues, fmt.Sprintf("config.fileAssociations[%d] %q %s", i, value, err))
			continue
		}
		normalized := NormalizeFileExtension(value)
		if previous, ok := seenExtensions[normalized]; ok {
			issues = append(issues, fmt.Sprintf("config.fileAssociations[%d] %q duplicates entry %d", i, value, previous))
		} else {
			seenExtensions[normalized] = i
		}
	}
	seenSchemes := map[string]int{}
	for i, value := range s.Identity.URLSchemes {
		if err := validateURLScheme(value); err != nil {
			issues = append(issues, fmt.Sprintf("config.urlSchemes[%d] %q %s", i, value, err))
			continue
		}
		normalized := NormalizeURLScheme(value)
		if previous, ok := seenSchemes[normalized]; ok {
			issues = append(issues, fmt.Sprintf("config.urlSchemes[%d] %q duplicates entry %d", i, value, previous))
		} else {
			seenSchemes[normalized] = i
		}
	}
	return issues
}

// Diagnostics reports identity and theme values that a Wails application
// cannot represent. Empty optional values are valid and fall back to defaults.
func (s ProjectSettings) Diagnostics() []string {
	var issues []string
	if value := s.Identity.ProductName; value != "" && strings.ContainsAny(value, "\r\n\t") {
		issues = append(issues, "config.productName must be a single line")
	}
	if value := s.Identity.CompanyName; value != "" && strings.ContainsAny(value, "\r\n\t") {
		issues = append(issues, "config.companyName must be a single line")
	}
	if value := s.Identity.ProductIdentifier; value != "" && !reverseDNSIdentifier.MatchString(value) {
		issues = append(issues, fmt.Sprintf("config.productIdentifier %q must be a reverse-DNS identifier such as com.example.app", value))
	}
	if value := s.Identity.Version; value != "" && !appVersionPattern.MatchString(value) {
		issues = append(issues, fmt.Sprintf("config.version %q must be a numeric version such as 1.2.3", value))
	}
	if s.Theme.Primary != "" {
		if _, ok := parseColor(s.Theme.Primary, fluidui.NeutralLight()); !ok {
			issues = append(issues, fmt.Sprintf("theme.primary %q is not a supported colour", s.Theme.Primary))
		}
	}
	if s.Theme.Radius != nil && (!Finite(*s.Theme.Radius) || *s.Theme.Radius < 0 || *s.Theme.Radius > 16384) {
		issues = append(issues, fmt.Sprintf("theme.radius %v must be finite and between 0 and 16384", *s.Theme.Radius))
	}
	issues = append(issues, LightsIssues(s.Theme.Lights)...)
	issues = append(issues, s.associationDiagnostics()...)
	return issues
}

func Finite(value float64) bool { return !math.IsNaN(value) && !math.IsInf(value, 0) }
