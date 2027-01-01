package stage

import (
	"slices"
	"time"
)

// FrameStats counts what the frames Game was asked to draw cost: how many drew all of the
// interface, part of it or nothing (the last frame's picture was still good), the physical
// pixels they repainted, and the CPU time Draw took for the frames that repainted.
type FrameStats struct {
	Draws, Full, Partial, Nothing int
	// RepaintedPixels sums the physical pixels the frames repainted: the whole target for a
	// full frame, the repainted region for a partial one.
	RepaintedPixels uint64
	// DrawP50 and DrawP95 are percentiles of the CPU time of the last frameStatsWindow frames
	// that repainted (submission only: the GPU may run the commands later).
	DrawP50, DrawP95, DrawMax time.Duration
}

const frameStatsWindow = 512

type frameStats struct {
	FrameStats
	times []time.Duration // ring of the last frameStatsWindow repainting frames
	next  int
}

func (s *frameStats) note(kind frameKind, pixels uint64, took time.Duration) {
	s.Draws++
	switch kind {
	case frameNothing:
		s.Nothing++
		return
	case frameFull:
		s.Full++
	case framePartial:
		s.Partial++
	}
	s.RepaintedPixels += pixels
	if len(s.times) < frameStatsWindow {
		s.times = append(s.times, took)
	} else {
		s.times[s.next] = took
		s.next = (s.next + 1) % frameStatsWindow
	}
}

type frameKind uint8

const (
	frameNothing frameKind = iota
	frameFull
	framePartial
)

// FrameStats reports the frames drawn so far.
func (g *Stage) FrameStats() FrameStats {
	out := g.frameStats.FrameStats
	if n := len(g.frameStats.times); n > 0 {
		sorted := slices.Clone(g.frameStats.times)
		slices.Sort(sorted)
		out.DrawP50, out.DrawP95, out.DrawMax = sorted[n/2], sorted[min(n-1, n*95/100)], sorted[n-1]
	}
	return out
}

// ResetFrameStats starts counting again.
func (g *Stage) ResetFrameStats() { g.frameStats = frameStats{} }
