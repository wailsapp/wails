package constructor

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/animations"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// motionNone is the choice of nothing, which cannot be a name in the catalogue: "default"
// is a spring. motionWritten is a phase made of properties, which only a file can say.
const (
	motionNone    = "(none)"
	motionWritten = "(properties)"
)

// motionFirstHeading is over Enter and Exit, as "Hover, press and effect" is over the rest.
const motionFirstHeading = "Enter and exit"

// motionPlayPause is how long the entrance holds before the exit, so that each can be seen.
const motionPlayPause = 350 * time.Millisecond

// motionWidgets is the Motion section: how a node comes into view and leaves, and then
// what most nodes want of the rest of the "motion" key. What it does not show, such as
// states, stays as written. A custom shader is program source, which belongs in Go.
func (e *Editor) motionWidgets(parent string, node *viewdoc.Node, width float64, y *float64) []*fluidui.Widget {
	const id = "inspector:motion"
	*y += 8
	motion, err := node.Motion()
	if err != nil {
		var defs []*fluidui.Widget
		e.addBindingError(&defs, parent, id+":problem", err.Error(), width, y)
		return defs
	}
	if motion == nil {
		motion = &viewdoc.NodeMotion{}
	}
	nodeID := node.ID
	var defs []*fluidui.Widget
	if node.Type == viewdoc.PagesType {
		defs = append(defs, e.sceneWidgets(parent, node, motion, width, y)...)
		*y += 8
	} else if pages, page := e.scenePage(nodeID); pages != nil && page != nil && page != node {
		defs = append(defs, e.componentSceneWidgets(parent, node, pages, page, motion, width, y)...)
		*y += 8
	} else if pages != nil && page == node {
		defs = append(defs, e.pageSceneWidgets(parent, pages, width, y)...)
	}
	defs = append(defs, e.motionHeading(parent, id, nodeID, motion, width, y)...)
	catalog := viewdoc.MotionCatalog()
	timing := viewdoc.MotionTiming{}
	if motion.Transition != nil {
		timing = *motion.Transition
	}
	choice := func(key, label, value, tip, list string, apply func(*viewdoc.NodeMotion, string)) {
		defs = append(defs, e.motionChoice(parent, nodeID, id+":"+key, label, value, tip, motionNames(catalog[list].([]string)), width, y, apply)...)
	}
	number := func(key, label, value, suffix, tip string, apply func(*viewdoc.NodeMotion, float64)) {
		defs = append(defs, e.motionNumber(parent, nodeID, id+":"+key, label, value, suffix, tip, width, y, apply)...)
	}
	// A phase's fields, with what they come to if left empty as their placeholders.
	var shownDuration, shownDelay [2]string
	if spec := motion.Spec(); spec != nil {
		shownDuration[0], shownDelay[0] = trimNumber(spec.Transition.Duration), trimNumber(spec.Transition.Delay+spec.Delay)
		exit := spec.ExitTransition
		if exit.IsZero() {
			exit = spec.Transition
		}
		shownDuration[1] = trimNumber(exit.Duration)
	}
	shownDelay[1] = "0"
	if shownDelay[0] == "" {
		shownDelay[0] = "0"
	}
	phase := func(index int, key, label, tip string, common, all []string, shown viewdoc.MotionPhase, of func(*viewdoc.NodeMotion) *viewdoc.MotionPhase) {
		value := shown.Preset
		options := presetOptions(common, all)
		if value == "" && len(shown.Props) > 0 {
			value = motionWritten
			options = append(options, fluidui.SelectOption{Value: motionWritten, Label: "Custom, from the file"})
		}
		defs = append(defs, e.motionChoice(parent, nodeID, id+":"+key, label, value, tip, options, width, y, func(m *viewdoc.NodeMotion, name string) {
			choosePhase(of(m), name)
		})...)
		if shown.Moves() {
			defs = append(defs, e.motionPhaseTimes(parent, nodeID, id+":"+key, shown, shownDuration[index], shownDelay[index], width, y, of)...)
		}
	}
	entering := func(m *viewdoc.NodeMotion) *viewdoc.MotionPhase { return &m.Enter }
	leaving := func(m *viewdoc.NodeMotion) *viewdoc.MotionPhase { return &m.Exit }
	phase(0, "enter", "Enter", "Plays as it first shows, and as a visible binding shows it", catalog["commonEntrances"].([]string), catalog["entrances"].([]string), motion.Enter, entering)
	phase(1, "exit", "Exit", "Plays as a visible binding hides it", catalog["commonExits"].([]string), catalog["exits"].([]string), motion.Exit, leaving)
	defs = append(defs, &fluidui.Widget{ID: id + ":more", Parent: parent, Kind: fluidui.TextKind, Text: "Hover, press and effect", Size: 11, Weight: 600, Flex: absolute(0, *y+4, width, 18)})
	*y += 30
	choice("effect", "Effect", motion.Effect, "Works on the pixels of the whole node as a visible binding shows or hides it", "effects", func(m *viewdoc.NodeMotion, v string) { m.Effect = v })
	number("hover", "Scale on hover", motionScale(motion.Hover), "", "1 is its own size", func(m *viewdoc.NodeMotion, v float64) { m.Hover = withScale(m.Hover, v) })
	number("tap", "Scale when pressed", motionScale(motion.Tap), "", "1 is its own size", func(m *viewdoc.NodeMotion, v float64) { m.Tap = withScale(m.Tap, v) })
	number("duration", "Duration", trimNumber(timing.Duration), "s", "In seconds, for hover, press, an effect and a state, and for Enter or Exit if they do not say", func(m *viewdoc.NodeMotion, v float64) { motionTiming(m).Duration = v })
	choice("ease", "Ease", timing.Ease, "A spring, if there is one, takes the place of this", "eases", func(m *viewdoc.NodeMotion, v string) { motionTiming(m).Ease = v })
	choice("spring", "Spring", timing.Spring, "Timed by physics, not a duration", "springs", func(m *viewdoc.NodeMotion, v string) { motionTiming(m).Spring = v })
	for i, issue := range e.Issues {
		if issue.NodeID == node.ID && strings.HasPrefix(issue.Property, viewdoc.MotionKey) {
			e.addBindingError(&defs, parent, fmt.Sprintf("%s:issue:%d", id, i), issue.Message, width, y)
		}
	}
	return defs
}

// motionHeading names the first part and holds Play, which changes nothing in the document.
// The tab above it already says Motion.
func (e *Editor) motionHeading(parent, id, nodeID string, motion *viewdoc.NodeMotion, width float64, y *float64) []*fluidui.Widget {
	row := &fluidui.Widget{ID: id + ":heading:row", Parent: parent, Kind: fluidui.FlexKind, Flex: absolute(0, *y, width, 26)}
	row.Flex.Direction, row.Flex.AlignItems = fluidui.Row, fluidui.AlignCenter
	*y += 34
	return []*fluidui.Widget{row,
		{ID: id + ":heading", Parent: row.ID, Kind: fluidui.TextKind, Text: motionFirstHeading, Size: 13, Weight: 600, Flex: &fluidui.FlexStyle{Grow: 1, Height: fluidui.Px(20)}},
		{ID: id + ":replay", Parent: row.ID, Kind: fluidui.ButtonKind, Text: "Play", Icons: fluidui.IconSlots{Leading: lucide.Play}, Variant: fluidui.Outline, Tooltip: "See how it enters and leaves, here on the canvas",
			Disabled: len(motion.Walkthrough()) == 0, Flex: &fluidui.FlexStyle{Width: fluidui.Px(72), Height: fluidui.Px(26), NoShrink: true}, OnEvent: clicked(func() { e.playMotion(nodeID) })},
	}
}

// motionPhaseTimes is a phase's duration and delay, side by side.
func (e *Editor) motionPhaseTimes(parent, nodeID, id string, phase viewdoc.MotionPhase, duration, delay string, width float64, y *float64, of func(*viewdoc.NodeMotion) *viewdoc.MotionPhase) []*fluidui.Widget {
	row := &fluidui.Widget{ID: id + ":times", Parent: parent, Kind: fluidui.FlexKind, Flex: absolute(0, *y, width, 53)}
	row.Flex.Direction, row.Flex.Gap = fluidui.Row, 8
	defs := []*fluidui.Widget{row}
	column := func(key, label, value, placeholder string, apply func(*viewdoc.NodeMotion, float64)) {
		cell := &fluidui.Widget{ID: id + ":" + key + ":cell", Parent: row.ID, Kind: fluidui.FlexKind, Flex: &fluidui.FlexStyle{Direction: fluidui.Column, Gap: 3, Grow: 1, Basis: fluidui.Px(0), Height: fluidui.Px(53)}}
		text := &fluidui.Widget{ID: id + ":" + key + ":label", Parent: cell.ID, Kind: fluidui.TextKind, Text: label, Size: 11, Weight: 500, Flex: &fluidui.FlexStyle{Height: fluidui.Px(18)}}
		e.motionField(cell.ID, nodeID, id+":"+key, label, value, placeholder, "s", "In seconds", &fluidui.FlexStyle{Height: fluidui.Px(32)}, apply)
		defs = append(defs, cell, text)
	}
	column("duration", "Duration", trimNumber(phase.Duration), duration, func(m *viewdoc.NodeMotion, v float64) { of(m).Duration = v })
	column("delay", "Delay", trimNumber(phase.Delay), delay, func(m *viewdoc.NodeMotion, v float64) { of(m).Delay = v })
	*y += 61
	return defs
}

// choosePhase takes a choice of preset. None clears the phase, as its times would have
// nothing left to time, and a preset takes the place of any properties.
func choosePhase(phase *viewdoc.MotionPhase, name string) {
	switch name {
	case "":
		*phase = viewdoc.MotionPhase{}
	case motionWritten:
	default:
		phase.Preset, phase.Props = name, nil
	}
}

// presetLabel says a preset's name as words: fadeInUp is "Fade in up".
func presetLabel(name string) string {
	var label strings.Builder
	for i, letter := range name {
		switch {
		case i == 0:
			label.WriteRune(unicode.ToUpper(letter))
		case unicode.IsUpper(letter):
			label.WriteByte(' ')
			label.WriteRune(unicode.ToLower(letter))
		default:
			label.WriteRune(letter)
		}
	}
	return label.String()
}

// presetOptions puts the usual choices first, and the rest under them for whoever wants
// more. A name can only be in the list once.
func presetOptions(common, all []string) []fluidui.SelectOption {
	options := []fluidui.SelectOption{{Value: motionNone, Label: "None"}, {Kind: fluidui.MenuSeparator}, {Kind: fluidui.MenuLabel, Label: "Common"}}
	for _, name := range common {
		options = append(options, fluidui.SelectOption{Value: name, Label: presetLabel(name)})
	}
	options = append(options, fluidui.SelectOption{Kind: fluidui.MenuSeparator}, fluidui.SelectOption{Kind: fluidui.MenuLabel, Label: "More"})
	for _, name := range all {
		if !slices.Contains(common, name) {
			options = append(options, fluidui.SelectOption{Value: name, Label: presetLabel(name)})
		}
	}
	return options
}

func motionNames(names []string) []fluidui.SelectOption {
	options := []fluidui.SelectOption{{Value: motionNone, Label: "None"}}
	for _, name := range names {
		options = append(options, fluidui.SelectOption{Value: name, Label: name})
	}
	return options
}

// motionPlaying is a Play in progress: what is left of it, and when the next part starts.
type motionPlaying struct {
	widget string
	steps  []viewdoc.MotionStep
	next   time.Time
	// rest is what the widget goes back to. On the canvas it is nothing, as a design
	// stays still, and in Preview it is the node's motion with no entrance to play.
	rest *fluidui.MotionSpec
}

// playMotion shows a node's entrance and exit where it is, and puts it back. The design
// has no part in it: this works on the widget, which the next rebuild replaces anyway.
func (e *Editor) playMotion(nodeID string) {
	e.tour.mark("played")
	node := e.Document.Node(nodeID)
	if node == nil {
		return
	}
	motion, err := node.Motion()
	if err != nil || motion == nil {
		e.report(err)
		return
	}
	steps := motion.Walkthrough()
	if len(steps) == 0 {
		return
	}
	if e.UI.ReducedMotion {
		e.Status = "Nothing plays while the system asks for reduced motion"
		return
	}
	e.motionPlay = &motionPlaying{widget: viewdoc.WidgetID(nodeID), steps: steps}
	if e.Preview {
		rest := *motion.Spec()
		rest.Initial, rest.Keyframes = animations.Props{}, nil
		e.motionPlay.rest = &rest
	}
	e.advanceMotionPlay(time.Now())
}

// advanceMotionPlay starts the next part when it is time, and reports whether it did.
func (e *Editor) advanceMotionPlay(now time.Time) bool {
	play := e.motionPlay
	if play == nil || now.Before(play.next) {
		return false
	}
	if len(play.steps) == 0 {
		e.motionPlay = nil
		if play.rest != nil {
			e.reportBuild(e.UI.Animate(play.widget, play.rest))
		} else if w, ok := e.UI.Lookup(play.widget); ok {
			w.Motion = nil
		}
		return true
	}
	step := play.steps[0]
	play.steps = play.steps[1:]
	seconds := time.Duration(step.Seconds * float64(time.Second))
	if len(play.steps) > 0 {
		seconds += motionPlayPause
	}
	play.next = now.Add(seconds)
	if err := e.UI.Animate(play.widget, step.Spec); err != nil {
		e.motionPlay = nil
		e.reportBuild(err)
	}
	return true
}

func motionScale(props viewdoc.MotionProps) string {
	if value, ok := props["scale"]; ok {
		return trimNumber(value)
	}
	return ""
}

func trimNumber(value float64) string {
	if value == 0 {
		return ""
	}
	return strconv.FormatFloat(value, 'f', -1, 64)
}

// withScale sets one property, and leaves the others written by hand. Zero takes it out.
func withScale(props viewdoc.MotionProps, value float64) viewdoc.MotionProps {
	props = maps.Clone(props)
	if value == 0 {
		delete(props, "scale")
		return props
	}
	if props == nil {
		props = viewdoc.MotionProps{}
	}
	props["scale"] = value
	return props
}

func motionTiming(m *viewdoc.NodeMotion) *viewdoc.MotionTiming {
	if m.Transition == nil {
		m.Transition = &viewdoc.MotionTiming{}
	}
	return m.Transition
}

func (e *Editor) motionChoice(parent, nodeID, id, label, value, tip string, options []fluidui.SelectOption, width float64, y *float64, apply func(*viewdoc.NodeMotion, string)) []*fluidui.Widget {
	if value != "" && !slices.ContainsFunc(options, func(option fluidui.SelectOption) bool { return option.Value == value }) {
		// A file can say something else, and the field must not pretend otherwise.
		options = append(options, fluidui.SelectOption{Value: value, Label: value})
	}
	choice := value
	if choice == "" {
		choice = motionNone
	}
	defs := []*fluidui.Widget{fieldLabel(parent, id+":label", label, width, y), {ID: id, Parent: parent, Kind: fluidui.SelectKind, Choice: choice, Text: value, Options: options, Tooltip: tip,
		Disabled: e.Document.IsLocked(nodeID), Flex: absolute(0, *y, width, 32), OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Change {
				name := fmt.Sprint(ev.Value)
				if name == motionNone {
					name = ""
				}
				e.setMotion(nodeID, "Set "+label, func(m *viewdoc.NodeMotion) { apply(m, name) })
			}
		}}}
	*y += 40
	return defs
}

func (e *Editor) motionNumber(parent, nodeID, id, label, value, suffix, tip string, width float64, y *float64, apply func(*viewdoc.NodeMotion, float64)) []*fluidui.Widget {
	defs := []*fluidui.Widget{fieldLabel(parent, id+":label", label, width, y), {ID: id + ":row", Parent: parent, Kind: fluidui.FlexKind, Flex: absolute(0, *y, width, 32)}}
	e.motionField(defs[1].ID, nodeID, id, label, value, "", suffix, tip, &fluidui.FlexStyle{Grow: 1, Height: fluidui.Px(32)}, apply)
	*y += 40
	return defs
}

// motionField is a number in the "motion" key, in seconds or plain. Empty takes it out.
// It moves through setMotion live and leaves the panel standing, which a drag or a
// wheel needs under it. The panel catches up when focus leaves the section.
func (e *Editor) motionField(parent, nodeID, id, label, value, placeholder, suffix, tip string, flex *fluidui.FlexStyle, apply func(*viewdoc.NodeMotion, float64)) {
	options := fluidui.NumberInputOptions{Parent: parent, Suffix: suffix, Label: label, Tooltip: tip, Placeholder: placeholder, Min: bound(0), Step: .01, Precision: 3,
		AllowEmpty: true, Disabled: e.Document.IsLocked(nodeID), Flex: flex}
	if suffix != "" {
		options.Step = .05
	}
	options.Value, _ = fluidui.ParseNumberValue(value, nil, nil)
	if fallback, ok := fluidui.ParseNumberValue(placeholder, nil, nil); ok {
		options.Default = fallback.Number
	}
	e.liveNumber(id, &options, func(next fluidui.NumberValue) {
		dirty := e.inspectorDirty
		e.setMotion(nodeID, "Set "+label, func(m *viewdoc.NodeMotion) {
			if next.Empty {
				apply(m, 0)
			} else {
				apply(m, next.Number)
			}
		})
		e.inspectorDirty, e.motionRefresh = dirty, true
	})
	e.numberFields = append(e.numberFields, fluidui.NewNumberInput(options).ID(id))
}

// setMotion changes a node's motion as one undo step. A motion with nothing left in it
// goes, so that a node that has none says so.
func (e *Editor) setMotion(nodeID, label string, change func(*viewdoc.NodeMotion)) {
	var failed error
	err := e.Document.Update(nodeID, label, func(n *viewdoc.Node) {
		motion, err := n.Motion()
		if err != nil {
			failed = err
			return
		}
		if motion == nil {
			motion = &viewdoc.NodeMotion{}
		}
		change(motion)
		if motion.Transition != nil && *motion.Transition == (viewdoc.MotionTiming{}) {
			motion.Transition = nil
		}
		tidyScene(motion)
		failed = n.SetMotion(motion)
	})
	if err == nil {
		err = failed
	}
	e.report(err)
	e.inspectorDirty = true
}
