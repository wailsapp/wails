// Package updates defines an original deterministic FluidUI workload. Both modes
// construct the same retained tree and apply the same sixteen cell changes.
package updates

import (
	"fmt"
	"hash/fnv"

	"github.com/wailsapp/wails/v3/internal/fluidui/binding"
	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/internal/fluidui/reactive"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const Width, Height, Cells, Changes = 1024, 640, 256, 16

type Workload struct {
	UI            *fluidui.UI
	Scope         *reactive.Scope
	Invalidate    func()
	Invalidations int
	values        [Cells]int
	labels        [Cells]*fluidui.Widget
	signals       [Cells]*reactive.Signal[int]
}

func New(mode string) (*Workload, error) {
	if mode != "imperative" && mode != "reactive" {
		return nil, fmt.Errorf("mode must be imperative or reactive")
	}
	w := &Workload{UI: fluidui.NewUI()}
	w.UI.SetSkin(borealis.Skin())
	if mode == "reactive" {
		w.Scope = reactive.New()
	}
	rows := make([]fluidui.Element, 0, 16)
	for row := range 16 {
		cells := make([]fluidui.Element, 0, 16)
		for column := range 16 {
			i := row*16 + column
			e := fluidui.NewText("0000", fluidui.TextProps{Truncate: true}).ID(fmt.Sprintf("cell-%03d", i)).WithFlex(fluidui.FlexStyle{Width: fluidui.Px(60), Height: fluidui.Px(30), NoShrink: true})
			cells = append(cells, e)
		}
		rows = append(rows, fluidui.NewFlex(fluidui.FlexStyle{Gap: 2, Height: fluidui.Px(36), NoShrink: true}, cells...).ID(fmt.Sprintf("row-%02d", row)))
	}
	if err := w.UI.AddTree(fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Padding: fluidui.AllEdges(24)}, rows...).ID("grid")); err != nil {
		w.Close()
		return nil, err
	}
	for i := range Cells {
		id := fmt.Sprintf("cell-%03d", i)
		w.labels[i], _ = w.UI.Lookup(id)
		if w.Scope != nil {
			signal := reactive.NewSignal(w.Scope, 0)
			w.signals[i] = signal
			if _, err := binding.Text(w.Scope, w.UI, id, w.invalidate, func() string { return format(signal.Get()) }); err != nil {
				w.Close()
				return nil, err
			}
		}
	}
	return w, w.Layout()
}

func format(value int) string { return fmt.Sprintf("%04d", value%10000) }

func (w *Workload) invalidate() {
	w.Invalidations++
	if w.Invalidate != nil {
		w.Invalidate()
	}
}

// Step changes sixteen unique positions, walking the entire grid over time.
// noChange repeats their existing values to measure equal-write suppression.
// Layout and rendering are deliberately outside this update-only operation.
func (w *Workload) Step(tick int, noChange bool) {
	for j := range Changes {
		i := (tick*17 + j*13) % Cells
		next := w.values[i]
		if !noChange {
			next++
		}
		if w.Scope != nil {
			w.values[i] = next
			w.signals[i].Set(next)
		} else if w.values[i] != next {
			w.values[i] = next
			w.labels[i].Text = format(next)
			w.invalidate()
		}
	}
	if w.Scope != nil {
		w.Scope.Flush()
	}
}

func (w *Workload) Layout() error { return w.UI.Layout(fluidui.Rect{W: Width, H: Height}) }
func (w *Workload) Close() {
	if w.Scope != nil {
		w.Scope.Dispose()
	}
}

// Checksum validates the displayed state and returns a deterministic digest.
func (w *Workload) Checksum() (uint64, error) {
	h := fnv.New64a()
	for i, label := range w.labels {
		if label.Text != format(w.values[i]) {
			return 0, fmt.Errorf("cell %d = %q, expected %q", i, label.Text, format(w.values[i]))
		}
		h.Write([]byte(label.Text))
	}
	return h.Sum64(), nil
}
