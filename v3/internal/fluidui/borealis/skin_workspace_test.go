package borealis

import (
	"fmt"
	"image/color"
	"math"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

func TestWorkspaceDocumentActionsRetainContentAndIcons(t *testing.T) {
	workspace, err := fluidui.NewDockWorkspace([]fluidui.DockPanel{
		{ID: "schema", Title: "Schema", Icon: lucide.Database, Unclosable: true, Content: fluidui.NewText("Tables", fluidui.TextProps{Truncate: true}).ID("schema-body")},
		{ID: "query", Title: "Query.sql", Icon: lucide.FileCode, Content: fluidui.NewTextarea(fluidui.TextareaProps{Value: "select 1"}).ID("query-editor")},
	}, fluidui.DockLayout{Version: 1, Root: fluidui.TabGroup("documents", "query", "schema", "query")})
	if err != nil {
		t.Fatal(err)
	}
	app := fluidui.NewUI()
	app.SetSkin(Skin())
	app.ReducedMotion = true
	app.MeasureWidget = func(w *fluidui.Widget) (float64, float64) { return float64(len(w.Text))*7 + 24, 32 }
	added := 0
	chrome := WorkspaceChrome()
	chrome.NewTab = func(group string) {
		added++
		id := fmt.Sprintf("query-%d", added)
		if err := workspace.AddPanel(fluidui.DockPanel{ID: id, Title: id, Icon: lucide.FileCode, Content: fluidui.NewTextarea(fluidui.TextareaProps{}).ID(id + "-editor")}, fluidui.DockTarget{Node: group, Edge: fluidui.DockCenter, Index: -1}); err != nil {
			t.Fatal(err)
		}
	}
	if err := workspace.Mount(app, fluidui.DockMountOptions{ID: "workspace", Chrome: chrome}); err != nil {
		t.Fatal(err)
	}
	layout := func() {
		t.Helper()
		if err := app.Layout(fluidui.Rect{W: 900, H: 480}); err != nil {
			t.Fatal(err)
		}
	}
	activate := func(id string) {
		t.Helper()
		bounds, ok := app.Bounds(id)
		if !ok || bounds.W <= 0 {
			t.Fatalf("missing action %q", id)
		}
		app.PointerDown(bounds.X+bounds.W/2, bounds.Y+bounds.H/2)
		app.PointerUp(bounds.X+bounds.W/2, bounds.Y+bounds.H/2)
		layout()
	}
	workspace.SetTabClose(true)
	layout()
	queryTab, _ := app.Lookup(workspace.PanelTabID("query"))
	if queryTab.Icons.Leading != lucide.FileCode {
		t.Fatal("workspace discarded the document icon")
	}
	pinnedClose, ok := app.Lookup(workspace.PanelTabID("schema") + "::tabx")
	if !ok || !pinnedClose.Hidden {
		t.Fatal("unclosable document exposes a close action")
	}
	if err := app.Focus("query-editor"); err != nil {
		t.Fatal(err)
	}
	app.TextInput(";")
	editor, _ := app.Lookup("query-editor")
	edited := editor.Text
	activate(queryTab.ID + "::tabx")
	if len(workspace.Layout().Hidden) != 1 || workspace.Layout().Root.Active != "schema" {
		t.Fatal("tab close did not hide that document and select its neighbour")
	}
	if err := workspace.Reopen("query"); err != nil {
		t.Fatal(err)
	}
	layout()
	if current, _ := app.Lookup("query-editor"); current != editor || current.Text != edited {
		t.Fatal("closing and reopening replaced edited document content")
	}
	if err := app.Focus(queryTab.ID); err != nil {
		t.Fatal(err)
	}
	app.KeyDown(fluidui.KeyHome, false)
	if workspace.Layout().Root.Active != "schema" {
		t.Fatal("document tabs lost keyboard selection")
	}
	listID := queryTab.Parent
	groupID := strings.TrimSuffix(listID, "::list")
	activate(groupID + "::add")
	if added != 1 || workspace.Layout().Root.Active != "query-1" {
		t.Fatal("new-tab action did not add and select a document in its group")
	}
	newTab, _ := app.Lookup(workspace.PanelTabID("query-1"))
	if newTab == nil || newTab.Icons.Leading != lucide.FileCode {
		t.Fatal("runtime document lost its icon")
	}
	if err := workspace.Dock("query-1", fluidui.DockTarget{Node: "documents", Edge: fluidui.DockBottom}); err != nil {
		t.Fatal(err)
	}
	layout()
	if after, _ := app.Lookup(workspace.PanelTabID("query-1")); after != newTab || after.Icons.Leading != lucide.FileCode {
		t.Fatal("docking replaced the tab or its icon")
	}
}

type workspacePaintGPU struct {
	*actionContentGPU
	points  [][2]float64
	inks    []color.NRGBA
	strokes int
}

func (g *workspacePaintGPU) Polygon(points [][2]float64, ink color.Color) {
	g.actionContentGPU.Polygon(points, ink)
	g.points = append(g.points, points...)
	g.inks = append(g.inks, color.NRGBAModel.Convert(ink).(color.NRGBA))
}

func TestWorkspaceDocumentSelectionUsesSharedMotion(t *testing.T) {
	for _, theme := range []fluidui.Theme{Light(), Dark()} {
		for _, amount := range []float64{0, .5, 1} {
			gpu := &workspacePaintGPU{actionContentGPU: &actionContentGPU{opacity: 1}}
			renderer, err := fluidui.NewGPURenderer(uihost.Key{}, 300, 100, 1, theme, gpu)
			if err != nil {
				t.Fatal(err)
			}
			tab := &fluidui.Widget{ID: "tab", Bounds: fluidui.Rect{W: 180, H: 31}, Text: "Query.sql", Icons: fluidui.IconSlots{Leading: lucide.FileCode}}
			PaintWorkspaceTab(renderer, tab, fluidui.ControlState{State: fluidui.State{Checked: true, Disabled: true, DisabledProgress: &amount, Progress: &fluidui.InteractionProgress{Checked: amount}}})
			renderer.Close()
			if amount == 0 {
				if len(gpu.fills) != 0 {
					t.Fatal("unselected tab painted a document pill")
				}
			} else if len(gpu.fills) != 1 || gpu.fills[0].ink != Mix(theme.Card, theme.Ring, .16) || math.Abs(gpu.fills[0].opacity-amount*(1-.55*amount)) > 1e-9 {
				t.Fatal("document surface did not follow the shared selection and disabled transitions")
			}
			for _, call := range append(gpu.labels, gpu.icons...) {
				if math.Abs(call.opacity-(1-.55*amount)) > 1e-9 {
					t.Fatal("document label/icon did not follow the shared disabled transition")
				}
			}
		}
	}
}

func (g *workspacePaintGPU) Line(_ [][2]float64, _ float64, _ color.Color) { g.strokes++ }

func TestWorkspaceDocumentTabPaintUsesThemeAndClippedContent(t *testing.T) {
	for _, theme := range []fluidui.Theme{Light(), Dark()} {
		for _, width := range []float64{4, 38, 110, 220} {
			gpu := &workspacePaintGPU{actionContentGPU: &actionContentGPU{opacity: 1}}
			renderer, err := fluidui.NewGPURenderer(uihost.Key{}, 300, 100, 1, theme, gpu)
			if err != nil {
				t.Fatal(err)
			}
			// The dock reserves room this way when tabs have a close button.
			room := &fluidui.FlexStyle{Padding: fluidui.Edges{Right: 22}}
			tab := &fluidui.Widget{ID: "tab", Bounds: fluidui.Rect{X: 10, Y: 20, W: width, H: 31}, Text: "Query 日本語 document.sql", Icons: fluidui.IconSlots{Leading: lucide.FileCode}, Flex: room}
			PaintWorkspaceTab(renderer, tab, fluidui.ControlState{State: fluidui.State{Checked: true, Focused: true}})
			renderer.Close()
			// The pill's own edge, and the focus ring around it.
			if len(gpu.fills) != 1 || gpu.fills[0].ink != Mix(theme.Card, theme.Ring, .16) || len(gpu.borders) != 2 || gpu.borders[1].ink != theme.Ring {
				t.Fatal("document tab lost its themed surface or keyboard focus")
			}
			for _, point := range gpu.points {
				if math.IsNaN(point[0]) || math.IsNaN(point[1]) || math.IsInf(point[0], 0) || math.IsInf(point[1], 0) {
					t.Fatal("narrow document tab produced invalid geometry")
				}
			}
			if width <= 54 && (len(gpu.labels) != 0 || len(gpu.icons) != 0) {
				t.Fatal("narrow tab painted content over its close action")
			}
			if width > 54 {
				if len(gpu.icons) != 1 || gpu.icons[0].glyph != lucide.FileCode {
					t.Fatal("document icon was not painted")
				}
				for _, label := range gpu.labels {
					if label.bounds.X < tab.Bounds.X+8 || label.bounds.X+label.bounds.W > tab.Bounds.X+width-room.Padding.Right {
						t.Fatalf("label overlaps document actions: %+v", label)
					}
				}
			}
		}
	}
}

func TestWorkspaceInactiveTabsStayQuietUntilHovered(t *testing.T) {
	for _, theme := range []fluidui.Theme{Light(), Dark()} {
		for _, hovered := range []bool{false, true} {
			gpu := &workspacePaintGPU{actionContentGPU: &actionContentGPU{opacity: 1}}
			renderer, err := fluidui.NewGPURenderer(uihost.Key{}, 300, 100, 1, theme, gpu)
			if err != nil {
				t.Fatal(err)
			}
			tab := &fluidui.Widget{ID: "tab", Bounds: fluidui.Rect{W: 180, H: 31}, Text: "Query.sql"}
			PaintWorkspaceTab(renderer, tab, fluidui.ControlState{State: fluidui.State{Hovered: hovered}})
			renderer.Close()
			if !hovered && (len(gpu.fills) != 0 || len(gpu.borders) != 0) {
				t.Fatal("inactive tabs compete with the active document pill")
			}
			if hovered != (len(gpu.fills) == 1) {
				t.Fatal("inactive tab hover feedback missing or visible while idle")
			}
		}
	}
}
