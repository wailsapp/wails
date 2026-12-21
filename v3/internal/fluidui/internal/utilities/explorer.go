// Package utilities contains working native applications composed from fluidui.
// Models and background I/O are kept independent of the window/graphics driver.
package utilities

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	language "github.com/wailsapp/wails/v3/pkg/fluidui/syntax"
)

// Explorer is a read-only filesystem browser. Poll and every UI operation run on
// the UI goroutine; workers publish values without touching retained widgets.
type Explorer struct {
	UI                                     *fluidui.UI
	Tree                                   *fluidui.TreeView
	Preview                                *fluidui.TextView
	path, status, filename, detail         *fluidui.Widget
	nodes                                  []fluidui.TreeNode
	loaded, pending                        map[string]bool
	root                                   string
	directoryGeneration, previewGeneration uint64
	ctx                                    context.Context
	cancel                                 context.CancelFunc
	previewCancel                          context.CancelFunc
	directoryCtx                           context.Context
	directoryCancel                        context.CancelFunc
	results                                chan fileResult
	slots                                  chan struct{}
	workers                                sync.WaitGroup
}

func NewExplorer(path string) (*Explorer, error) {
	ctx, cancel := context.WithCancel(context.Background())
	e := &Explorer{UI: fluidui.NewUI(), ctx: ctx, cancel: cancel, results: make(chan fileResult, 16), slots: make(chan struct{}, 2)}
	if err := e.build(); err != nil {
		cancel()
		return nil, err
	}
	e.Navigate(path)
	return e, nil
}

func (e *Explorer) build() error {
	input := fluidui.NewInput(fluidui.InputProps{Placeholder: "Directory path", OnCommit: func(path string) { e.Navigate(path) }}).ID("path").WithFlex(fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(100), Height: fluidui.Px(36)})
	e.path = input.Widget
	status := fluidui.NewText("", fluidui.TextProps{Size: 12}).ID("status").WithFlex(fluidui.FlexStyle{Height: fluidui.Px(24), NoShrink: true})
	e.status = status.Widget
	filename := fluidui.NewText("Select a file", fluidui.TextProps{Size: 16, Weight: 600}).ID("filename").WithFlex(fluidui.FlexStyle{Height: fluidui.Px(28), NoShrink: true})
	e.filename = filename.Widget
	detail := fluidui.NewText("Use arrows to navigate; Enter opens a folder.", fluidui.TextProps{Size: 12}).ID("detail").WithFlex(fluidui.FlexStyle{Height: fluidui.Px(24), NoShrink: true})
	e.detail = detail.Widget
	pane := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Padding: fluidui.AllEdges(16)}, filename, detail).ID("preview-pane")
	sidebar := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Padding: fluidui.AllEdges(8)}).ID("files-pane")
	split := fluidui.NewResizable(fluidui.ResizableProps{Options: fluidui.ResizableOptions{WithHandle: true, Panels: map[string]fluidui.ResizablePanelOptions{
		"files-pane": {Size: 32, MinSize: 18}, "preview-pane": {Size: 68, MinSize: 30},
	}}}, sidebar, pane).ID("split").WithFlex(fluidui.FlexStyle{Grow: 1, Basis: fluidui.Px(0), MinHeight: fluidui.Px(100)})
	toolbar := fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, Height: fluidui.Px(36), NoShrink: true},
		fluidui.NewButton("Up", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: func() { e.Navigate(filepath.Dir(e.root)) }}).ID("up"), input,
		fluidui.NewButton("Open", fluidui.ButtonProps{OnClick: func() { e.Navigate(e.path.Text) }}).ID("go"),
		fluidui.NewButton("Refresh", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: func() { e.Navigate(e.root) }}).ID("refresh"),
		fluidui.NewButton("Copy text", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: e.copyText}).ID("copy"),
	).ID("toolbar")
	root := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Padding: fluidui.AllEdges(20)},
		fluidui.NewText("File Explorer", fluidui.TextProps{Size: 24, Weight: 600}).ID("title").WithFlex(fluidui.FlexStyle{Height: fluidui.Px(36), NoShrink: true}), toolbar, split, status).ID("app")
	if err := e.UI.AddTree(root); err != nil {
		return err
	}
	var err error
	e.Tree, err = e.UI.AddTreeView(fluidui.TreeViewOptions{ID: "files", Parent: "files-pane", Flex: &fluidui.FlexStyle{Grow: 1, Basis: fluidui.Px(0), MinHeight: fluidui.Px(3)}, OnSelect: e.selectFile, OnActivate: e.selectFile, OnExpand: func(change fluidui.TreeExpansion) {
		if change.Expanded {
			e.loadDirectory(change.ID)
		}
	}})
	if err != nil {
		return err
	}
	e.Preview, err = e.UI.AddTextView(fluidui.TextViewOptions{ID: "preview", Parent: "preview-pane", LineNumbers: true, Flex: &fluidui.FlexStyle{Grow: 1, Basis: fluidui.Px(0), MinHeight: fluidui.Px(3)}})
	return err
}

// Navigate replaces the browser root. Old directory and preview results are
// rejected by generation; worker concurrency is capped, including rapid clicks.
func (e *Explorer) Navigate(path string) {
	absolute, err := filepath.Abs(strings.TrimSpace(path))
	if err != nil {
		e.status.Text = err.Error()
		return
	}
	if e.directoryCancel != nil {
		e.directoryCancel()
	}
	e.directoryCtx, e.directoryCancel = context.WithCancel(e.ctx)
	e.directoryGeneration++
	e.previewGeneration++
	if e.previewCancel != nil {
		e.previewCancel()
	}
	e.root, e.path.Text = absolute, absolute
	e.loaded, e.pending = map[string]bool{}, map[string]bool{}
	e.nodes = []fluidui.TreeNode{{ID: absolute, Text: filepath.Base(absolute), Branch: true}}
	if err = e.Tree.SetNodes(e.nodes); err != nil {
		e.status.Text = err.Error()
		return
	}
	_ = e.Tree.SetExpanded(absolute, true)
	_ = e.Tree.Select("")
	_ = e.Preview.SetText("")
	e.filename.Text = "Select a file"
	e.detail.Text = "Use arrows to navigate; Enter opens a folder."
	e.loadDirectory(absolute)
}

func (e *Explorer) work(ctx context.Context, run func() fileResult) {
	e.workers.Add(1)
	go func() {
		defer e.workers.Done()
		select {
		case e.slots <- struct{}{}:
		case <-ctx.Done():
			return
		}
		defer func() { <-e.slots }()
		if ctx.Err() != nil {
			return
		}
		result := run()
		select {
		case e.results <- result:
		case <-ctx.Done():
		}
	}()
}

func (e *Explorer) loadDirectory(path string) {
	if e.loaded[path] || e.pending[path] {
		return
	}
	e.pending[path] = true
	e.status.Text = "Loading " + path
	generation := e.directoryGeneration
	ctx := e.directoryCtx
	e.work(ctx, func() fileResult {
		nodes, err := readDirectory(ctx, path)
		return fileResult{generation: generation, path: path, nodes: nodes, err: err, directory: true}
	})
}

func (e *Explorer) selectFile(path string) {
	e.previewGeneration++
	if e.previewCancel != nil {
		e.previewCancel()
	}
	for _, node := range e.nodes {
		if node.ID == path && node.Branch {
			_ = e.Preview.SetText("")
			e.filename.Text = filepath.Base(path)
			e.detail.Text = "Folder · Enter to expand or collapse"
			return
		}
	}
	ctx, cancel := context.WithCancel(e.ctx)
	e.previewCancel = cancel
	generation := e.previewGeneration
	e.filename.Text = filepath.Base(path)
	e.detail.Text = "Loading…"
	_ = e.Preview.SetText("")
	e.work(ctx, func() fileResult {
		text, detail, err := readPreview(ctx, path)
		return fileResult{generation: generation, path: path, text: text, detail: detail, err: err}
	})
}

// Poll applies completed work and returns whether the host should invalidate
// its retained frame. There is no graphics readback or worker-thread UI access.
func (e *Explorer) Poll() bool {
	changed := false
	for {
		select {
		case result := <-e.results:
			changed = e.apply(result) || changed
		default:
			return changed
		}
	}
}

func (e *Explorer) apply(result fileResult) bool {
	if result.directory {
		if result.generation != e.directoryGeneration {
			return false
		}
		delete(e.pending, result.path)
		if result.err != nil {
			e.status.Text = result.err.Error()
			return true
		}
		e.loaded[result.path] = true
		e.nodes = append(e.nodes, result.nodes...)
		if err := e.Tree.SetNodes(e.nodes); err != nil {
			e.status.Text = err.Error()
			return true
		}
		e.status.Text = fmt.Sprintf("%d entries loaded · %s", len(e.nodes)-1, e.root)
		return true
	}
	if result.generation != e.previewGeneration {
		return false
	}
	if result.err != nil {
		e.detail.Text = result.err.Error()
		return true
	}
	_ = e.Preview.SetLanguage(language.ForFilename(result.path))
	_ = e.Preview.SetText(result.text)
	e.detail.Text = result.detail
	return true
}

func (e *Explorer) copyText() {
	if e.UI.Clipboard == nil {
		e.status.Text = "Clipboard unavailable"
		return
	}
	if err := e.UI.Clipboard.WriteText(e.Preview.Text()); err != nil {
		e.status.Text = err.Error()
		return
	}
	e.status.Text = "Preview copied"
}

// Close cancels publication. It never waits on a slow filesystem from the UI.
func (e *Explorer) Close() { e.cancel() }
