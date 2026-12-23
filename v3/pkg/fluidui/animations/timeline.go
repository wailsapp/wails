package animations

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// TweenVars configures one  tween.
type TweenVars struct {
	From            Props
	To              Props
	Keyframes       []Keyframe
	Duration        float64
	Delay           float64
	Ease            Easing
	Repeat          int
	RepeatDelay     float64
	Yoyo            bool
	Hooks           SequenceHooks
	ImmediateRender bool
}

func (v TweenVars) transition() Transition {
	duration := v.Duration
	if duration <= 0 || math.IsNaN(duration) || math.IsInf(duration, 0) {
		duration = .5
	}
	ease := v.Ease
	if ease == nil {
		ease = DefaultTimelineEase
	}
	tr := Transition{
		Type: TweenType, Duration: duration, Delay: v.Delay,
		Easing: ease, Repeat: v.Repeat, RepeatDelay: v.RepeatDelay,
	}
	if v.Yoyo {
		tr.RepeatType = RepeatReverse
	}
	return tr
}

func (v TweenVars) animation() Animation {
	if len(v.Keyframes) > 0 {
		return KeyframeAnimation(v.transition(), v.Keyframes...)
	}
	return Tween(v.From, v.To, v.transition())
}

// Timeline owns a single playhead over tweens. It wraps a Sequence so a timeline and a native widget animation use the same
// clock and retargeting model.
type Timeline struct {
	clock     *Sequence
	labels    map[string]float64
	lastStart float64
	lastEnd   float64
	cursor    float64
	hasLast   bool
}

// NewTimeline returns a playing, position-aware timeline at time zero.
func NewTimeline() *Timeline {
	return &Timeline{clock: NewSequence(), labels: make(map[string]float64)}
}

// Clock exposes the underlying shared timeline for hosts that need its tracks.
func (t *Timeline) Clock() *Sequence { return t.clock }

// Add appends a tween at a position parameter. position may be nil,
// float64/int, a label name, or strings such as "<", ">", "<0.25", ">=-0.1",
// "+=0.5", "-=0.5" and "label+=0.2".
func (t *Timeline) Add(position any, apply func(Props), vars TweenVars) *Timeline {
	if t == nil || apply == nil {
		return t
	}
	at := t.resolvePosition(position)
	animation := vars.animation()
	t.clock.AddHooks(at, animation, apply, vars.Hooks)
	end := at + math.Max(0, animation.Duration())
	t.lastStart, t.lastEnd, t.hasLast = at, end, true
	if end > t.cursor {
		t.cursor = end
	}
	return t
}

// To appends a tween to vars.To. An unset From starts at the visual identity;
// use FromTo when the starting value is known.
func (t *Timeline) To(position any, apply func(Props), to Props, vars TweenVars) *Timeline {
	vars.To = to
	if !vars.From.HasAny() {
		vars.From = Identity()
	}
	return t.Add(position, apply, vars)
}

// From appends a tween from the supplied value to the visual identity.
func (t *Timeline) From(position any, apply func(Props), from Props, vars TweenVars) *Timeline {
	vars.From, vars.To = from, Identity()
	return t.Add(position, apply, vars)
}

// FromTo appends a fully specified tween.
func (t *Timeline) FromTo(position any, apply func(Props), from, to Props, vars TweenVars) *Timeline {
	vars.From, vars.To = from, to
	return t.Add(position, apply, vars)
}

// Label records the current end position under a name.
func (t *Timeline) Label(name string) *Timeline {
	if t != nil && name != "" {
		t.labels[name] = t.cursor
	}
	return t
}

// Cursor returns the current end position of the sequence.
func (t *Timeline) Cursor() float64 { return t.cursor }

// Duration returns the playhead's finite duration, or -1 for an infinite
// repeating track.
func (t *Timeline) Duration() float64 { return t.clock.Duration() }

// Now returns the current playhead.
func (t *Timeline) Now() float64 { return t.clock.Now() }

// Playing reports whether playback is advancing.
func (t *Timeline) Playing() bool { return t.clock.Playing() }

// Play resumes playback.
func (t *Timeline) Play() { t.clock.Play() }

// Pause holds the current playhead.
func (t *Timeline) Pause() { t.clock.Pause() }

// Restart rewinds and plays.
func (t *Timeline) Restart() { t.clock.Restart() }

// Seek samples the exact position.
func (t *Timeline) Seek(seconds float64) { t.clock.Seek(seconds) }

// SetRate changes playback speed; negative values play backwards.
func (t *Timeline) SetRate(rate float64) { t.clock.SetRate(rate) }

// Rate returns the playback rate.
func (t *Timeline) Rate() float64 { return t.clock.Rate() }

// Advance moves the playhead by delta seconds times the current rate.
func (t *Timeline) Advance(delta float64) bool { return t.clock.Advance(delta) }

// AtEnd reports whether a finite timeline reached its end.
func (t *Timeline) AtEnd() bool { return t.clock.AtEnd() }

func (t *Timeline) resolvePosition(position any) float64 {
	if position == nil {
		if t.hasLast {
			return t.lastEnd
		}
		return 0
	}
	switch value := position.(type) {
	case float64:
		return max(0, value)
	case float32:
		return max(0, float64(value))
	case int:
		return max(0, float64(value))
	case string:
		return t.resolvePositionString(value)
	default:
		panic(fmt.Sprintf("animations: unsupported timeline position type %T", position))
	}
}

func (t *Timeline) resolvePositionString(position string) float64 {
	position = strings.TrimSpace(position)
	if position == "" {
		if t.hasLast {
			return t.lastEnd
		}
		return 0
	}
	if position[0] == '<' || position[0] == '>' {
		base := t.lastStart
		if position[0] == '>' {
			base = t.lastEnd
		}
		return max(0, base+parseOffset(position[1:]))
	}
	if strings.HasPrefix(position, "+=") {
		return max(0, t.cursor+parseOffset(position[2:]))
	}
	if strings.HasPrefix(position, "-=") {
		return max(0, t.cursor-parseOffset(position[2:]))
	}
	if at, ok := t.labels[position]; ok {
		return at
	}
	for name, at := range t.labels {
		for _, op := range []string{"+=", "-="} {
			if strings.HasPrefix(position, name+op) {
				offset := parseOffset(position[len(name)+2:])
				if op == "-=" {
					offset = -offset
				}
				return max(0, at+offset)
			}
		}
	}
	if number, err := strconv.ParseFloat(position, 64); err == nil {
		return max(0, number)
	}
	return 0
}

func parseOffset(value string) float64 {
	number, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0
	}
	return number
}
