package gallery

import (
	"fmt"
	. "github.com/wailsapp/wails/v3/pkg/fluidui"
	"math"
)

const motionDuration = 20.0
const motionSceneDrag = "application/x-forma-scene"

// MotionDemo is a small, real motion editor. The same widget tree and simulation
// drive the native window and deterministic GPU exports.
type MotionDemo struct {
	UI      *UI
	Theme   Theme
	Field   MotionField
	Playing bool
	Speed   float64

	lastTime    float64
	clockReady  bool
	status      string
	buildError  error
	renderError error
	sceneFrames map[string]motionSceneFrame
	studyOrder  []string
	studyDrag   *motionStudyDrag
}

// RenderError reports a failed scene target allocation or composition. Callers
// check after drawing so exports and desktop runs cannot silently omit a scene.
func (d *MotionDemo) RenderError() error { return d.renderError }

func NewMotionDemo(theme Theme) (*MotionDemo, error) {
	d := &MotionDemo{UI: NewUI(), Playing: true, Speed: 1, status: "Choose a study. Make it your own.", studyOrder: []string{"helix", "orbit", "wave", "wails"}}
	d.Field = MotionField{Shape: "helix", Time: 2, Spread: 1, Twist: 1, Count: 1800, Grid: true, Trails: true}
	d.buildWorkspace()
	if d.buildError != nil {
		return nil, d.buildError
	}
	d.UI.OnEvent = d.handleEvent
	d.SetTheme(theme)
	d.syncControls()
	return d, nil
}

func (d *MotionDemo) SetTheme(theme Theme) {
	// Neutral control geometry with an application-specific mint accent.
	if theme.Dark {
		theme.Background, theme.Card = rgb(0x0d1116), rgb(0x141a21)
		theme.Foreground, theme.MutedForeground = rgb(0xe9edf2), rgb(0x9aa8b8)
		theme.Muted, theme.Accent, theme.Border = rgb(0x202a34), rgb(0x25313c), rgb(0x29333e)
		theme.Primary, theme.PrimaryForeground, theme.Ring = rgb(0xb8efd4), rgb(0x152a23), rgb(0x82d9b3)
	} else {
		theme.Background, theme.Card = rgb(0xf2f5f7), rgb(0xffffff)
		theme.Foreground, theme.MutedForeground = rgb(0x18232e), rgb(0x556575)
		theme.Muted, theme.Accent, theme.Border = rgb(0xe5ecef), rgb(0xddebe5), rgb(0xd3dde3)
		theme.Primary, theme.PrimaryForeground, theme.Ring = rgb(0x204b3d), rgb(0xffffff), rgb(0x378667)
	}
	d.Theme = theme
	if w := byID(d.UI, "motion-theme"); w != nil {
		w.Text = "Light mode"
		if !theme.Dark {
			w.Text = "Dark mode"
		}
	}
}

func (d *MotionDemo) SetPlaying(playing bool) {
	d.Playing = playing
	d.syncControls()
}

// Seek is an exact transport position, in seconds. It does not change playback.
func (d *MotionDemo) Seek(seconds float64) {
	if !finite(seconds) {
		return
	}
	d.Field.Time = clamp(seconds, 0, motionDuration)
	d.syncControls()
}

func (d *MotionDemo) SetShape(shape string) error {
	switch shape {
	case "helix", "orbit", "wave", "wails":
		if shape != d.Field.Shape {
			if shape == "wails" && d.Field.Count <= 3000 {
				d.Field.Count = 12000
			} else if shape != "wails" && d.Field.Count > 3000 {
				d.Field.Count = 1800
			}
		}
		d.Field.Shape = shape
		d.status = motionTitle(shape) + " selected. Parameters remain editable."
		d.syncControls()
		return nil
	default:
		return fmt.Errorf("unknown motion study %q", shape)
	}
}

// Advance takes monotonic elapsed seconds, making playback independent of frame
// rate. Pausing still advances the clock, so resuming cannot cause a time jump.
func (d *MotionDemo) Advance(seconds float64) bool {
	if !finite(seconds) || seconds < 0 || d.clockReady && seconds < d.lastTime {
		return false
	}
	if !d.clockReady {
		d.lastTime, d.clockReady = seconds, true
		return false
	}
	delta := seconds - d.lastTime
	d.lastTime = seconds
	if !d.Playing || delta == 0 {
		return false
	}
	d.Field.Time = math.Mod(d.Field.Time+delta*d.Speed, motionDuration)
	d.syncControls()
	return true
}

func (d *MotionDemo) syncControls() {
	if w := byID(d.UI, "motion-density"); w != nil {
		w.Min, w.Max, w.Step = 300, 3000, 100
		if d.Field.Shape == "wails" {
			w.Min, w.Max, w.Step = 3000, 16000, 1000
		}
	}
	values := map[string]float64{"speed": d.Speed, "spread": d.Field.Spread, "twist": d.Field.Twist, "density": float64(d.Field.Count), "rotation": d.Field.Rotation * 180 / math.Pi, "tilt": d.Field.Tilt * 180 / math.Pi, "seek": d.Field.Time}
	for id, value := range values {
		if w := byID(d.UI, "motion-"+id); w != nil {
			w.Value = value
		}
	}
	if w := byID(d.UI, "motion-play"); w != nil {
		w.Text = "Play"
		if d.Playing {
			w.Text = "Pause"
		}
	}
	for id, checked := range map[string]bool{"grid": d.Field.Grid, "trails": d.Field.Trails} {
		if w := byID(d.UI, "motion-"+id); w != nil {
			w.Checked = checked
		}
	}
	if w := byID(d.UI, "motion-shape"); w != nil {
		w.Choice = d.Field.Shape
	}
}

func (d *MotionDemo) handleEvent(e Event) {
	if drag, ok := e.Value.(DragEvent); ok && drag.DataType == motionSceneDrag {
		d.handleStudyDrag(e.Type, drag)
		return
	}
	if e.Type == Click {
		switch e.ID {
		case "motion-play":
			d.SetPlaying(!d.Playing)
		case "motion-rewind":
			d.Seek(0)
		case "motion-theme":
			if d.Theme.Dark {
				d.SetTheme(NeutralLight())
			} else {
				d.SetTheme(NeutralDark())
			}
		case "motion-reset":
			d.Field.Spread, d.Field.Twist = 1, 1
			d.Field.Rotation, d.Field.Tilt, d.Speed = 0, 0, 1
			d.Field.Count, d.Field.Grid, d.Field.Trails = 1800, true, true
			if d.Field.Shape == "wails" {
				d.Field.Count = 12000
			}
			d.status = "Parameters reset. Your study and playhead are preserved."
			d.syncControls()
		case "motion-helix", "motion-orbit", "motion-wave", "motion-wails":
			_ = d.SetShape(e.ID[len("motion-"):])
		}
		return
	}
	if e.Type != Change {
		return
	}
	switch e.ID {
	case "motion-shape":
		_ = d.SetShape(e.Value.(string))
	case "motion-grid":
		d.Field.Grid = e.Value.(bool)
	case "motion-trails":
		d.Field.Trails = e.Value.(bool)
	case "motion-speed":
		d.Speed = e.Value.(float64)
	case "motion-spread":
		d.Field.Spread = e.Value.(float64)
	case "motion-twist":
		d.Field.Twist = e.Value.(float64)
	case "motion-density":
		d.Field.Count = int(e.Value.(float64))
	case "motion-rotation":
		d.Field.Rotation = e.Value.(float64) * math.Pi / 180
	case "motion-tilt":
		d.Field.Tilt = e.Value.(float64) * math.Pi / 180
	case "motion-seek":
		d.SetPlaying(false)
		d.Seek(e.Value.(float64))
	}
}

func motionTitle(shape string) string {
	switch shape {
	case "orbit":
		return "Orbital bloom"
	case "wave":
		return "Tidal surface"
	case "wails":
		return "Wails in motion"
	default:
		return "Double helix"
	}
}
