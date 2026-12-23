package automation

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"time"
)

// frameTimingTool reports how the window's frames have been paced.
const frameTimingTool = "frame_timing"

// frameCapacity is how many frames a window remembers: over a minute at 60 Hz.
const frameCapacity = 4096

type frameSample struct {
	interval  time.Duration // since the frame before; zero for the first
	cpu       time.Duration
	repainted bool
	partial   bool
}

// frameLog is the frames a window drew since it was last reset. It is written on the
// render thread, and read under Session.frameMu.
type frameLog struct {
	samples []frameSample // ring, oldest at start once full
	start   int
	total   int // frames drawn since reset, kept or not
	first   time.Time
	last    time.Time
}

func (l *frameLog) add(at time.Time, s frameSample) {
	if l.total == 0 {
		l.first = at
	} else {
		s.interval = at.Sub(l.last)
	}
	l.last = at
	l.total++
	if len(l.samples) < frameCapacity {
		l.samples = append(l.samples, s)
		return
	}
	l.samples[l.start] = s
	l.start = (l.start + 1) % frameCapacity
}

// FrameDrawn records a frame the host drew: when it finished, whether it repainted
// anything (all of the window or part of it), and the CPU time drawing took. It belongs
// on the render thread. stage calls it for each frame it draws.
func (s *Session) FrameDrawn(at time.Time, repainted, partial bool, cpu time.Duration) {
	s.frameMu.Lock()
	s.frames.add(at, frameSample{cpu: cpu, repainted: repainted, partial: partial})
	s.frameMu.Unlock()
}

// Percentiles are milliseconds.
type Percentiles struct {
	P50 float64 `json:"p50"`
	P95 float64 `json:"p95"`
	P99 float64 `json:"p99"`
	Max float64 `json:"max"`
}

// FrameTiming is a reply of the frame_timing tool.
type FrameTiming struct {
	// Frames is how many were drawn since the last reset; Sampled how many of the
	// latest the numbers below describe.
	Frames  int     `json:"frames"`
	Sampled int     `json:"sampled"`
	Seconds float64 `json:"seconds"`
	FPS     float64 `json:"fps"`
	// Repainted frames drew something: all of the window (Full) or part (Partial).
	// Unchanged ones showed the last picture again.
	Full      int `json:"full"`
	Partial   int `json:"partial"`
	Unchanged int `json:"unchanged"`
	// IntervalMS is the time from the frame before to each frame that changed the
	// picture. Frames that changed nothing are left out of it and of SlowerThan.
	IntervalMS Percentiles `json:"interval_ms"`
	// DrawCPUMS is the CPU time of the frames that repainted.
	DrawCPUMS Percentiles `json:"draw_cpu_ms"`
	// SlowerThan is the share of those intervals longer than one refresh at 60, 120
	// and 144 Hz.
	SlowerThan map[string]float64 `json:"slower_than"`
	Note       string             `json:"note"`
}

const frameTimingNote = "interval_ms and slower_than count only frames that changed the picture. While an agent is connected the window also draws frames that change nothing, at a steady rate no faster than the display; those count toward fps but not toward the intervals. An agent's input is handled at the next of those frames, so the first change after a click waits for one: measure scrolling and animation, not single clicks. draw_cpu_ms is CPU time to prepare and submit a frame; the GPU runs it afterwards and is not timed."

func (l *frameLog) timing() FrameTiming {
	t := FrameTiming{Frames: l.total, Sampled: len(l.samples), SlowerThan: map[string]float64{}, Note: frameTimingNote}
	var all, intervals, cpu []time.Duration
	for _, s := range l.samples {
		switch {
		case s.partial:
			t.Partial++
		case s.repainted:
			t.Full++
		default:
			t.Unchanged++
		}
		changed := s.repainted || s.partial
		if changed {
			cpu = append(cpu, s.cpu)
		}
		if s.interval > 0 {
			all = append(all, s.interval)
			if changed {
				intervals = append(intervals, s.interval)
			}
		}
	}
	var total time.Duration
	for _, d := range all {
		total += d
	}
	if total > 0 {
		t.Seconds = total.Seconds()
		t.FPS = math.Round(float64(len(all))/t.Seconds*10) / 10
	}
	t.IntervalMS = percentiles(intervals)
	t.DrawCPUMS = percentiles(cpu)
	for _, hz := range []int{60, 120, 144} {
		over := 0
		for _, d := range intervals {
			if d > time.Second/time.Duration(hz) {
				over++
			}
		}
		share := 0.0
		if len(intervals) > 0 {
			share = math.Round(float64(over)/float64(len(intervals))*1000) / 1000
		}
		t.SlowerThan[fmt.Sprintf("%dhz", hz)] = share
	}
	return t
}

func percentiles(values []time.Duration) Percentiles {
	if len(values) == 0 {
		return Percentiles{}
	}
	sorted := slices.Clone(values)
	slices.Sort(sorted)
	at := func(p float64) float64 {
		return ms(sorted[int(math.Ceil(float64(len(sorted))*p))-1])
	}
	return Percentiles{P50: at(.5), P95: at(.95), P99: at(.99), Max: ms(sorted[len(sorted)-1])}
}

func ms(d time.Duration) float64 { return math.Round(float64(d)/float64(time.Millisecond)*100) / 100 }

func (s *Session) frameTiming(args json.RawMessage) (Reply, error) {
	var query struct {
		Reset bool `json:"reset"`
	}
	if err := decode(args, &query); err != nil {
		return Reply{}, err
	}
	s.frameMu.Lock()
	timing := s.frames.timing()
	if query.Reset {
		s.frames = frameLog{}
	}
	s.frameMu.Unlock()
	return Reply{Data: timing}, nil
}

func frameTimingDefinition() automationTool {
	return automationTool{frameTimingTool,
		"Report how this window's frames were paced since it opened or since the last reset: frames per second, the time from the frame before to each frame that changed the picture and the CPU time of those frames (p50, p95, p99, max in milliseconds), how many changed, and the share of them slower than a refresh at 60, 120 and 144 Hz. To measure something, call with reset, do it, then call again. reset clears the record after this reply. The latest 4096 frames are kept.",
		json.RawMessage(`{"type":"object","properties":{"reset":{"type":"boolean","default":false,"description":"Start a new record after this reply."}},"additionalProperties":false}`),
		false}
}
