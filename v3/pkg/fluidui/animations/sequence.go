package animations

import "math"

// Sequence schedules animations at absolute local times and samples them as one
// playhead. Tracks are independent, so overlapping moves, staggered text and
// screen-wipe sequences can be composed without nesting callbacks.
//
// A timeline is application state: call Advance (or Seek) from the UI update
// loop, then repaint. It owns no renderer resources.
type Sequence struct {
	tracks       []SequenceTrack
	labels       map[string]float64
	now          float64
	previous     float64
	rate         float64
	playing      bool
	lastDuration float64
}

type SequenceTrack struct {
	at        float64
	animation Animation
	apply     func(Props)
	hooks     SequenceHooks
	runner    *Runner
	from      Props
	settled   bool
	started   bool
	completed bool
	sampledAt float64
}

// SequenceHooks receive lifecycle notifications for one track. Start runs when
// the track becomes active, Update receives normalised progress (including the
// final 1), and Complete runs once when the track finishes.
type SequenceHooks struct {
	Start    func()
	Update   func(progress float64)
	Complete func()
}

// NewSequence returns a playing timeline at time zero and rate one.
func NewSequence() *Sequence {
	return &Sequence{labels: make(map[string]float64), rate: 1, playing: true}
}

// Add schedules an animation at local time at. The apply callback receives the
// sampled property set. It may be called repeatedly; adapters should write the
// values to their widget or compositor.
func (t *Sequence) Add(at float64, animation Animation, apply func(Props)) *Sequence {
	return t.AddHooks(at, animation, apply, SequenceHooks{})
}

// AddHooks schedules an animation with lifecycle callbacks.
func (t *Sequence) AddHooks(at float64, animation Animation, apply func(Props), hooks SequenceHooks) *Sequence {
	if t == nil || apply == nil {
		return t
	}
	if math.IsNaN(at) || math.IsInf(at, 0) || at < 0 {
		at = 0
	}
	frames := normalizeFrames(animation.Frames)
	from := Identity()
	if len(frames) > 0 {
		from = frames[0].Props
	}
	animation.Frames = frames
	animation.Transition = animation.Transition.normalized()
	t.tracks = append(t.tracks, SequenceTrack{at: at, animation: animation, apply: apply, hooks: hooks, from: from})
	t.lastDuration = t.computeDuration()
	return t
}

// AddAt schedules an animation at a named label, defaulting to zero when the
// label is unknown.
func (t *Sequence) AddAt(label string, animation Animation, apply func(Props)) *Sequence {
	return t.Add(t.LabelTime(label), animation, apply)
}

// AddRelative schedules an animation delay seconds after the current end of
// the timeline. It is the absolute-time form of the "<" / ">" position shorthands
// without the stringly typed mini-language.
func (t *Sequence) AddRelative(delay float64, animation Animation, apply func(Props)) *Sequence {
	at := t.Duration()
	if at < 0 {
		at = t.now
	}
	return t.Add(at+math.Max(0, delay), animation, apply)
}

// AddStagger schedules count copies of an animation, each each seconds later
// than the previous one.
func (t *Sequence) AddStagger(count int, at, each float64, animation Animation, apply func(index int, props Props)) *Sequence {
	for i := 0; i < count; i++ {
		i := i
		t.Add(at+float64(i)*math.Max(0, each), animation, func(p Props) { apply(i, p) })
	}
	return t
}

// Label records a named position on the timeline.
func (t *Sequence) Label(name string, at float64) *Sequence {
	if t == nil || name == "" {
		return t
	}
	t.labels[name] = at
	return t
}

// LabelTime returns a label's time, or zero.
func (t *Sequence) LabelTime(name string) float64 {
	if t == nil {
		return 0
	}
	return t.labels[name]
}

// Now returns the local playhead in seconds.
func (t *Sequence) Now() float64 { return t.now }

// Duration returns the latest finite track end, or -1 when any track repeats
// forever.
func (t *Sequence) Duration() float64 {
	if t == nil {
		return 0
	}
	return t.lastDuration
}

func (t *Sequence) computeDuration() float64 {
	longest := 0.0
	infinite := false
	for _, track := range t.tracks {
		d := track.animation.Duration()
		if d < 0 {
			infinite = true
			continue
		}
		longest = math.Max(longest, track.at+d)
	}
	if infinite {
		return -1
	}
	return longest
}

// Play resumes playback.
func (t *Sequence) Play() { t.playing = true }

// Pause holds the current playhead.
func (t *Sequence) Pause() { t.playing = false }

// Playing reports whether Advance will move the playhead.
func (t *Sequence) Playing() bool { return t != nil && t.playing }

// SetRate changes playback speed. A negative rate plays backwards.
func (t *Sequence) SetRate(rate float64) {
	if math.IsNaN(rate) || math.IsInf(rate, 0) {
		return
	}
	if math.Abs(rate) > 100 {
		rate = math.Copysign(100, rate)
	}
	t.rate = rate
}

// Rate returns the playback rate.
func (t *Sequence) Rate() float64 {
	if t == nil {
		return 0
	}
	return t.rate
}

// Restart rewinds to zero, resets every track and applies the first frame.
func (t *Sequence) Restart() {
	t.Seek(0)
	t.playing = true
}

// Advance moves the playhead by delta seconds scaled by the playback rate. It
// returns true when the timeline is still active or applied a value; a settled
// timeline can stop requesting repaints.
func (t *Sequence) Advance(delta float64) bool {
	if t == nil || !t.playing || delta == 0 || math.IsNaN(delta) || math.IsInf(delta, 0) {
		return false
	}
	target := t.now + delta*t.rate
	if target < 0 {
		target = 0
	}
	t.previous = t.now
	t.now = target
	return t.sample()
}

// Seek sets the playhead and samples every track at that exact position.
func (t *Sequence) Seek(seconds float64) {
	if t == nil || math.IsNaN(seconds) || math.IsInf(seconds, 0) {
		return
	}
	if seconds < 0 {
		seconds = 0
	}
	t.previous = t.now
	t.now = seconds
	for i := range t.tracks {
		t.tracks[i].runner = nil
		t.tracks[i].settled = false
		t.tracks[i].started = false
		t.tracks[i].completed = false
	}
	t.sample()
}

// sample applies each active track at the current playhead. A track whose time
// has not arrived is left untouched; a completed track holds its final value.
func (t *Sequence) sample() bool {
	changed := false
	for i := range t.tracks {
		track := &t.tracks[i]
		if t.now < track.at {
			continue
		}
		if track.runner == nil {
			track.runner = NewRunner(track.at, track.from, track.animation)
		}
		if t.now < track.sampledAt {
			track.runner = NewRunner(track.at, track.from, track.animation)
			track.settled, track.started, track.completed = false, false, false
		}
		if !track.started {
			track.started = true
			if track.hooks.Start != nil {
				track.hooks.Start()
			}
		}
		value, done := track.runner.Step(t.now)
		if !track.settled || !done {
			track.apply(value)
		}
		if track.hooks.Update != nil {
			track.hooks.Update(track.runner.Progress())
		}
		if done && !track.completed {
			track.completed = true
			if track.hooks.Complete != nil {
				track.hooks.Complete()
			}
		}
		track.sampledAt = t.now
		track.settled = done
		changed = true
	}
	return changed || t.active()
}

// active reports whether the playhead is still inside the timeline or would
// move on the next Advance.
func (t *Sequence) active() bool {
	if t == nil {
		return false
	}
	d := t.Duration()
	if d < 0 {
		return t.playing
	}
	return t.now < d || t.rate < 0 && t.now > 0
}

// AtEnd reports whether a finite timeline has reached its end.
func (t *Sequence) AtEnd() bool {
	if t == nil {
		return true
	}
	d := t.Duration()
	return d >= 0 && t.now >= d
}

// Reset discards all tracks and labels.
func (t *Sequence) Reset() {
	if t == nil {
		return
	}
	t.tracks = nil
	clear(t.labels)
	t.now, t.previous = 0, 0
	t.lastDuration = 0
}
