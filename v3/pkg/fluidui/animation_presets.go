package fluidui

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui/animations"
)

// AnimationPresetOptions overrides Animate.css timing for a widget preset.
type AnimationPresetOptions struct {
	Duration float64
	Delay    float64
	Repeat   int
	Infinite bool
	Easing   animations.Easing
}

// AnimationPreset returns a MotionSpec for an Animate.css preset. It is the
// root-package bridge to animations; the preset keyframes drive
// transforms, opacity and origin exactly as the generated table records.
func AnimationPreset(name string) (*MotionSpec, bool) {
	return AnimationPresetWith(name, AnimationPresetOptions{})
}

// AnimationPresetWith is AnimationPreset with timing overrides.
func AnimationPresetWith(name string, options AnimationPresetOptions) (*MotionSpec, bool) {
	preset, ok := animations.LookupPreset(name)
	if !ok {
		return nil, false
	}
	repeat := options.Repeat
	if options.Infinite {
		repeat = -1
	}
	animation := preset.AnimationWith(animations.PresetOptions{
		Duration: options.Duration,
		Delay:    options.Delay,
		Repeat:   repeat,
		Easing:   options.Easing,
	})
	return &MotionSpec{Keyframes: animation.Frames, Transition: animation.Transition}, true
}

// AnimationPresetNames lists every ported Animate.css preset.
func AnimationPresetNames() []string { return animations.PresetNames() }

// AnimationPresetCategories lists the preset categories in stylesheet order.
func AnimationPresetCategories() []string { return animations.PresetCategories() }
