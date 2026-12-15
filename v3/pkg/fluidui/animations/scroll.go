package animations

import "math"

// ScrollLink maps a scroll offset to a value. Unlike a CSS scroll timeline it
// is sampled explicitly by the host, which keeps it usable for native scroll
// areas, HTML documents and scroll-driven gestures alike.
type ScrollLink struct {
	Start, End float64 // offsets in logical pixels
	From, To   float64 // output range
	Clamp      bool    // clamp outside the offset range
}

// Progress returns normalized position in [0,1], or outside that range when
// Clamp is false.
func (s ScrollLink) Progress(offset float64) float64 {
	span := s.End - s.Start
	if span == 0 {
		if offset >= s.End {
			return 1
		}
		return 0
	}
	p := (offset - s.Start) / span
	if s.Clamp {
		p = clamp01(p)
	}
	return p
}

// Value maps the offset into the output range.
func (s ScrollLink) Value(offset float64) float64 {
	return s.From + (s.To-s.From)*s.Progress(offset)
}

// ScrollProgress is scroll offset divided by total scrollable distance. It
// returns 0 for documents that do not scroll.
func ScrollProgress(offset, maxOffset float64) float64 {
	if maxOffset <= 0 {
		return 0
	}
	return clamp01(offset / maxOffset)
}

// ScrollVelocity returns logical pixels per second from two samples. Callers
// pass the same time base used for the frames; a zero or negative dt returns 0.
func ScrollVelocity(previous, current, dt float64) float64 {
	if dt <= 0 || math.IsNaN(dt) || math.IsInf(dt, 0) {
		return 0
	}
	return (current - previous) / dt
}

// ScrollVelocityTracker retains the last offset/time sample and returns a
// smoothed velocity suitable for inertia or a velocity-driven spring.
type ScrollVelocityTracker struct {
	lastOffset float64
	lastTime   float64
	velocity   float64
	started    bool
}

// Sample updates the tracker and returns the current smoothed velocity.
func (s *ScrollVelocityTracker) Sample(offset, now, smoothing float64) float64 {
	if !s.started {
		s.lastOffset, s.lastTime, s.started = offset, now, true
		return 0
	}
	dt := now - s.lastTime
	if dt <= 0 {
		return s.velocity
	}
	instant := (offset - s.lastOffset) / dt
	s.lastOffset, s.lastTime = offset, now
	if smoothing <= 0 || smoothing > 1 {
		smoothing = .2
	}
	s.velocity += (instant - s.velocity) * smoothing
	return s.velocity
}

// Velocity returns the last sampled velocity.
func (s *ScrollVelocityTracker) Velocity() float64 {
	if s == nil {
		return 0
	}
	return s.velocity
}

// Reset clears the tracker so the next Sample establishes a new baseline.
func (s *ScrollVelocityTracker) Reset() {
	*s = ScrollVelocityTracker{}
}
