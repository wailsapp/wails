package main

import (
	"fmt"
	"reflect"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// dragTest drives real drags through the host's frame loop. One step runs per
// Update, so pointer events arrive between frames and the drag preview,
// rearrangement animation and painting run exactly as they do for a user.
type dragTest struct {
	ws     *fluidui.Workspace
	steps  []func(*fluidui.UI) error
	next   int
	Shot   string // frame name to capture after the next draw; cleared by the host
	Failed error
}

const dragFrames = 24

func newDragTest(ws *fluidui.Workspace) *dragTest {
	d := &dragTest{ws: ws}
	// Hover state: rest the pointer on the (unselected) Problems tab and capture.
	d.steps = append(d.steps, func(app *fluidui.UI) error {
		x, y, err := d.center(app, ws.TabID("problems"))
		if err == nil {
			app.PointerMove(x, y)
		}
		return err
	})
	for i := 0; i < 12; i++ {
		last := i == 11
		d.steps = append(d.steps, func(*fluidui.UI) error {
			if last {
				d.Shot = "hover.png"
			}
			return nil
		})
	}
	// Scenario 1: drag the Search tab out of the sidebar into the Editor group.
	d.drag(func(app *fluidui.UI) (sx, sy, ex, ey float64, err error) {
		if sx, sy, err = d.center(app, ws.TabID("search")); err == nil {
			ex, ey, err = d.center(app, ws.GroupID("editors"))
		}
		return
	}, "join")
	d.check("Search joined Editor's tab group", func() error {
		root := ws.Layout().Root
		if g := group(root, "editors"); g == nil || !reflect.DeepEqual(g.Tabs, []string{"editor", "search"}) {
			return fmt.Errorf("editors tabs = %v, want [editor search]", tabs(group(root, "editors")))
		}
		if g := group(root, "sidebar"); g == nil || !reflect.DeepEqual(g.Tabs, []string{"explorer"}) {
			return fmt.Errorf("sidebar tabs = %v, want [explorer]", tabs(group(root, "sidebar")))
		}
		return nil
	})
	// Scenario 2: drag the whole Preview group by its header under the Terminal group.
	d.drag(func(app *fluidui.UI) (sx, sy, ex, ey float64, err error) {
		if sx, sy, err = d.center(app, ws.GroupID("previews")+"::menu"); err == nil {
			sx -= 40
			b, ok := app.Bounds(ws.GroupID("panel"))
			if !ok {
				err = fmt.Errorf("panel group is not laid out")
			}
			ex, ey = b.X+b.W/2, b.Y+b.H-30 // inside the group edge zone, clear of the outer workspace edge
		}
		return
	}, "move")
	d.check("Preview group moved below the Terminal group", func() error {
		root := ws.Layout().Root
		prev := group(root, "previews")
		if prev == nil || !reflect.DeepEqual(prev.Tabs, []string{"preview"}) {
			return fmt.Errorf("previews = %v", tabs(prev))
		}
		parent := parentOf(root, "previews")
		if parent == nil || parent.Axis != fluidui.DockVertical || parent.First == nil || parent.First.ID != "panel" || parent.Second.ID != "previews" {
			return fmt.Errorf("previews is not directly below panel: %s", describe(parent))
		}
		if group(root, "work") != nil {
			return fmt.Errorf("emptied split %q survived", "work")
		}
		return nil
	})
	// Scenario 3: click "+" on the Editor group; a new tab is added and activated.
	d.steps = append(d.steps, func(app *fluidui.UI) error {
		x, y, err := d.center(app, ws.GroupID("editors")+"::add")
		if err != nil {
			return err
		}
		app.PointerMove(x, y)
		app.PointerDown(x, y)
		app.PointerUp(x, y)
		return nil
	})
	for i := 0; i < 45; i++ {
		last := i == 44
		d.steps = append(d.steps, func(*fluidui.UI) error {
			if last {
				d.Shot = "newtab.png"
			}
			return nil
		})
	}
	d.check("+ added a new active tab to the Editor group", func() error {
		g := group(ws.Layout().Root, "editors")
		if g == nil || len(g.Tabs) != 3 || !strings.HasPrefix(g.Active, "untitled-") {
			return fmt.Errorf("editors = %v active=%q", tabs(g), func() string {
				if g == nil {
					return ""
				}
				return g.Active
			}())
		}
		return nil
	})
	// Scenario 4: the header menu, with one of its actions pinned beside it.
	d.steps = append(d.steps, func(app *fluidui.UI) error {
		if err := ws.Pin("editor", fluidui.DockActionMaximize); err != nil {
			return err
		}
		x, y, err := d.center(app, ws.GroupID("editors")+"::menu")
		if err != nil {
			return err
		}
		app.PointerMove(x, y)
		app.PointerDown(x, y)
		app.PointerUp(x, y)
		return nil
	})
	d.wait(30, "menu.png")
	d.steps = append(d.steps, func(app *fluidui.UI) error { app.CloseSelect(); return nil })
	d.check("the pin is in the header", func() error {
		if !slices.Equal(ws.Pins("editor"), []string{fluidui.DockActionMaximize}) {
			return fmt.Errorf("pins = %v", ws.Pins("editor"))
		}
		return nil
	})
	// Scenario 5: float a group from its menu's action, stack a second, and redock.
	d.steps = append(d.steps, func(*fluidui.UI) error {
		if err := ws.ToggleFloat("terminal"); err != nil {
			return err
		}
		return ws.ToggleFloat("preview")
	})
	d.wait(45, "floats.png")
	d.steps = append(d.steps, func(*fluidui.UI) error { return ws.Redock("terminal") })
	d.wait(45, "redocked.png")
	d.check("the float went back to its place", func() error {
		if ws.Floating("terminal") || group(ws.Layout().Root, "panel") == nil {
			return fmt.Errorf("panel = %v", tabs(group(ws.Layout().Root, "panel")))
		}
		return nil
	})
	d.steps = append(d.steps, func(*fluidui.UI) error { return gpu.Termination })
	return d
}

// wait lets a few frames pass and captures the last of them.
func (d *dragTest) wait(frames int, shot string) {
	for i := 0; i < frames; i++ {
		last := i == frames-1
		d.steps = append(d.steps, func(*fluidui.UI) error {
			if last {
				d.Shot = shot
			}
			return nil
		})
	}
}

func describe(n *fluidui.DockNode) string {
	if n == nil {
		return "<nil>"
	}
	if n.Axis == "" {
		return n.ID + fmt.Sprint(n.Tabs)
	}
	return fmt.Sprintf("%s(%s %s, %s)", n.ID, n.Axis, describe(n.First), describe(n.Second))
}

func tabs(n *fluidui.DockNode) []string {
	if n == nil {
		return nil
	}
	return n.Tabs
}

func group(n *fluidui.DockNode, id string) *fluidui.DockNode {
	if n == nil {
		return nil
	}
	if n.ID == id {
		return n
	}
	if g := group(n.First, id); g != nil {
		return g
	}
	return group(n.Second, id)
}

func parentOf(n *fluidui.DockNode, id string) *fluidui.DockNode {
	if n == nil {
		return nil
	}
	if n.First != nil && n.First.ID == id || n.Second != nil && n.Second.ID == id {
		return n
	}
	if p := parentOf(n.First, id); p != nil {
		return p
	}
	return parentOf(n.Second, id)
}

func (d *dragTest) center(app *fluidui.UI, id string) (float64, float64, error) {
	b, ok := app.Bounds(id)
	if !ok || b.W <= 0 || b.H <= 0 {
		return 0, 0, fmt.Errorf("%s is not laid out", id)
	}
	return b.X + b.W/2, b.Y + b.H/2, nil
}

// drag queues press, dragFrames moves (one per frame, capturing mid-drag),
// a rest on the target, release, and a settle period longer than the landing.
func (d *dragTest) drag(plan func(*fluidui.UI) (sx, sy, ex, ey float64, err error), name string) {
	var sx, sy, ex, ey float64
	d.steps = append(d.steps, func(app *fluidui.UI) (err error) {
		if sx, sy, ex, ey, err = plan(app); err == nil {
			app.PointerDown(sx, sy)
		}
		return err
	})
	for i := 1; i <= dragFrames; i++ {
		t := float64(i) / dragFrames
		d.steps = append(d.steps, func(app *fluidui.UI) error {
			app.PointerMove(sx+(ex-sx)*t, sy+(ey-sy)*t)
			if i == 3 {
				d.Shot = name + "-lifted.png"
			}
			if i == dragFrames/2 {
				d.Shot = name + "-dragging.png"
			}
			return nil
		})
	}
	// Rest on the target: it settles, and the layout makes room.
	d.wait(60, name+"-settled.png")
	d.steps = append(d.steps, func(app *fluidui.UI) error { app.PointerUp(ex, ey); return nil })
	for i := 0; i < 45; i++ {
		last := i == 44
		d.steps = append(d.steps, func(*fluidui.UI) error {
			if last {
				d.Shot = name + "-dropped.png"
			}
			return nil
		})
	}
}

func (d *dragTest) check(what string, fn func() error) {
	d.steps = append(d.steps, func(*fluidui.UI) error {
		if err := fn(); err != nil {
			d.Failed = fmt.Errorf("%s: %w", what, err)
			return gpu.Termination
		}
		fmt.Println("ok:", what)
		return nil
	})
}

// Input is Game.ScriptedInput.
func (d *dragTest) Input(app *fluidui.UI) error {
	if d.next >= len(d.steps) {
		return gpu.Termination
	}
	step := d.steps[d.next]
	d.next++
	if err := step(app); err != nil {
		if err != gpu.Termination {
			d.Failed = err
		}
		return gpu.Termination
	}
	return nil
}
