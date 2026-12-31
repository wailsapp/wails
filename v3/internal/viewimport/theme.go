// Package viewimport turns parts of a shadcn/ui web frontend into project files,
// and reports the rest as a work list. The deterministic parts are done here so
// that a person or an LLM spends its effort on what needs judgement.
//
// This package must not import FluidUI: the wails3 CLI links it.
package viewimport

import (
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// ColorTokens are the theme tokens a stylesheet can set. A test keeps this list
// equal to the toolkit's.
var ColorTokens = []string{
	"accent", "accentForeground", "background", "border", "card", "cardForeground",
	"chart1", "chart2", "chart3", "chart4", "chart5", "destructive", "destructiveForeground",
	"foreground", "input", "muted", "mutedForeground", "popover", "popoverForeground",
	"primary", "primaryForeground", "radius", "ring", "secondary", "secondaryForeground",
	"sidebar", "sidebarAccent", "sidebarAccentForeground", "sidebarBorder", "sidebarForeground",
	"sidebarPrimary", "sidebarPrimaryForeground", "sidebarRing",
}

// ThemeImport is a converted stylesheet.
type ThemeImport struct {
	// File is the contents of a theme file.
	File []byte
	// Skipped names the variables with no token, such as fonts and shadows.
	Skipped []string
}

var (
	lightBlock = regexp.MustCompile(`(?s)(?:^|[\s}]):root\s*\{(.*?)\}`)
	darkBlock  = regexp.MustCompile(`(?s)\.dark\s*\{(.*?)\}`)
	variable   = regexp.MustCompile(`--([a-zA-Z0-9-]+)\s*:\s*([^;]+);`)
	comment    = regexp.MustCompile(`(?s)/\*.*?\*/`)
)

// ImportTheme converts the :root and .dark variables of a shadcn stylesheet. It
// handles the oklch, hsl and hex values and the bare "222 47% 11%" form that
// shadcn has used.
func ImportTheme(css, extends string) (*ThemeImport, error) {
	css = comment.ReplaceAllString(css, "")
	light := lightBlock.FindStringSubmatch(css)
	if light == nil {
		return nil, fmt.Errorf("no :root block with theme variables")
	}
	skipped := map[string]bool{}
	lightTokens, err := readBlock(light[1], skipped)
	if err != nil {
		return nil, fmt.Errorf(":root: %w", err)
	}
	if len(lightTokens) == 0 {
		return nil, fmt.Errorf(":root has no theme variables")
	}
	darkTokens := map[string]string{}
	if dark := darkBlock.FindStringSubmatch(css); dark != nil {
		if darkTokens, err = readBlock(dark[1], skipped); err != nil {
			return nil, fmt.Errorf(".dark: %w", err)
		}
	}
	tokens := map[string]string{}
	for name, value := range lightTokens {
		if other, inDark := darkTokens[name]; !inDark || other == value {
			tokens[name] = value
			delete(lightTokens, name)
			delete(darkTokens, name)
		}
	}
	var file strings.Builder
	file.WriteString("{\n")
	fmt.Fprintf(&file, "  \"extends\": %q,\n", extends)
	writeTokens(&file, "tokens", tokens, ",")
	writeTokens(&file, "light", lightTokens, ",")
	writeTokens(&file, "dark", darkTokens, "")
	file.WriteString("}\n")
	names := make([]string, 0, len(skipped))
	for name := range skipped {
		names = append(names, name)
	}
	sort.Strings(names)
	return &ThemeImport{File: []byte(file.String()), Skipped: names}, nil
}

func writeTokens(file *strings.Builder, section string, tokens map[string]string, end string) {
	names := make([]string, 0, len(tokens))
	for name := range tokens {
		names = append(names, name)
	}
	sort.Strings(names)
	fmt.Fprintf(file, "  %q: {", section)
	for index, name := range names {
		if index > 0 {
			file.WriteString(",")
		}
		value, _ := json.Marshal(tokens[name])
		fmt.Fprintf(file, "\n    %q: %s", name, value)
	}
	if len(names) > 0 {
		file.WriteString("\n  ")
	}
	file.WriteString("}" + end + "\n")
}

func readBlock(block string, skipped map[string]bool) (map[string]string, error) {
	tokens := map[string]string{}
	for _, match := range variable.FindAllStringSubmatch(block, -1) {
		name, ok := tokenName(match[1])
		if !ok {
			skipped["--"+match[1]] = true
			continue
		}
		value, err := tokenValue(name, strings.TrimSpace(match[2]))
		if err != nil {
			return nil, fmt.Errorf("--%s: %w", match[1], err)
		}
		tokens[name] = value
	}
	return tokens, nil
}

// tokenName turns card-foreground into cardForeground. Older shadcn themes call
// the sidebar's surface sidebar-background.
func tokenName(variable string) (string, bool) {
	if variable == "sidebar-background" {
		variable = "sidebar"
	}
	words := strings.Split(variable, "-")
	name := words[0]
	for _, word := range words[1:] {
		if word == "" {
			return "", false
		}
		if word[0] >= '0' && word[0] <= '9' {
			name += word
		} else {
			name += strings.ToUpper(word[:1]) + word[1:]
		}
	}
	index := sort.SearchStrings(ColorTokens, name)
	return name, index < len(ColorTokens) && ColorTokens[index] == name
}

var reference = regexp.MustCompile(`^var\(--([a-zA-Z0-9-]+)\)$`)

func tokenValue(name, value string) (string, error) {
	if match := reference.FindStringSubmatch(value); match != nil {
		target, ok := tokenName(match[1])
		if !ok {
			return "", fmt.Errorf("refers to --%s, which is not a theme token", match[1])
		}
		return "{" + target + "}", nil
	}
	if name == "radius" {
		return radiusPixels(value)
	}
	return cssColor(value)
}

// radiusPixels assumes the browser's default of 16 pixels to the rem.
func radiusPixels(value string) (string, error) {
	for unit, scale := range map[string]float64{"rem": 16, "px": 1} {
		if number, ok := strings.CutSuffix(value, unit); ok {
			parsed, err := strconv.ParseFloat(strings.TrimSpace(number), 64)
			if err != nil {
				break
			}
			return strconv.FormatFloat(parsed*scale, 'f', -1, 64) + "px", nil
		}
	}
	return "", fmt.Errorf("want a size in rem or px, not %q", value)
}

var function = regexp.MustCompile(`^([a-z]+)\((.*)\)$`)

func cssColor(value string) (string, error) {
	if strings.HasPrefix(value, "#") {
		return value, nil
	}
	if match := function.FindStringSubmatch(value); match != nil {
		parts, alpha, err := colorArguments(match[2])
		if err != nil {
			return "", fmt.Errorf("%q: %w", value, err)
		}
		switch match[1] {
		case "oklch":
			if len(parts) == 3 {
				return hexColor(oklch(parts[0], parts[1], parts[2]), alpha), nil
			}
		case "hsl", "hsla":
			if len(parts) == 3 {
				return hexColor(hsl(parts[0], parts[1], parts[2]), alpha), nil
			}
		case "rgb", "rgba":
			if len(parts) == 3 {
				return hexColor([3]float64{parts[0] / 255, parts[1] / 255, parts[2] / 255}, alpha), nil
			}
		}
		return "", fmt.Errorf("unsupported colour %q", value)
	}
	parts, alpha, err := colorArguments(value)
	if err == nil && len(parts) == 3 {
		return hexColor(hsl(parts[0], parts[1], parts[2]), alpha), nil
	}
	return "", fmt.Errorf("unsupported colour %q", value)
}

// colorArguments reads "0.5 0.1 200 / 40%" or "200, 50%, 40%". Percentages stay
// in their written scale, except in the alpha.
func colorArguments(text string) ([]float64, float64, error) {
	alpha := 1.0
	body, slash, hasAlpha := strings.Cut(text, "/")
	fields := strings.Fields(strings.ReplaceAll(body, ",", " "))
	if !hasAlpha && len(fields) == 4 {
		slash, fields, hasAlpha = fields[3], fields[:3], true
	}
	if hasAlpha {
		slash = strings.TrimSpace(slash)
		number, percent := strings.CutSuffix(slash, "%")
		parsed, err := strconv.ParseFloat(number, 64)
		if err != nil {
			return nil, 0, err
		}
		if percent {
			parsed /= 100
		}
		alpha = parsed
	}
	parts := make([]float64, len(fields))
	for index, field := range fields {
		parsed, err := strconv.ParseFloat(strings.TrimRight(field, "%deg"), 64)
		if err != nil {
			return nil, 0, err
		}
		parts[index] = parsed
	}
	return parts, alpha, nil
}

func hexColor(rgb [3]float64, alpha float64) string {
	channel := func(value float64) int { return int(math.Round(math.Min(1, math.Max(0, value)) * 255)) }
	text := fmt.Sprintf("#%02x%02x%02x", channel(rgb[0]), channel(rgb[1]), channel(rgb[2]))
	if alpha < 1 {
		text += fmt.Sprintf("%02x", channel(alpha))
	}
	return text
}

func oklch(lightness, chroma, hue float64) [3]float64 {
	radians := hue * math.Pi / 180
	a, b := chroma*math.Cos(radians), chroma*math.Sin(radians)
	cube := func(x float64) float64 { return x * x * x }
	l := cube(lightness + .3963377774*a + .2158037573*b)
	m := cube(lightness - .1055613458*a - .0638541728*b)
	s := cube(lightness - .0894841775*a - 1.2914855480*b)
	gamma := func(x float64) float64 {
		if x <= .0031308 {
			return 12.92 * x
		}
		return 1.055*math.Pow(x, 1/2.4) - .055
	}
	return [3]float64{
		gamma(4.0767416621*l - 3.3077115913*m + .2309699292*s),
		gamma(-1.2684380046*l + 2.6097574011*m - .3413193965*s),
		gamma(-.0041960863*l - .7034186147*m + 1.7076147010*s),
	}
}

func hsl(hue, saturation, lightness float64) [3]float64 {
	saturation, lightness = saturation/100, lightness/100
	chroma := (1 - math.Abs(2*lightness-1)) * saturation
	channel := func(n float64) float64 {
		k := math.Mod(n+hue/30, 12)
		return lightness - chroma/2*math.Max(-1, math.Min(math.Min(k-3, 9-k), 1))
	}
	return [3]float64{channel(0), channel(8), channel(4)}
}
