// Named animation presets: a port of the Animate.css 4.1.1 keyframe set.
//
// The generated table is derived from Animate.css (Copyright 2021 Daniel Eden,
// Hippocratic License 2.1; see testdata/ANIMATE_CSS_LICENSE). The 2D projection
// keeps translate, scale, rotate, skew, opacity and transform origin.
// Perspective and 3D rotateX/rotateY are approximated by the corresponding
// scale axis because Transform is 2D. Names and categories follow the upstream
// stylesheet; durations, per-keyframe timing functions and transform origins are
// preserved.
package animations

import "strings"

// PresetVersion is the upstream Animate.css release the named presets port.
const PresetVersion = "4.1.1"

// Preset is one Animate.css named animation.
type Preset struct {
	Name      string
	Category  string
	Duration  float64
	Easing    Easing
	Keyframes []Keyframe
}

// Entrance reports an animation that brings something into view.
func (p Preset) Entrance() bool {
	return strings.HasSuffix(p.Category, "-in") || strings.Contains(p.Name, "In")
}

// Exit reports an animation that takes something out of view. The rest are for
// drawing attention to something that stays: bounce, pulse and so on.
func (p Preset) Exit() bool {
	return strings.HasSuffix(p.Category, "-out") || strings.Contains(p.Name, "Out") || p.Name == "hinge"
}

// Class returns the upstream CSS class name.
func (p Preset) Class() string { return "animate__" + p.Name }

// Animation returns the preset with its documented duration, repeat count and
// timing. The returned keyframes are independent of the package table.
func (p Preset) Animation() Animation { return p.AnimationWith(PresetOptions{}) }

// PresetOptions override selected Animate.css timing knobs.
type PresetOptions struct {
	Duration float64 // seconds; 0 keeps the preset duration
	Delay    float64 // seconds
	Repeat   int     // extra iterations; -1 means forever
	Easing   Easing
}

// AnimationWith builds an animation with the supplied overrides.
func (p Preset) AnimationWith(options PresetOptions) Animation {
	duration := p.Duration
	if options.Duration > 0 {
		duration = options.Duration
	}
	easing := p.Easing
	if easing == nil {
		easing = Ease
	}
	if options.Easing != nil {
		easing = options.Easing
	}
	transition := Transition{
		Type: TweenType, Duration: duration, Delay: options.Delay,
		Easing: easing, Repeat: options.Repeat,
	}
	return KeyframeAnimation(transition, p.Keyframes...)
}

// Presets returns every preset in stylesheet order.
func Presets() []Preset { return append([]Preset(nil), presets...) }

// PresetNames returns every preset name in stylesheet order.
func PresetNames() []string {
	names := make([]string, len(presets))
	for i, preset := range presets {
		names[i] = preset.Name
	}
	return names
}

// LookupPreset finds a preset by name. The "animate__" prefix and the CSS dot are
// optional, so "bounce", "animate__bounce" and ".animate__bounce" all work.
func LookupPreset(name string) (Preset, bool) {
	if len(name) > 0 && name[0] == '.' {
		name = name[1:]
	}
	if len(name) > len("animate__") && name[:len("animate__")] == "animate__" {
		name = name[len("animate__"):]
	}
	for _, preset := range presets {
		if preset.Name == name {
			return preset, true
		}
	}
	return Preset{}, false
}

// PresetCategories returns the categories present in the table, in first-appearance
// order.
func PresetCategories() []string {
	seen := make(map[string]bool)
	var out []string
	for _, preset := range presets {
		if !seen[preset.Category] {
			seen[preset.Category] = true
			out = append(out, preset.Category)
		}
	}
	return out
}

// PresetsByCategory returns presets in one category, preserving stylesheet order.
func PresetsByCategory(category string) []Preset {
	var out []Preset
	for _, preset := range presets {
		if preset.Category == category {
			out = append(out, preset)
		}
	}
	return out
}

// PresetCount returns the number of presets.
func PresetCount() int { return len(presets) }
