// Command australis-workspace shows a dockable australis workspace whose panes
// carry only labels. Drag tabs between bars to join them, or onto an edge to
// split; drag empty tab-bar space to move a whole group.
package main

import (
	"flag"
	"fmt"
	"image"
	"image/png"
	"log"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/demosurface"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/gpudevice"
	"github.com/wailsapp/wails/v3/internal/fluidui/stage"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
	"github.com/wailsapp/wails/v3/pkg/fluidui/skins"
)

func main() {
	if err := run(); err != nil {
		log.Print(err)
		os.Exit(1)
	}
}

func newWorkspace() (*fluidui.Workspace, error) {
	pane := func(id, title string, icon lucide.Icon) fluidui.DockPanel {
		return fluidui.DockPanel{ID: id, Title: title, Icon: icon, Content: paneLabel(id+"-label", title+" pane")}
	}
	panels := []fluidui.DockPanel{
		pane("explorer", "Explorer", lucide.Folder), pane("search", "Search", lucide.Search),
		pane("editor", "Editor", lucide.FileCode), pane("preview", "Preview", lucide.Eye),
		pane("terminal", "Terminal", lucide.Terminal), pane("problems", "Problems", lucide.TriangleAlert)}
	root := fluidui.VerticalSplit("rows", .7,
		fluidui.HorizontalSplit("columns", .22,
			fluidui.TabGroup("sidebar", "explorer", "explorer", "search"),
			fluidui.HorizontalSplit("work", .6,
				fluidui.TabGroup("editors", "editor", "editor"),
				fluidui.TabGroup("previews", "preview", "preview"))),
		fluidui.TabGroup("panel", "terminal", "terminal", "problems"))
	return fluidui.NewWorkspace(panels, root)
}

func run() error {
	dark := flag.Bool("dark", false, "use the dark theme")
	frames := flag.Int("frames", 0, "exit after a bounded number of updates; zero stays open")
	software := flag.Bool("test-only-software", false, "bounded tests only: run shaders on verified software rendering")
	capture := flag.String("capture", "", "write one GPU-rendered PNG and exit")
	dragDir := flag.String("drag-test", "", "drive scripted drags through the frame loop, write frames to this directory and exit non-zero on failure")
	skin := flag.String("skin", skins.Australis, "the skin: australis or borealis")
	width := flag.Int("width", 1280, "window width in logical pixels")
	height := flag.Int("height", 800, "window height in logical pixels")
	flag.Parse()
	if flag.NArg() != 0 {
		return fmt.Errorf("unexpected arguments: %v", flag.Args())
	}
	if *capture != "" && *frames == 0 {
		*frames = 8
	}
	if *dragDir != "" && *frames == 0 {
		*frames = 600
	}
	if *frames < 0 || *software && *frames == 0 {
		return fmt.Errorf("software rendering requires a positive frame limit")
	}
	policy, err := gpudevice.Configure(*software)
	if err != nil {
		return err
	}
	workspace, err := newWorkspace()
	if err != nil {
		return err
	}
	view := fluidui.NewUI()
	family, ok := skins.Lookup(*skin)
	if !ok {
		return fmt.Errorf("unknown skin %q", *skin)
	}
	view.SetSkin(family.Skin)
	themeFor := func(dark bool) fluidui.Theme {
		if dark {
			return family.Dark
		}
		return family.Light
	}
	var setDark func(bool)
	toolbar := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Row, AlignItems: fluidui.AlignCenter, Gap: 10, Padding: fluidui.Edges{Top: 10, Right: 16, Bottom: 2, Left: 16}},
		fluidui.NewSwitch(fluidui.SwitchProps{Checked: *dark, OnChange: func(on bool) { setDark(on) }}).ID("dark-switch"),
		fluidui.NewText("Dark mode  (T)", fluidui.TextProps{}).ID("dark-label")).ID("toolbar")
	app := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Percent(100), Height: fluidui.Percent(100)}, toolbar).ID("app")
	if err := view.AddTree(app); err != nil {
		return err
	}
	untitled := 0
	newTab := func(group string) {
		untitled++
		id, title := fmt.Sprintf("untitled-%d", untitled), fmt.Sprintf("Untitled %d", untitled)
		panel := fluidui.DockPanel{ID: id, Title: title, Icon: lucide.FileText, Content: paneLabel(id+"-label", title+" pane")}
		if err := workspace.AddPanel(panel, fluidui.DockTarget{Node: group, Edge: fluidui.DockCenter, Index: -1}); err != nil {
			log.Print(err)
		}
	}
	if err := workspace.Mount(view, fluidui.WorkspaceProps{ID: "workspace", Parent: "app", OnNewTab: newTab, Flex: fluidui.FlexStyle{Grow: 1, Width: fluidui.Percent(100), Padding: fluidui.Edges{Top: 8, Right: 8, Bottom: 8, Left: 8}}}); err != nil {
		return err
	}
	scale := stage.DefaultRenderScale()
	surface := &demosurface.Surface{Theme: themeFor(*dark), Options: gpudraw.Options{SystemFonts: true}}
	renderer, err := surface.Resize(*width, *height, scale)
	if err != nil {
		return err
	}
	game := &game{Stage: &stage.Stage{UI: view, Renderer: renderer, Width: *width, Height: *height, OnDemand: true, FrameLimit: *frames,
		GPUFrame:                func() *gpu.Image { return surface.Backend.Image() },
		ResizeRendererWithScale: surface.Resize}, policy: policy}
	if *frames > 0 {
		game.RenderScale = scale
	}
	defer game.Close()
	captured := false
	var captureErr error
	if *capture != "" {
		game.FrameObserver = func(m stage.FrameMetrics) {
			if captured || m.Draw < 3 {
				return
			}
			captured = true
			captureErr = savePNG(surface.Backend.Image(), *capture)
		}
	}
	var drag *dragTest
	if *dragDir != "" {
		drag = newDragTest(workspace)
		game.ScriptedInput = drag.Input
		prev := game.FrameObserver
		game.FrameObserver = func(m stage.FrameMetrics) {
			if prev != nil {
				prev(m)
			}
			if drag.Shot != "" && drag.Failed == nil {
				name := drag.Shot
				drag.Shot = ""
				if err := savePNG(surface.Backend.Image(), filepath.Join(*dragDir, name)); err != nil {
					drag.Failed = err
				}
			}
		}
	}
	view.Motion = fluidui.DefaultMotion()
	if reduced, err := stage.SystemReducedMotion(); err == nil {
		view.ReducedMotion = reduced
	}
	view.MeasureWidget = renderer.MeasureWidget
	setDark = func(on bool) {
		if on == *dark {
			return
		}
		*dark = on
		if err := game.SetTheme(themeFor(on)); err != nil {
			log.Print(err)
		}
		if sw, ok := view.Lookup("dark-switch"); ok {
			sw.Checked = on
		}
		game.Invalidate()
	}
	view.OnKey = func(key fluidui.Key, _ fluidui.Modifiers) bool {
		if key != fluidui.KeyT {
			return false
		}
		setDark(!*dark)
		return true
	}
	if err := view.Layout(fluidui.Rect{W: float64(*width), H: float64(*height)}); err != nil {
		return err
	}
	gpu.SetWindowSize(*width, *height)
	gpu.SetWindowSizeLimits(640, 420, 4096, 2160)
	gpu.SetWindowResizingMode(gpu.WindowResizingModeEnabled)
	stage.SyncToDisplay()
	gpu.SetWindowTitle("Australis · Workspace")
	if *frames > 0 {
		gpu.SetRunnableOnUnfocused(true)
	}
	if err := gpu.RunGameWithOptions(game, &gpu.RunGameOptions{GraphicsLibrary: policy.GraphicsLibrary(), InitUnfocused: *capture != "" || *dragDir != ""}); err != nil {
		return err
	}
	if !game.verified || game.DrawCount == 0 || surface.Backend.Stats().DrawCalls == 0 {
		return fmt.Errorf("workspace ended without a verified rendered frame")
	}
	if *capture != "" && !captured {
		return fmt.Errorf("no GPU frame was available for capture")
	}
	if drag != nil {
		if drag.Failed != nil {
			return fmt.Errorf("drag test: %w", drag.Failed)
		}
		if drag.next < len(drag.steps) {
			return fmt.Errorf("drag test stopped after %d of %d steps", drag.next, len(drag.steps))
		}
	}
	return captureErr
}

type game struct {
	*stage.Stage
	policy   *gpudevice.Policy
	verified bool
}

func (g *game) Update() error {
	if !g.verified {
		if _, err := g.policy.Verify(); err != nil {
			return err
		}
		g.verified = true
	}
	return g.Stage.Update()
}

func savePNG(source *gpu.Image, path string) error {
	if dir := filepath.Dir(path); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	pixels := image.NewRGBA(source.Bounds())
	source.ReadPixels(pixels.Pix)
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := png.Encode(f, pixels); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// paneLabel is a pane body holding one line of text, with standard padding.
func paneLabel(id, text string) fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Percent(100), Height: fluidui.Percent(100), Padding: fluidui.AllEdges(14)},
		fluidui.NewText(text, fluidui.TextProps{}).ID(id+"-text")).ID(id)
}
