package main

import (
	"fmt"
	"log"
	"strings"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/internal/fluiduidemo"
	"github.com/wailsapp/wails/v3/internal/fluidui/stage"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

type interactionProbe struct {
	ui            *fluidui.UI
	workspace     *fluidui.DockWorkspace
	view          *window.View
	jobs          chan func()
	gallery       bool
	nativeFocused func() bool   // UI goroutine only; diagnostics for external focus changes.
	pending       *frameReceipt // UI goroutine only
}

type frameReceipt struct {
	start time.Time
	done  chan frameResult
}
type frameResult struct {
	elapsed, draw time.Duration
	repainted     bool
	err           error
}

func (p *interactionProbe) frame(m stage.FrameMetrics) {
	if request := p.pending; request != nil {
		p.pending = nil
		request.done <- frameResult{elapsed: time.Since(request.start), draw: m.CPUSubmissionTime, repainted: m.Repainted}
	}
}

// submit waits for CPU draw submission after the queued operation. It does not
// measure GPU completion, compositor presentation or physical input latency.
func (p *interactionProbe) submit(operation func() error) frameResult {
	request := &frameReceipt{start: time.Now(), done: make(chan frameResult, 1)}
	p.jobs <- func() {
		if err := operation(); err != nil {
			request.done <- frameResult{err: err}
			return
		}
		p.pending = request
	}
	p.view.Invalidate()
	select {
	case result := <-request.done:
		if result.err != nil {
			log.Fatal(result.err)
		}
		return result
	case <-time.After(5 * time.Second):
		log.Fatal("workload did not submit a frame")
		return frameResult{}
	}
}

func (p *interactionProbe) prepare() error {
	ws, app := p.workspace, p.ui
	listHost := fluidui.FlexColumn().ID("perf-list-host").Grow(1).MinHeight(fluidui.Px(0))
	if err := ws.AddPanel(fluidui.DockPanel{ID: "load-list", Title: "Rows", Content: listHost}, fluidui.DockTarget{Node: "documents", Index: -1}); err != nil {
		return err
	}
	_, err := app.AddVirtualList(fluidui.VirtualListOptions{ID: "perf-list", Parent: "perf-list-host", Count: 10000, RowHeight: 28, Flex: &fluidui.FlexStyle{Grow: 1, MinHeight: fluidui.Px(0)},
		AccessibleLabel: func(index int) string { return fmt.Sprintf("Asset %05d", index) },
		Paint: func(r *fluidui.Renderer, index int, b fluidui.Rect, _ fluidui.VirtualRowState) {
			if index%2 == 0 {
				r.Fill(b, 0, r.Theme.Card)
			}
			r.Text(b, fmt.Sprintf("Asset %05d · ready", index), 12, 400, r.Theme.Foreground, false)
		}})
	if err != nil {
		return err
	}
	sample, register := fluiduidemo.StructuralMorphSample(app, func(message string) { log.Fatal(message) })
	if err := ws.AddPanel(fluidui.DockPanel{ID: "load-morph", Title: "Controls", Content: sample.Padding(16)}, fluidui.DockTarget{Node: "documents", Index: -1}); err != nil {
		return err
	}
	if err := register(); err != nil {
		return err
	}
	return ws.Select("composition")
}

func (p *interactionProbe) phase(name string, updates *atomic.Uint64, count int, operation func(int) error) phase {
	var draws []time.Duration
	repaints := 0
	result := measure(name, updates, func() []time.Duration {
		var samples []time.Duration
		for i := range count {
			r := p.submit(func() error { return operation(i) })
			samples = append(samples, r.elapsed)
			draws = append(draws, r.draw)
			if r.repainted {
				repaints++
			}
		}
		return samples
	})
	result.noteDraws(draws, repaints)
	return result
}

func (p *interactionProbe) run(updates *atomic.Uint64) []phase {
	app := p.ui
	if p.gallery {
		return []phase{p.scroll(updates, "gallery")}
	}
	ws := p.workspace
	p.submit(func() error { return ws.Select("load-list") })
	results := []phase{p.scroll(updates, "perf-list")}
	const token = " λ🙂"
	var notes *fluidui.Widget
	var original string
	p.submit(func() error {
		if err := ws.Select("notes"); err != nil {
			return err
		}
		notes, _ = app.Lookup("workspace-notes")
		original = notes.Text
		if err := app.Focus(notes.ID); err != nil {
			return err
		}
		return app.SetSelection(notes.ID, len(notes.Text), len(notes.Text))
	})
	results = append(results, p.phase("edit_undo_redo", updates, 120, func(i int) error {
		switch i % 3 {
		case 0:
			app.TextInput(token)
		case 1:
			if !app.Undo(notes.ID) {
				return fmt.Errorf("edit undo failed")
			}
		case 2:
			if !app.Redo(notes.ID) {
				return fmt.Errorf("edit redo failed")
			}
		}
		return nil
	}))
	p.submit(func() error {
		if notes.Text != original+strings.Repeat(token, 40) {
			return fmt.Errorf("editing dropped or duplicated text")
		}
		return nil
	})
	results = append(results, p.phase("dock_float_hide_reopen", updates, 60, func(i int) error {
		var err error
		switch i % 6 {
		case 0:
			err = ws.Dock("notes", fluidui.DockTarget{Node: "inspector", Index: -1})
		case 1:
			err = ws.Float("notes", fluidui.Rect{X: .12, Y: .14, W: .5, H: .55})
		case 2:
			err = ws.Dock("notes", fluidui.DockTarget{Node: "documents", Index: -1})
		case 3:
			err = ws.Hide("notes")
		case 4:
			err = ws.Reopen("notes")
		case 5:
			err = ws.Select("composition")
		}
		live, ok := app.Lookup(notes.ID)
		if !ok || live != notes || live.Text != original+strings.Repeat(token, 40) {
			return fmt.Errorf("docking lost the editor or draft")
		}
		return err
	}))
	var title *fluidui.Widget
	p.submit(func() error {
		if err := ws.Select("load-morph"); err != nil {
			return err
		}
		title, _ = app.Lookup("structure-name")
		if err := app.Focus(title.ID); err != nil {
			return err
		}
		app.TextInput(" retained")
		return nil
	})
	results = append(results, p.phase("interrupted_structural_morph", updates, 60, func(i int) error {
		name := "master"
		if i%2 == 1 {
			name = "channels"
		}
		if err := app.MorphStructuralState("structure-scene", name, fluidui.Transition{Duration: .32, Easing: fluidui.EaseInOut}); err != nil {
			return err
		}
		live, _ := app.Lookup(title.ID)
		if live != title || !strings.Contains(live.Text, " retained") {
			return fmt.Errorf("morph lost retained editor")
		}
		return nil
	}))
	p.submit(func() error {
		if !app.Undo(title.ID) {
			return fmt.Errorf("morph lost undo history")
		}
		return nil
	})
	return results
}

func (p *interactionProbe) scroll(updates *atomic.Uint64, id string) phase {
	app := p.ui
	var expectedTarget *fluidui.Widget
	p.submit(func() error {
		expectedTarget, _ = app.Lookup(id)
		return app.ScrollTo(id, 0, 1800)
	})
	return p.phase("precise_scroll", updates, 120, func(i int) error {
		b, ok := app.Bounds(id)
		if !ok {
			return fmt.Errorf("missing scroll viewport")
		}
		delta := 48.
		if i/15%2 == 1 {
			delta = -48
		}
		before, err := app.ScrollState(id)
		if err != nil {
			return err
		}
		if !app.HandleScroll(fluidui.ScrollInput{X: b.X + 4, Y: b.Y + 4, DeltaY: delta, Precise: true}) {
			return fmt.Errorf("scroll was not handled")
		}
		after, err := app.ScrollState(id)
		if err != nil {
			return err
		}
		if after.Offset.Y == before.Offset.Y {
			w, _ := app.Lookup(id)
			return fmt.Errorf("scroll %s did not move: sample=%d bounds=%+v state=%+v content=%g nativeFocused=%t sameTarget=%t visible=%t enabled=%t", id, i, b, after, w.ContentHeight, p.nativeFocused != nil && p.nativeFocused(), w == expectedTarget, app.Visible(id), app.Enabled(id))
		}
		return nil
	})
}
