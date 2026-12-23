package gallery

import (
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"math"

	. "github.com/wailsapp/wails/v3/pkg/fluidui"
)

// motionSceneFrame is one study's retained image, which the demo owns.
type motionSceneFrame struct {
	owner         *Renderer
	layer         *Renderer
	backend       uihost.Backend[Rect]
	field         MotionField
	width, height int
}

func motionArtBounds(canvas Rect, shape string) Rect {
	if canvas.W < 500 || shape == "wails" {
		canvas.Y += 72
		canvas.H -= 116
	}
	return canvas
}

// sceneTarget returns the study's GPU target at these physical dimensions,
// reusing or resizing the last one where it can.
func (d *MotionDemo) sceneTarget(r *Renderer, shape string, width, height int) (motionSceneFrame, error) {
	if width <= 0 || height <= 0 || width > 16384 || height > 16384 {
		return motionSceneFrame{}, fmt.Errorf("invalid layer name or dimensions")
	}
	frame := d.sceneFrames[shape]
	if frame.layer != nil && frame.owner == r {
		if frame.width == width && frame.height == height {
			return frame, nil
		}
		if _, ok := frame.backend.(interface{ Resize(width, height int) error }); ok {
			// Finish sampling the old view before its backing storage changes.
			r.Flush()
			if err := frame.layer.Resize(width, height); err != nil {
				return motionSceneFrame{}, err
			}
			frame.width, frame.height = width, height
			frame.field = MotionField{}
			return frame, nil
		}
	}
	var next motionSceneFrame
	err := r.WithGPU(uihost.Key{}, func(target uihost.Backend[Rect]) error {
		backend, err := target.NewLayer(width, height)
		if err != nil {
			return err
		}
		layer, err := NewGPURenderer(uihost.Key{}, width, height, r.Scale(), r.Theme, backend)
		if err != nil {
			backend.Close()
			return err
		}
		next = motionSceneFrame{owner: r, layer: layer, backend: backend, width: width, height: height}
		return nil
	})
	if err != nil {
		return motionSceneFrame{}, err
	}
	if frame.layer != nil {
		// Submit any queued sampling before disposing its source target.
		r.Flush()
		frame.layer.Close()
	}
	return next, nil
}

// sceneLayer keeps one image per study. This cache tracks which simulation
// state and dimensions are drawn. Both views share the frame.
func (d *MotionDemo) sceneLayer(r *Renderer, bounds Rect, field MotionField) (*Renderer, error) {
	width, height := int(math.Ceil(bounds.W*r.Scale())), int(math.Ceil(bounds.H*r.Scale()))
	frame, err := d.sceneTarget(r, field.Shape, width, height)
	if err != nil {
		return nil, err
	}
	frame.layer.Theme, frame.layer.Font = r.Theme, r.Font
	frame.layer.SetTextScale(r.TextScale())
	if frame.field != field {
		frame.layer.MotionField(Rect{W: float64(width) / r.Scale(), H: float64(height) / r.Scale()}, field)
		frame.field = field
	}
	if d.sceneFrames == nil {
		d.sceneFrames = make(map[string]motionSceneFrame)
	}
	d.sceneFrames[field.Shape] = frame
	return frame.layer, nil
}

// contain fits a source of this size inside bounds, centred.
func contain(bounds Rect, width, height float64) Rect {
	scale := math.Min(bounds.W/width, bounds.H/height)
	return Rect{bounds.X + (bounds.W-width*scale)/2, bounds.Y + (bounds.H-height*scale)/2, width * scale, height * scale}
}

func (d *MotionDemo) drawScene(r *Renderer, bounds, source Rect, field MotionField) error {
	if !r.GPU() {
		// The CPU reference renderers have no render targets: draw in place.
		r.Clip(bounds, 0, func() { r.MotionField(contain(bounds, source.W, source.H), field) })
		return nil
	}
	if _, err := d.sceneLayer(r, source, field); err != nil {
		return err
	}
	frame := d.sceneFrames[field.Shape]
	from := Rect{W: float64(frame.width), H: float64(frame.height)}
	to := contain(bounds, from.W, from.H)
	var err error
	r.Clip(bounds, 0, func() {
		err = r.WithGPU(uihost.Key{}, func(target uihost.Backend[Rect]) error { return target.DrawLayer(frame.backend, from, to) })
	})
	return err
}

// Close releases the retained scene images.
func (d *MotionDemo) Close() {
	for shape, frame := range d.sceneFrames {
		frame.layer.Close()
		delete(d.sceneFrames, shape)
	}
}

func (d *MotionDemo) paintScene(r *Renderer, bounds Rect, shape string, preview bool) {
	field, source := d.Field, bounds
	if preview {
		if shape == d.Field.Shape {
			canvas, _ := d.UI.Bounds("motion-canvas")
			source = motionArtBounds(canvas, shape)
		} else {
			count := 260
			if shape == "wails" {
				count = 3000
			}
			field = MotionField{Shape: shape, Time: 2, Spread: .95, Twist: 1, Count: count}
		}
	}
	r.Fill(bounds, 0, rgb(0x071016))
	if err := d.drawScene(r, bounds, source, field); err != nil {
		d.renderError = err
		d.status = "Scene rendering failed: " + err.Error()
	}
}
