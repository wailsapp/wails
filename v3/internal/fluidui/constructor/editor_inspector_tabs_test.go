package constructor

import (
	"cmp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// inspectorStrip is the Inspector's tabs as they are placed, in order.
func inspectorStrip(e *Editor) (tabs []string, at []fluidui.Rect) {
	for _, w := range e.UI.Inspect() {
		if tab, ok := strings.CutPrefix(w.ID, "inspector:tab:"); ok {
			tabs, at = append(tabs, tab), append(at, w.Bounds)
		}
	}
	return tabs, at
}

func TestInspectorTabsStayWhereTheyAre(t *testing.T) {
	skipSlow(t)
	view := editorFixture(t)
	view.SetPath("main" + viewdoc.ViewFileSuffix)
	component, _ := wizardFixture(t)
	pressWidget(t, component, wizardNext)
	pressWidget(t, component, wizardNext)
	for name, e := range map[string]*Editor{"constructor.json": editorFixture(t), "a view": view, "a component": component} {
		layoutEditor(t, e, fluidui.Rect{W: 1440, H: 900})
		e.inspectorDirty = true
		e.Tick()
		tabs, first := inspectorStrip(e)
		if len(tabs) < 5 {
			t.Fatalf("%s: tabs %v", name, tabs)
		}
		for i, box := range first {
			if box.W != first[0].W || box.Y != first[0].Y || i > 0 && box.X < first[i-1].X+first[i-1].W {
				t.Fatalf("%s: %s is at %+v, the first at %+v", name, tabs[i], box, first[0])
			}
		}
		for _, tab := range tabs {
			editorClick(t, e, "inspector:tab:"+tab)
			if err := e.UI.Layout(e.bounds); err != nil {
				t.Fatal(err)
			}
			if cmp.Or(e.inspectorTab, tabs[0]) != tab || !editorInfo(e, "inspector:tab:"+tab).Checked {
				t.Fatalf("%s: a press on %s left it on %s", name, tab, e.inspectorTab)
			}
			if _, now := inspectorStrip(e); !slices.Equal(now, first) {
				t.Fatalf("%s: on %s the tabs are at %+v, and were at %+v", name, tab, now, first)
			}
			if title := editorInfo(e, inspectorTabTitle); title.Text != tab || title.Bounds.Y < first[0].Y+first[0].H {
				t.Fatalf("%s: on %s the heading is %q at %+v", name, tab, title.Text, title.Bounds)
			}
			if w, _ := e.UI.Lookup("inspector:tab:" + tab); w.Text != tab || w.Tooltip != tab {
				t.Fatalf("%s: %s is named %q, with the tooltip %q", name, tab, w.Text, w.Tooltip)
			}
		}
	}
}

func TestTheInspectorsHighlightSlidesBetweenTabs(t *testing.T) {
	e := editorFixture(t)
	editorClick(t, e, "design-hit:heading")
	from := editorBounds(t, e, "inspector:tab:Properties")
	if box, _ := e.inspectorHighlight(time.Now()); box != from {
		t.Fatalf("it starts at %+v, off the tab at %+v", box, from)
	}
	editorClick(t, e, "inspector:tab:Motion")
	to := editorBounds(t, e, "inspector:tab:Motion")
	start := e.tabSlide.since
	if box, _ := e.inspectorHighlight(start); box != from {
		t.Fatalf("it sets off from %+v, not %+v", box, from)
	}
	if box, _ := e.inspectorHighlight(start.Add(tabSlideTime / 2)); box.X <= from.X || box.X >= to.X || box.W != to.W {
		t.Fatalf("half way it is at %+v, between %+v and %+v", box, from, to)
	}
	if !e.tabSlide.moving(start.Add(tabSlideTime/2), false) || e.NextTick() < 0 {
		t.Fatal("nothing asks for the frames it moves in")
	}
	if box, _ := e.inspectorHighlight(start.Add(tabSlideTime)); box != to || e.tabSlide.moving(start.Add(tabSlideTime), false) {
		t.Fatalf("it ends at %+v, not %+v", box, to)
	}
	// With motion reduced it is there at once.
	editorClick(t, e, "inspector:tab:Properties")
	if e.tabSlide.moving(e.tabSlide.since, true) {
		t.Fatal("it moves with motion reduced")
	}
	if box, _ := e.inspectorHighlight(e.tabSlide.since); box != from {
		t.Fatalf("it is at %+v, not %+v", box, from)
	}
}

// The tabs under Fill are placed as the strip's are, and stay three across.
func TestTheFillTabsStayAcrossTheStylePanel(t *testing.T) {
	e := editorFixture(t)
	editorClick(t, e, "design-hit:heading")
	editorClick(t, e, "inspector:tab:Style")
	if err := e.UI.Layout(e.bounds); err != nil {
		t.Fatal(err)
	}
	var across []fluidui.Rect
	for _, w := range e.UI.Inspect() {
		if strings.HasPrefix(w.ID, "inspector:fill:tab:") {
			across = append(across, w.Bounds)
		}
	}
	if len(across) != 3 || across[0].Y != across[2].Y || across[1].X < across[0].X+across[0].W || across[2].X < across[1].X+across[1].W {
		t.Fatalf("the Fill tabs are at %+v", across)
	}
}

// What the Library shows is chosen in its header, and its search has the panel's width.
func TestTheLibrarysViewIsInItsHeader(t *testing.T) {
	e := editorFixture(t)
	for _, size := range []fluidui.Rect{{W: 1440, H: 900}, {W: 1100, H: 700}} {
		layoutEditor(t, e, size)
		e.Tick()
		view := editorInfo(e, panelViewID("library")).Bounds
		search := editorInfo(e, "editor:search").Bounds
		if view.W <= 0 || view.Y >= search.Y {
			t.Fatalf("at %v the view is %+v and the search %+v", size, view, search)
		}
		if b, _ := e.Workspace.ContentBounds("library"); search.W != b.W-24 {
			t.Fatalf("at %v the search is %+v in a panel %+v", size, search, b)
		}
	}
}
