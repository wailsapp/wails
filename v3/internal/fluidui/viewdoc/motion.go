package viewdoc

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/hints"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/animations"
)

// MotionKey is a node's motion in a view file. It holds the fields of NodeMotion, which
// become the same fluidui.MotionSpec, ComponentTransitionSpec and MorphStates a Go application
// writes by hand: a view has no motion of its own.
const MotionKey = "motion"

// NodeMotion is how a node moves.
//
//	"motion": {
//	  "enter": { "preset": "fadeInUp", "duration": 0.3, "delay": 0.1 },
//	  "exit": { "preset": "fadeOutDown", "duration": 0.2 },
//	  "hover": { "scale": 1.04 }
//	}
//
// A custom transition shader has no form here: it is program source, which a check with
// no GPU cannot compile, so it stays in Go, in fluidui.TransitionShader.
type NodeMotion struct {
	// Preset and ExitPreset are the older spellings of Enter.Preset and Exit.Preset.
	// Files that have them stay good, and Motion moves them across, so that nothing
	// past it reads them and the next edit saves the newer spelling.
	Preset string `json:"preset,omitempty"`
	// Enter is how the node comes into view.
	Enter MotionPhase `json:"enter,omitzero"`
	// Exit is how it leaves as a visible binding hides it.
	Exit       MotionPhase `json:"exit,omitzero"`
	ExitPreset string      `json:"exitPreset,omitempty"`
	// Hover, Tap and Focus apply while the pointer is over it, pressing it, or while it
	// has focus.
	Hover MotionProps `json:"hover,omitempty"`
	Tap   MotionProps `json:"tap,omitempty"`
	Focus MotionProps `json:"focus,omitempty"`
	// Effect works on the pixels of the whole node as a visible binding shows or hides
	// it, and the node keeps its place in the layout.
	Effect string `json:"effect,omitempty"`
	// Transition times all of the above, and a change of state.
	Transition *MotionTiming `json:"transition,omitempty"`
	// States are named looks, and State the one the node starts in. A "state" binding
	// says which it shows, and the change is a morph.
	States map[string]MotionState `json:"states,omitempty"`
	State  string                 `json:"state,omitempty"`
	// Scene is how a pages node moves from one page to another.
	Scene *MotionScene `json:"scene,omitempty"`
	// SceneKey pairs this node with the one of the same key on another page, for a
	// scene.
	SceneKey string `json:"sceneKey,omitempty"`
}

// MotionProps are animated properties by name: see motionProperties.
type MotionProps map[string]float64

// MotionPhase is one way in or out of view: a named Preset, or Props for what the node
// starts from or ends at. Duration and Delay time this phase alone, in seconds, ahead of
// the node's transition, and a preset keeps its own for what neither says.
type MotionPhase struct {
	Preset   string
	Duration float64
	Delay    float64
	Props    MotionProps
}

// phaseKeys are what a phase says that is not a property.
var phaseKeys = []string{"preset", "duration", "delay"}

// IsZero reports a phase that says nothing, which is left out of the file.
func (p MotionPhase) IsZero() bool {
	return p.Preset == "" && p.Duration == 0 && p.Delay == 0 && len(p.Props) == 0
}

// Moves reports a phase with something to play. A time alone has nothing to time.
func (p MotionPhase) Moves() bool { return p.Preset != "" || len(p.Props) > 0 }

// MarshalJSON writes the phase's own keys first, and then the properties in order.
func (p MotionPhase) MarshalJSON() ([]byte, error) {
	fields := make(map[string]json.RawMessage, len(p.Props)+len(phaseKeys))
	for name, value := range p.Props {
		data, err := json.Marshal(value)
		if err != nil {
			return nil, err
		}
		fields[name] = data
	}
	if p.Preset != "" {
		data, err := json.Marshal(p.Preset)
		if err != nil {
			return nil, err
		}
		fields["preset"] = data
	}
	if p.Duration != 0 {
		fields["duration"] = strconv.AppendFloat(nil, p.Duration, 'g', -1, 64)
	}
	if p.Delay != 0 {
		fields["delay"] = strconv.AppendFloat(nil, p.Delay, 'g', -1, 64)
	}
	return orderedObject(fields, phaseKeys)
}

// UnmarshalJSON separates the phase's own keys from the properties.
func (p *MotionPhase) UnmarshalJSON(data []byte) error {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	var phase MotionPhase
	for key, raw := range fields {
		if problem := phaseFieldProblem(key, raw); problem != "" {
			return fmt.Errorf("%s %s", key, problem)
		}
		var err error
		switch key {
		case "preset":
			err = json.Unmarshal(raw, &phase.Preset)
		case "duration":
			err = json.Unmarshal(raw, &phase.Duration)
		case "delay":
			err = json.Unmarshal(raw, &phase.Delay)
		default:
			var value float64
			if err = json.Unmarshal(raw, &value); err == nil {
				if phase.Props == nil {
					phase.Props = MotionProps{}
				}
				phase.Props[key] = value
			}
		}
		if err != nil {
			return err
		}
	}
	*p = phase
	return nil
}

// phaseFieldProblem says what is wrong with the type of one key of a phase.
func phaseFieldProblem(key string, raw json.RawMessage) string {
	var text string
	if key == "preset" {
		if json.Unmarshal(raw, &text) != nil {
			return "must be the name of a preset, in quotes"
		}
		return ""
	}
	var number float64
	if json.Unmarshal(raw, &number) != nil {
		if slices.Contains(phaseKeys, key) {
			return "must be a number of seconds"
		}
		return "must be a number"
	}
	return ""
}

// MotionTiming says how long something takes. Spring replaces Duration and Ease.
type MotionTiming struct {
	Duration float64 `json:"duration,omitempty"`
	Delay    float64 `json:"delay,omitempty"`
	Ease     string  `json:"ease,omitempty"`
	Spring   string  `json:"spring,omitempty"`
	Repeat   int     `json:"repeat,omitempty"` // -1 repeats for ever
}

// MotionState is what differs from the node in one of its looks.
type MotionState struct {
	Style map[string]string `json:"style,omitempty"`
	// Parts holds the same for nodes inside this one, by ID.
	Parts map[string]MotionStatePart `json:"parts,omitempty"`
}

// MotionStatePart is what differs from a node inside a node with states.
type MotionStatePart struct {
	Style map[string]string `json:"style,omitempty"`
}

var motionKeys = []string{"preset", "enter", "exit", "exitPreset", "hover", "tap", "focus", "effect", "transition", "states", "state", "scene", "sceneKey"}

// motionProperties is what a property name sets.
var motionProperties = map[string]func(animations.Props, float64) animations.Props{
	"opacity":    animations.Props.WithOpacity,
	"x":          animations.Props.WithX,
	"y":          animations.Props.WithY,
	"xPercent":   animations.Props.WithXPercent,
	"yPercent":   animations.Props.WithYPercent,
	"scale":      animations.Props.WithScale,
	"scaleX":     animations.Props.WithScaleX,
	"scaleY":     animations.Props.WithScaleY,
	"rotate":     animations.Props.WithRotate,
	"blur":       animations.Props.WithBlur,
	"brightness": animations.Props.WithBrightness,
	"saturation": animations.Props.WithSaturation,
	"contrast":   animations.Props.WithContrast,
	"grayscale":  animations.Props.WithGrayscale,
	"sepia":      animations.Props.WithSepia,
}

var motionEases = map[string]animations.Easing{
	"linear": animations.Linear, "easeIn": animations.EaseIn, "easeOut": animations.EaseOut, "easeInOut": animations.EaseInOut,
	"sineOut": animations.SineOut, "sineInOut": animations.SineInOut, "cubicOut": animations.CubicOut, "cubicInOut": animations.CubicInOut,
	"expoOut": animations.ExpoOut, "circOut": animations.CircOut, "backOut": animations.BackOut(animations.BackOvershoot),
	"elasticOut": animations.ElasticOut(animations.ElasticAmplitude, animations.ElasticPeriod), "bounceOut": animations.BounceOut,
}

var motionSprings = map[string]func() animations.Spring{
	"default": animations.SpringDefault, "gentle": animations.SpringGentle, "wobbly": animations.SpringWobbly,
	"stiff": animations.SpringStiff, "slow": animations.SpringSlow, "snappy": animations.SpringSnappy, "molasses": animations.SpringMolasses,
}

// commonEntrances and commonExits are the handful most interfaces want, each a pair for
// the other, in the order a person would try them. The rest of the 97 are still there.
var (
	commonEntrances = []string{"fadeIn", "fadeInUp", "fadeInDown", "fadeInLeft", "fadeInRight", "zoomIn", "slideInUp", "slideInDown", "bounceIn"}
	commonExits     = []string{"fadeOut", "fadeOutDown", "fadeOutUp", "fadeOutLeft", "fadeOutRight", "zoomOut", "slideOutDown", "slideOutUp", "bounceOut"}
)

// wholeNodeEases are the eases of what animates a whole node, or a change of state.
var wholeNodeEases = map[string]fluidui.Easing{"linear": fluidui.EaseLinear, "easeOut": fluidui.EaseOut, "easeInOut": fluidui.EaseInOut}

var motionEffects = []fluidui.TransitionEffect{fluidui.TransitionNone, fluidui.TransitionFade, fluidui.TransitionSlide, fluidui.TransitionScale, fluidui.TransitionBlur,
	fluidui.TransitionWipe, fluidui.TransitionIris, fluidui.TransitionDissolve, fluidui.TransitionPixelate, fluidui.TransitionRipple}

func sortedNames[V any](values map[string]V) []string { return sortedStringKeys(values) }

func effectNames() []string {
	names := make([]string, len(motionEffects))
	for i, effect := range motionEffects {
		names[i] = string(effect)
	}
	return names
}

func presetsThat(test func(animations.Preset) bool) []string {
	var names []string
	for _, name := range animations.PresetNames() {
		if preset, ok := animations.LookupPreset(name); ok && test(preset) {
			names = append(names, name)
		}
	}
	return names
}

// MotionCatalog is what a tool needs to write a node's motion without guessing.
func MotionCatalog() map[string]any {
	return map[string]any{
		"keys":            motionKeys,
		"phaseKeys":       phaseKeys,
		"properties":      sortedNames(motionProperties),
		"presets":         fluidui.AnimationPresetNames(),
		"entrances":       presetsThat(animations.Preset.Entrance),
		"exits":           presetsThat(animations.Preset.Exit),
		"commonEntrances": commonEntrances,
		"commonExits":     commonExits,
		"eases":           sortedNames(motionEases),
		"springs":         sortedNames(motionSprings),
		"effects":         effectNames(),
		"stateEases":      sortedNames(wholeNodeEases),
		"scene":           sceneCatalog(),
		"notes": []string{
			"Enter, exit, hover and the rest are about what is painted: layout does not move.",
			"enter and exit each hold a preset, or properties, with their own duration and delay in seconds.",
			"Timing comes from enter or exit first, then transition, then the preset's own.",
			"preset and exitPreset are older spellings of enter.preset and exit.preset.",
			"Reduced motion shows the end of each at once, and wails3 shot draws that end.",
			"exit and effect play when a visible binding hides the node.",
			"A state changes what a state binding says. Its style is what differs from the node's own.",
			"A custom shader is Go only: fluidui.TransitionShader.",
			"scene belongs to a pages node: how it moves between pages. Matching components on the two pages fly from one to the other; sceneKey pairs two by name, and links change the suggested pairs.",
		},
	}
}

// Motion decodes the node's "motion" key, with the older spellings of its presets moved
// to where they are now. It returns nil if there is none.
func (n *Node) Motion() (*NodeMotion, error) {
	raw, ok := n.Extra[MotionKey]
	if !ok {
		return nil, nil
	}
	var motion NodeMotion
	if err := json.Unmarshal(raw, &motion); err != nil {
		return nil, fmt.Errorf("motion must be an object of %s: %w", strings.Join(motionKeys, ", "), err)
	}
	if motion.Enter.Preset == "" {
		motion.Enter.Preset = motion.Preset
	}
	if motion.Exit.Preset == "" {
		motion.Exit.Preset = motion.ExitPreset
	}
	motion.Preset, motion.ExitPreset = "", ""
	return &motion, nil
}

// SetMotion writes the node's motion, and a motion with nothing left in it goes, so that
// a node with none says so. A key this version does not know stays as the file has it.
func (n *Node) SetMotion(motion *NodeMotion) error {
	data, err := json.Marshal(motion)
	if err != nil {
		return err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	var written map[string]json.RawMessage
	if raw, ok := n.Extra[MotionKey]; ok {
		if err := json.Unmarshal(raw, &written); err != nil {
			return err
		}
	}
	for key, value := range written {
		if !slices.Contains(motionKeys, key) {
			fields[key] = value
		}
	}
	if len(fields) == 0 {
		delete(n.Extra, MotionKey)
		return nil
	}
	data, err = orderedObject(fields, motionKeys)
	if err != nil {
		return err
	}
	if n.Extra == nil {
		n.Extra = map[string]json.RawMessage{}
	}
	n.Extra[MotionKey] = data
	return nil
}

// validateMotion reports what a running application would ignore or misread in a
// node's motion, in the order the keys are read.
func validateMotion(n *Node, children func(string) bool) []Issue {
	raw, ok := n.Extra[MotionKey]
	if !ok {
		return nil
	}
	var issues []Issue
	report := func(property, format string, args ...any) {
		issues = append(issues, Issue{NodeID: n.ID, Property: MotionKey + property, Message: fmt.Sprintf(format, args...)})
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		report("", "must be an object")
		return issues
	}
	for _, key := range sortedStringKeys(fields) {
		if !slices.Contains(motionKeys, key) {
			report("."+key, "unknown key%s", keyHint(key, motionKeys))
		}
	}
	shapely := true
	for _, phase := range []string{"enter", "exit"} {
		var keys map[string]json.RawMessage
		if json.Unmarshal(fields[phase], &keys) != nil {
			continue // (not an object, which decoding says)
		}
		for _, key := range sortedStringKeys(keys) {
			problem := phaseFieldProblem(key, keys[key])
			if problem == "" {
				continue // (a property that is not known is reported below, with the rest)
			}
			shapely = false
			if _, known := motionProperties[key]; known || slices.Contains(phaseKeys, key) {
				report("."+phase+"."+key, "%s", problem)
			} else {
				report("."+phase+"."+key, "unknown key%s", keyHint(key, append(slices.Clone(phaseKeys), sortedNames(motionProperties)...)))
			}
		}
	}
	if !shapely {
		return issues
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	var motion NodeMotion
	if err := decoder.Decode(&motion); err != nil {
		report("", "%s", motionDecodeProblem(err))
		return issues
	}
	checkProps := func(key string, props MotionProps, extra ...string) {
		for _, name := range sortedStringKeys(props) {
			if _, known := motionProperties[name]; !known {
				report("."+key+"."+name, "unknown property%s", keyHint(name, append(extra, sortedNames(motionProperties)...)))
				continue
			}
			value := props[name]
			if name == "opacity" && (value < 0 || value > 1) || math.IsInf(value, 0) || math.IsNaN(value) {
				report("."+key+"."+name, "must be from 0 to 1, not %v", value)
			}
		}
	}
	checkPreset := func(key, name string) {
		if _, known := animations.LookupPreset(name); !known {
			report("."+key, "no preset %q%s", name, presetHint(name))
		}
	}
	// checkPhase takes the older key as well, which says the same as phase.preset.
	checkPhase := func(key string, phase MotionPhase, olderKey, older string) {
		if older != "" {
			checkPreset(olderKey, older)
			if phase.Preset != "" {
				report("."+key+".preset", "%s already says how it %s: use one or the other, and %s.preset is the one to keep", olderKey, phaseVerbs[key], key)
			} else if len(phase.Props) > 0 {
				report("."+key, "%s already says how it %s: use one or the other", olderKey, phaseVerbs[key])
			}
		}
		if phase.Preset != "" {
			checkPreset(key+".preset", phase.Preset)
			if len(phase.Props) > 0 {
				report("."+key, "a preset already says how it %s: use it or properties, not both", phaseVerbs[key])
			}
		}
		timed := phase.Moves() || older != ""
		for _, time := range []struct {
			name  string
			value float64
		}{{"duration", phase.Duration}, {"delay", phase.Delay}} {
			switch {
			case time.value < 0 || time.value > 60:
				report("."+key+"."+time.name, "must be from 0 to 60 seconds, not %v", time.value)
			case time.value != 0 && !timed:
				report("."+key+"."+time.name, "has nothing to time: add a preset to %s, such as %s", key, phaseExamples[key])
			}
		}
		if motion.Transition != nil && motion.Transition.Spring != "" && len(phase.Props) > 0 && phase.Duration != 0 {
			report("."+key+".duration", "transition.spring has its own timing, so this takes no duration")
		}
	}
	checkPhase("enter", motion.Enter, "preset", motion.Preset)
	checkPhase("exit", motion.Exit, "exitPreset", motion.ExitPreset)
	checkProps("enter", motion.Enter.Props, phaseKeys...)
	checkProps("exit", motion.Exit.Props, phaseKeys...)
	checkProps("hover", motion.Hover)
	checkProps("tap", motion.Tap)
	checkProps("focus", motion.Focus)
	if motion.Effect != "" {
		switch {
		case motion.Effect == string(fluidui.TransitionCustom):
			report(".effect", "a custom shader is only available from Go, in fluidui.TransitionShader; use one of %s", strings.Join(effectNames(), ", "))
		case !slices.Contains(effectNames(), motion.Effect):
			report(".effect", "no effect %q%s", motion.Effect, keyHint(motion.Effect, effectNames()))
		case motion.Exit.Moves() || motion.ExitPreset != "":
			report(".effect", "an effect says how it hides and shows, so it has no use for exit")
		}
	}
	whole := motion.Effect != "" || len(motion.States) > 0
	if t := motion.Transition; t != nil {
		switch {
		case t.Duration < 0 || t.Duration > 60:
			report(".transition.duration", "must be from 0 to 60 seconds, not %v", t.Duration)
		case t.Delay < 0 || t.Delay > 60:
			report(".transition.delay", "must be from 0 to 60 seconds, not %v", t.Delay)
		case t.Repeat < -1:
			report(".transition.repeat", "must be -1 to repeat for ever, or a count, not %d", t.Repeat)
		}
		if t.Ease != "" {
			if _, known := motionEases[t.Ease]; !known {
				report(".transition.ease", "no ease %q%s", t.Ease, keyHint(t.Ease, sortedNames(motionEases)))
			} else if _, simple := wholeNodeEases[t.Ease]; whole && !simple {
				report(".transition.ease", "an effect or a state moves with %s, or a spring", strings.Join(sortedNames(wholeNodeEases), ", "))
			}
		}
		if _, known := motionSprings[t.Spring]; t.Spring != "" && !known {
			report(".transition.spring", "no spring %q%s", t.Spring, keyHint(t.Spring, sortedNames(motionSprings)))
		}
		if t.Spring != "" && (t.Ease != "" || t.Duration != 0) {
			report(".transition.spring", "a spring has its own timing, so it takes no duration or ease")
		}
	}
	if len(motion.States) == 0 {
		if motion.State != "" {
			report(".state", "there are no states to start in")
		}
	} else {
		if _, known := motion.States[motion.State]; !known {
			report(".state", "must say which state it starts in, one of %s", strings.Join(sortedStringKeys(motion.States), ", "))
		}
		for _, name := range sortedStringKeys(motion.States) {
			state := motion.States[name]
			if name == "" {
				report(".states", "a state needs a name")
			}
			for _, key := range sortedStringKeys(state.Style) {
				if message := styleProblem(n.Type, key, state.Style[key]); message != "" {
					report(".states."+name+".style."+key, "%s", message)
				}
			}
			for _, id := range sortedStringKeys(state.Parts) {
				if !children(id) {
					report(".states."+name+".parts."+id, "no node %q inside %q", id, n.ID)
				}
				for _, key := range sortedStringKeys(state.Parts[id].Style) {
					if message := styleProblem("", key, state.Parts[id].Style[key]); message != "" {
						report(".states."+name+".parts."+id+".style."+key, "%s", message)
					}
				}
			}
		}
	}
	validateScene(n, &motion, children, report)
	if bindings, err := n.Bindings(); err == nil {
		if _, bound := bindings["state"]; bound && len(motion.States) == 0 {
			issues = append(issues, Issue{NodeID: n.ID, Property: "state", Message: "a state binding needs motion.states to choose from"})
		}
	}
	return issues
}

var (
	phaseVerbs    = map[string]string{"enter": "enters", "exit": "leaves"}
	phaseExamples = map[string]string{"enter": "fadeIn", "exit": "fadeOut"}
)

// presetHint is the way out of a preset that does not exist: what was probably meant,
// or where to find them, as all 97 would bury what is wrong.
func presetHint(name string) string {
	if hint := hints.DidYouMean(name, fluidui.AnimationPresetNames()); hint != "" {
		return hint
	}
	return "; wails3 edit list prints every preset under motion, such as fadeIn or fadeOut"
}

func keyHint(key string, valid []string) string {
	if hint := hints.DidYouMean(key, valid); hint != "" {
		return hint
	}
	return "; use one of " + strings.Join(valid, ", ")
}

func motionDecodeProblem(err error) string {
	if typed, ok := err.(*json.UnmarshalTypeError); ok {
		return fmt.Sprintf("%s must be a %s, not a %s", typed.Field, typed.Type, typed.Value)
	}
	return err.Error()
}

// props turns names into what the toolkit animates. Unset names stay at rest.
func (p MotionProps) props() animations.Props {
	props := animations.NewProps()
	for _, name := range sortedStringKeys(p) {
		if set := motionProperties[name]; set != nil {
			props = set(props, p[name])
		}
	}
	return props
}

// transition is the node's timing for what animates its presentation. Unset, it is the
// time a control takes to respond.
func (m *NodeMotion) transition() animations.Transition {
	t := m.Transition
	if t == nil {
		return animations.TweenTransition(.3, animations.EaseOut)
	}
	if spring := motionSprings[t.Spring]; spring != nil {
		return animations.SpringTransition(spring())
	}
	duration, ease := t.Duration, motionEases[t.Ease]
	if duration == 0 {
		duration = .3
	}
	if ease == nil {
		ease = animations.EaseOut
	}
	tween := animations.TweenTransition(duration, ease)
	tween.Delay, tween.Repeat = t.Delay, t.Repeat
	return tween
}

// wholeTiming is the node's timing for what animates all of it, or a change of state.
func (m *NodeMotion) wholeTiming() fluidui.Transition {
	t := m.Transition
	if t == nil {
		return fluidui.Transition{Duration: .3, Easing: fluidui.EaseInOut}
	}
	if spring := motionSprings[t.Spring]; spring != nil {
		value := spring()
		return fluidui.Transition{Spring: &value}
	}
	timing := fluidui.Transition{Duration: t.Duration, Easing: wholeNodeEases[t.Ease]}
	if timing.Duration == 0 {
		timing.Duration = .3
	}
	if t.Ease == "" {
		timing.Easing = fluidui.EaseInOut
	}
	return timing
}

// firstSet is the first time that says something: a phase's, and then the node's.
func firstSet(times ...float64) float64 {
	for _, time := range times {
		if time != 0 {
			return time
		}
	}
	return 0
}

// presetOptions gives a preset the timing of the node, and leaves its own where the
// node says nothing.
func (m *NodeMotion) presetOptions() fluidui.AnimationPresetOptions {
	var options fluidui.AnimationPresetOptions
	if t := m.Transition; t != nil {
		options.Duration, options.Delay, options.Repeat = t.Duration, t.Delay, t.Repeat
		if ease := motionEases[t.Ease]; ease != nil {
			options.Easing = ease
		}
	}
	return options
}

// enterOptions and exitOptions are a preset's timing for each phase. An exit does not
// wait or repeat unless it says so itself: one that repeated would never end.
func (m *NodeMotion) enterOptions() fluidui.AnimationPresetOptions {
	options := m.presetOptions()
	options.Duration, options.Delay = firstSet(m.Enter.Duration, options.Duration), firstSet(m.Enter.Delay, options.Delay)
	return options
}

func (m *NodeMotion) exitOptions() fluidui.AnimationPresetOptions {
	options := m.presetOptions()
	options.Duration, options.Delay, options.Repeat = firstSet(m.Exit.Duration, options.Duration), m.Exit.Delay, 0
	return options
}

// exitTransition is the timing of an exit made of properties, or zero for the toolkit's
// own, which is the node's transition.
func (m *NodeMotion) exitTransition() animations.Transition {
	if m.Exit.Duration == 0 && m.Exit.Delay == 0 {
		return animations.Transition{}
	}
	timing := m.transition()
	timing.Duration, timing.Delay, timing.Repeat = firstSet(m.Exit.Duration, timing.Duration), m.Exit.Delay, 0
	return timing
}

// Spec is the toolkit's motion for what the node asks for, or nil if it asks for none.
func (m *NodeMotion) Spec() *fluidui.MotionSpec {
	if !m.Enter.Moves() && !m.Exit.Moves() && len(m.Hover)+len(m.Tap)+len(m.Focus) == 0 {
		return nil
	}
	spec := &fluidui.MotionSpec{Animate: animations.NewProps(), Transition: m.transition()}
	if m.Enter.Preset != "" {
		if preset, ok := fluidui.AnimationPresetWith(m.Enter.Preset, m.enterOptions()); ok {
			spec = preset
		}
	} else if len(m.Enter.Props) > 0 {
		spec.Initial = m.Enter.Props.props()
		// (Delay adds to the transition's, and only the entrance should wait)
		spec.Transition.Duration = firstSet(m.Enter.Duration, spec.Transition.Duration)
		spec.Delay, spec.Transition.Delay = firstSet(m.Enter.Delay, spec.Transition.Delay), 0
	}
	spec.Exit, spec.WhileHover, spec.WhileTap, spec.WhileFocus = m.Exit.Props.props(), m.Hover.props(), m.Tap.props(), m.Focus.props()
	spec.ExitTransition = m.exitTransition()
	if m.Exit.Preset != "" {
		if withExit := spec.ExitPreset(m.Exit.Preset, m.exitOptions()); withExit != nil {
			spec = withExit
		}
	}
	return spec
}

// MotionStep is one thing that plays by itself, and how long it takes.
type MotionStep struct {
	Spec    *fluidui.MotionSpec
	Seconds float64
}

// Walkthrough is the node's entrance and then its exit, each by itself and once, for a
// person to see what they chose. An exit is otherwise played by a visible binding, which
// a tool showing the design does not run. Each step stops where it ends, which for an
// exit is out of sight, so whatever plays them has to put the widget back.
func (m *NodeMotion) Walkthrough() []MotionStep {
	spec := m.Spec()
	if spec == nil {
		return nil
	}
	seconds := func(step *fluidui.MotionSpec) float64 {
		animation := animations.Tween(step.Initial, step.Animate, step.Transition)
		if len(step.Keyframes) > 0 {
			animation = animations.KeyframeAnimation(step.Transition, step.Keyframes...)
		}
		return step.Delay + animation.Duration()
	}
	var steps []MotionStep
	if m.Enter.Moves() {
		step := &fluidui.MotionSpec{Initial: spec.Initial, Animate: spec.Animate, Keyframes: spec.Keyframes, Transition: spec.Transition, Delay: spec.Delay}
		step.Transition.Repeat = 0
		steps = append(steps, MotionStep{step, seconds(step)})
	}
	if m.Exit.Moves() {
		timing := spec.ExitTransition
		if timing.IsZero() { // (as the toolkit does for an exit)
			timing = spec.Transition
			timing.Delay, timing.Repeat = 0, 0
		}
		step := &fluidui.MotionSpec{Initial: animations.NewProps().WithOpacity(1), Animate: spec.Exit, Keyframes: spec.ExitKeyframes, Transition: timing}
		steps = append(steps, MotionStep{step, seconds(step)})
	}
	return steps
}

// applyMotion gives a widget its motion. The canvas shows a node at rest.
func (b *widgetCompiler) applyMotion(n *Node, w *fluidui.Widget) {
	if b.design {
		return
	}
	motion, err := n.Motion()
	if err != nil {
		b.issueOn(n, MotionKey, err.Error())
		return
	}
	if motion == nil {
		return
	}
	if w.Motion = motion.Spec(); motion.Effect != "" && slices.Contains(effectNames(), motion.Effect) {
		w.ComponentTransition = &fluidui.ComponentTransitionSpec{Effect: fluidui.TransitionEffect(motion.Effect), Timing: motion.wholeTiming()}
	}
}

// NodeMorphStates compiles a node's states, so that each is the node with other styles,
// and a state changes exactly what the same style would in the file. It reports false
// for a node with no states.
func NodeMorphStates(n *Node, options RenderOptions) (fluidui.MorphStates, bool, error) {
	motion, err := n.Motion()
	if err != nil || motion == nil || len(motion.States) == 0 {
		return fluidui.MorphStates{}, false, err
	}
	states := fluidui.MorphStates{Initial: motion.State, Timing: motion.wholeTiming(), States: map[string]func(*fluidui.ComponentMorph){}}
	for _, name := range sortedStringKeys(motion.States) {
		state := motion.States[name]
		if len(state.Style) == 0 && len(state.Parts) == 0 {
			states.States[name] = nil
			continue
		}
		look, err := stateWidgets(n, state, options)
		if err != nil {
			return fluidui.MorphStates{}, false, fmt.Errorf("state %q: %w", name, err)
		}
		states.States[name] = func(target *fluidui.ComponentMorph) {
			for i := range target.Parts {
				part := &target.Parts[i]
				w := look[part.ID]
				if w == nil {
					continue
				}
				part.Surface, part.Opacity = w.Surface, w.Opacity
				if w.Flex != nil {
					style := *w.Flex
					part.Flex = &style
				}
			}
		}
	}
	return states, true, nil
}

// stateWidgets compiles a copy of the node with a state's styles laid over it, on its
// own, so that nothing of it reaches the window.
func stateWidgets(n *Node, state MotionState, options RenderOptions) (map[string]*fluidui.Widget, error) {
	data, err := json.Marshal(n)
	if err != nil {
		return nil, err
	}
	var copied Node
	if err := json.Unmarshal(data, &copied); err != nil {
		return nil, err
	}
	overlay := func(node *Node, style map[string]string) {
		for key, value := range style {
			if node.Style == nil {
				node.Style = map[string]string{}
			}
			node.Style[key] = value
		}
	}
	overlay(&copied, state.Style)
	copied.Walk(func(node *Node) bool {
		if part, ok := state.Parts[node.ID]; ok {
			overlay(node, part.Style)
		}
		return true
	})
	options.UI, options.Forms, options.DatabaseForms, options.ColorPickers, options.OnColorChange = nil, nil, nil, nil, nil
	b := widgetCompiler{options: options, seen: make(map[string]bool), databaseForms: NewDatabaseForms()}
	if _, err := b.node(&copied, ""); err != nil {
		return nil, err
	}
	widgets := make(map[string]*fluidui.Widget, len(b.widgets))
	for _, w := range b.widgets {
		widgets[w.ID] = w
	}
	return widgets, nil
}

// ejected writes a node's motion as the Go a person would write, so a view leaves as it
// arrived. Its states need Go that says what changes, which is theirs to write.
func (e *ejector) motion(n *Node, code string) string {
	motion, err := n.Motion()
	if err != nil || motion == nil {
		return code
	}
	if len(motion.States) > 0 {
		names := sortedStringKeys(motion.States)
		code = e.todo(n, "had the morph states "+strings.Join(names, ", ")+": see fluidui.MorphStates and BindMorphState", code)
	}
	if motion.Effect != "" {
		code += fmt.Sprintf(".WithComponentTransition(fluidui.ComponentTransitionSpec{Effect: fluidui.TransitionEffect(%q), Timing: %s})", motion.Effect, goTiming(motion.wholeTiming()))
	}
	if motion.Spec() == nil {
		return code
	}
	if motion.Enter.Preset != "" && !motion.Exit.Moves() && len(motion.Hover)+len(motion.Tap)+len(motion.Focus) == 0 {
		return code + ".WithAnimationPreset(" + strconv.Quote(motion.Enter.Preset) + goPresetOptions(motion.enterOptions()) + ")"
	}
	e.imports["github.com/wailsapp/wails/v3/pkg/fluidui/animations"] = true
	var fields []string
	add := func(field string, props MotionProps) {
		if len(props) > 0 {
			fields = append(fields, field+": "+goProps(props))
		}
	}
	if motion.Enter.Preset != "" {
		code = e.todo(n, "entered with the preset "+motion.Enter.Preset+" as well as what follows: see fluidui.AnimationPresetWith", code)
	}
	add("Initial", motion.Enter.Props)
	fields = append(fields, "Animate: animations.NewProps()")
	add("Exit", motion.Exit.Props)
	add("WhileHover", motion.Hover)
	add("WhileTap", motion.Tap)
	add("WhileFocus", motion.Focus)
	fields = append(fields, "Transition: "+goAnimationTiming(motion))
	if delay := firstSet(motion.Enter.Delay, motion.transition().Delay); delay != 0 && len(motion.Enter.Props) > 0 {
		fields = append(fields, "Delay: "+strconv.FormatFloat(delay, 'g', -1, 64))
	}
	if timing := motion.exitTransition(); !timing.IsZero() && motion.Exit.Preset == "" {
		if t := motion.Transition; t != nil && t.Spring != "" {
			fields = append(fields, fmt.Sprintf("ExitTransition: animations.Transition{Type: animations.SpringType, Spring: animations.%s(), Delay: %g}", goSprings[t.Spring], timing.Delay))
		} else {
			fields = append(fields, fmt.Sprintf("ExitTransition: animations.Transition{Type: animations.TweenType, Duration: %g, Delay: %g, Easing: %s}", timing.Duration, timing.Delay, goEaseName(motion)))
		}
	}
	spec := "&fluidui.MotionSpec{" + strings.Join(fields, ", ") + "}"
	if motion.Exit.Preset != "" {
		options := "fluidui.AnimationPresetOptions{}"
		if text := goPresetOptions(motion.exitOptions()); text != "" {
			options = strings.TrimPrefix(text, ", ")
		}
		spec = "(" + spec + ").ExitPreset(" + strconv.Quote(motion.Exit.Preset) + ", " + options + ")"
	}
	return code + ".WithMotion(" + spec + ")"
}

var goMotionMethods = map[string]string{
	"opacity": "WithOpacity", "x": "WithX", "y": "WithY", "xPercent": "WithXPercent", "yPercent": "WithYPercent",
	"scale": "WithScale", "scaleX": "WithScaleX", "scaleY": "WithScaleY", "rotate": "WithRotate", "blur": "WithBlur",
	"brightness": "WithBrightness", "saturation": "WithSaturation", "contrast": "WithContrast", "grayscale": "WithGrayscale", "sepia": "WithSepia",
}

func goProps(props MotionProps) string {
	code := "animations.NewProps()"
	names := sortedStringKeys(props)
	sort.Strings(names)
	for _, name := range names {
		code += "." + goMotionMethods[name] + "(" + strconv.FormatFloat(props[name], 'g', -1, 64) + ")"
	}
	return code
}

var goEases = map[string]string{"linear": "animations.Linear", "easeIn": "animations.EaseIn", "easeOut": "animations.EaseOut", "easeInOut": "animations.EaseInOut",
	"sineOut": "animations.SineOut", "sineInOut": "animations.SineInOut", "cubicOut": "animations.CubicOut", "cubicInOut": "animations.CubicInOut",
	"expoOut": "animations.ExpoOut", "circOut": "animations.CircOut", "backOut": "animations.BackOut(animations.BackOvershoot)",
	"elasticOut": "animations.ElasticOut(animations.ElasticAmplitude, animations.ElasticPeriod)", "bounceOut": "animations.BounceOut"}

var goSprings = map[string]string{"default": "SpringDefault", "gentle": "SpringGentle", "wobbly": "SpringWobbly", "stiff": "SpringStiff",
	"slow": "SpringSlow", "snappy": "SpringSnappy", "molasses": "SpringMolasses"}

func goAnimationTiming(m *NodeMotion) string {
	t := m.Transition
	if t != nil && t.Spring != "" {
		return "animations.SpringTransition(animations." + goSprings[t.Spring] + "())"
	}
	duration := .3
	if t != nil && t.Duration != 0 {
		duration = t.Duration
	}
	if len(m.Enter.Props) > 0 {
		duration = firstSet(m.Enter.Duration, duration)
	}
	return fmt.Sprintf("animations.TweenTransition(%g, %s)", duration, goEaseName(m))
}

func goEaseName(m *NodeMotion) string {
	if t := m.Transition; t != nil && t.Ease != "" {
		return goEases[t.Ease]
	}
	return "animations.EaseOut"
}

func goPresetOptions(o fluidui.AnimationPresetOptions) string {
	if o.Duration == 0 && o.Delay == 0 && o.Repeat == 0 {
		return ""
	}
	return fmt.Sprintf(", fluidui.AnimationPresetOptions{Duration: %g, Delay: %g, Repeat: %d}", o.Duration, o.Delay, o.Repeat)
}

func goTiming(t fluidui.Transition) string {
	easing := map[fluidui.Easing]string{fluidui.EaseLinear: "fluidui.EaseLinear", fluidui.EaseOut: "fluidui.EaseOut", fluidui.EaseInOut: "fluidui.EaseInOut"}[t.Easing]
	return fmt.Sprintf("fluidui.Transition{Duration: %g, Easing: %s}", t.Duration, easing)
}
