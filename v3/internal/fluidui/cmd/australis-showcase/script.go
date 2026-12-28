package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// driver runs the app through its real input path, one step per frame:
// pointer clicks on widgets found by ID, waits for layout, assertions, and
// frame captures. It is the app's end-to-end test (-script DIR).
type driver struct {
	app       *showcaseApp
	dir       string
	steps     []func() error
	next      int
	shot      string
	failed    error
	passed    []string
	lastDelta float64
	frames    int // scripted frames run so far; the UI clock advances 1/60 s per frame
}

func newDriver(app *showcaseApp, dir string) *driver {
	d := &driver{app: app, dir: dir}
	d.wait(6)
	d.snap("01-initial.png")
	d.wait(2)
	d.script()
	return d
}

func (d *driver) script() {
	a := d.app
	// Sidebar: every demo opens on the right when its row is clicked.
	for _, s := range catalog {
		for _, dm := range s.Demos {
			dm := dm
			d.click(sidebarID + "::item:" + dm.ID)
			d.check("sidebar row opens "+dm.Title, func() error {
				if a.current != dm.ID || a.pages[dm.ID].Hidden || a.title.Text != dm.Title || a.sidebar.Selected() != dm.ID {
					return fmt.Errorf("current=%q selected=%q title=%q", a.current, a.sidebar.Selected(), a.title.Text)
				}
				for id, page := range a.pages {
					if id != dm.ID && !page.Hidden {
						return fmt.Errorf("page %s is still visible", id)
					}
				}
				return nil
			})
			d.wait(3)
			d.snap("demo-" + dm.ID + ".png")
		}
	}
	// Interactive showcase: widgets in the Preview tab respond to input.
	d.open("button")
	d.click("button-default")
	d.click("button-outline")
	d.check("buttons update their status", func() error { return d.text("button-status", "Pressed 2 times") })
	d.wait(2)
	d.snap("02-button-interacted.png")
	d.open("checkbox")
	d.check("Continue starts disabled", func() error { return d.disabled("checkbox-continue", true) })
	d.click("checkbox-terms")
	d.check("checkbox enables Continue", func() error { return d.disabled("checkbox-continue", false) })
	d.click("checkbox-text")
	d.check("clicking the label unchecks the checkbox", func() error { return d.disabled("checkbox-continue", true) })
	d.click("checkbox-text")
	d.check("clicking the label checks the checkbox", func() error { return d.disabled("checkbox-continue", false) })
	d.open("switch")
	d.click("switch-airplane")
	d.animatedSwitch()
	d.check("switch updates its label", func() error { return d.text("switch-status", "Airplane mode is on") })
	d.open("progress")
	d.click("progress-more")
	d.check("progress advances", func() error { return d.text("progress-value", "30%") })
	d.open("toggle")
	d.click("toggle-bold")
	d.check("toggle updates its label", func() error { return d.text("toggle-status", "Bold is on") })
	d.wait(2)
	d.snap("03-forms-and-display.png")

	d.mapAndPDF()
	d.textareas()
	d.overlays()
	d.accordion()
	d.iconDemos()
	d.dropdowns()

	// Code tab: the Go source of the open demo.
	d.open("button")
	d.click("page-button::tabs::tab:code")
	d.slidingHighlight("page-button::tabs::tab:preview", "page-button::tabs::tab:code")
	d.check("Code tab shows the demo's Go source", func() error {
		w, ok := a.ui.Lookup("page-button::code")
		if !ok || !strings.Contains(w.Text, "func demoButton() fluidui.Element") || !strings.Contains(w.Text, "fluidui.NewButton(") {
			return fmt.Errorf("code widget text: %.60q", w.Text)
		}
		want, err := sourceOf(demoButton)
		if err != nil || strings.ReplaceAll(strings.TrimSpace(want), "\t", "    ") != w.Text {
			return fmt.Errorf("code differs from demos.go source: %v", err)
		}
		return nil
	})
	d.snap("04-code-tab.png")
	d.click("page-button::tabs::tab:preview")
	d.wait(2)

	// Sidebar collapse with the macOS sidebar button.
	d.open("slider")
	d.wait(2)
	d.snap("05-slider-expanded.png")
	d.click("sidebar-toggle")
	d.wait(5)
	d.check("sidebar slides: mid-flight it is partly open and never overlaps the content", func() error {
		side, _ := a.ui.Bounds(sidebarID)
		content, _ := a.ui.Bounds("content")
		if side.W <= 1 || side.W >= 231 {
			return fmt.Errorf("sidebar width %.1f is not mid-slide", side.W)
		}
		if content.X < side.X+side.W-0.5 {
			return fmt.Errorf("content starts at %.1f under the sidebar edge %.1f", content.X, side.X+side.W)
		}
		pages, _ := a.ui.Bounds("pages")
		if pages.X+pages.W < content.X+content.W-1 || pages.W > content.W+1 {
			return fmt.Errorf("page area %+v did not follow content %+v mid-slide", pages, content)
		}
		return nil
	})
	d.snap("05b-sidebar-sliding.png")
	d.wait(19) // the content area takes the freed space
	d.check("sidebar collapses", func() error {
		if !a.sidebar.Collapsed() {
			return fmt.Errorf("not collapsed")
		}
		if b, ok := a.ui.Bounds("content"); !ok || b.X > 1 {
			return fmt.Errorf("content did not take the freed space: %+v", b)
		}
		return nil
	})
	d.snap("06-sidebar-collapsed.png")
	d.click("sidebar-toggle")
	d.wait(24)
	d.check("sidebar expands again", func() error {
		if a.sidebar.Collapsed() {
			return fmt.Errorf("still collapsed")
		}
		return nil
	})

	// ⌘B toggles the sidebar from the keyboard.
	d.steps = append(d.steps, func() error {
		a.ui.KeyDownWithModifiers(fluidui.KeyB, fluidui.Modifiers{Meta: true})
		return nil
	}, func() error { return nil })
	d.check("⌘B collapses the sidebar", func() error {
		if !a.sidebar.Collapsed() {
			return fmt.Errorf("⌘B did not collapse the sidebar")
		}
		return nil
	})
	d.steps = append(d.steps, func() error {
		a.ui.KeyDownWithModifiers(fluidui.KeyB, fluidui.Modifiers{Meta: true})
		return nil
	}, func() error { return nil })
	d.check("⌘B expands it again", func() error {
		if a.sidebar.Collapsed() {
			return fmt.Errorf("⌘B did not expand the sidebar")
		}
		return nil
	})
	d.wait(2)

	// Dark mode from the toolbar.
	d.click("theme-toggle")
	d.wait(4)
	d.check("dark mode applies", func() error {
		if !a.dark {
			return fmt.Errorf("dark flag not set")
		}
		return nil
	})
	d.snap("07-dark.png")
	d.done()
}

// mapAndPDF drives the Map and PDF viewer demos through their own controls.
func (d *driver) mapAndPDF() {
	d.open("map")
	d.wait(30)
	d.snap("30-map.png")
	d.click("map-zoom-in")
	d.wait(40)
	d.check("zooming the map reports a new viewport", func() error {
		w, ok := d.app.ui.Lookup("map-status")
		if !ok || !strings.Contains(w.Text, "zoom") {
			return fmt.Errorf("status %q", w.Text)
		}
		return nil
	})
	d.click("map-fly-sydney")
	d.wait(60)
	d.check("flying to Sydney recentres the map", func() error {
		w, _ := d.app.ui.Lookup("map-status")
		if !strings.Contains(w.Text, "-33.") {
			return fmt.Errorf("status %q", w.Text)
		}
		return nil
	})
	d.snap("31-map-sydney.png")

	d.open("pdf")
	d.wait(90) // pages rasterise on a worker goroutine
	d.snap("32-pdf.png")
	label := func(want string) error {
		w, ok := d.app.ui.Lookup("pdf-viewer::page-label")
		if !ok || w.Text != want {
			return fmt.Errorf("page label %q, want %q", w.Text, want)
		}
		return nil
	}
	d.check("the PDF opens on page 1 of 3", func() error { return label("Page 1 of 3") })
	d.click("pdf-viewer::next")
	d.wait(90)
	d.check("Next shows page 2", func() error { return label("Page 2 of 3") })
	d.snap("33-pdf-page2.png")
}

// overlays opens the modal and popup demos through real clicks and checks
// each reports itself open, then closes it again.
func (d *driver) overlays() {
	a := d.app
	open := func(page, trigger, overlay string) {
		d.open(page)
		d.wait(2)
		d.click(trigger)
		d.wait(20)
		d.check(page+" opens", func() error {
			w, ok := a.ui.Lookup(overlay)
			if !ok || !w.Open {
				return fmt.Errorf("%s is not open", overlay)
			}
			return nil
		})
		d.snap("20-" + page + "-open.png")
		d.steps = append(d.steps, func() error { return a.ui.CloseOverlay(overlay) }, func() error { return nil })
		d.wait(20)
	}
	open("dialog", "dialog-open", "dialog-overlay")
	open("alert-dialog", "alertdialog-open", "alertdialog-overlay")
	open("sheet", "sheet-open", "sheet-overlay")
	open("popover", "popover-open", "popover-overlay")
	d.open("toast")
	d.wait(40)
	d.click("toast-show")
	d.wait(20)
	d.snap("21-toast.png")
	d.check("a toast appears", func() error {
		if len(demoToaster.State()) == 0 {
			return fmt.Errorf("no toast is showing")
		}
		return nil
	})
}

// textareas checks that a Textarea keeps its size unless Resizable is set, and
// that a resizable one keeps the height it was dragged to.
func (d *driver) textareas() {
	a := d.app
	d.open("textarea")
	d.wait(2)
	drag := func(id string, dy float64) {
		var h0 float64
		d.steps = append(d.steps, func() error {
			b, ok := a.ui.Bounds(id)
			if !ok {
				return fmt.Errorf("no %s", id)
			}
			h0 = b.H
			x, y := b.X+b.W-6, b.Y+b.H-6
			a.ui.PointerMove(x, y)
			a.ui.PointerDown(x, y)
			a.ui.PointerMove(x, y+dy/2)
			a.ui.PointerMove(x, y+dy)
			a.ui.PointerUp(x, y+dy)
			return nil
		}, func() error { return nil }, func() error { return nil })
		d.check("drag result for "+id, func() error { d.lastDelta = 0; b, _ := a.ui.Bounds(id); d.lastDelta = b.H - h0; return nil })
	}
	drag("textarea-message", 60)
	d.check("a default textarea does not resize", func() error {
		if d.lastDelta != 0 {
			return fmt.Errorf("height changed by %.1f", d.lastDelta)
		}
		return nil
	})
	drag("textarea-notes", -20) // upward: the window edge limits downward drags in this size
	d.wait(3)
	d.check("a Resizable textarea follows its dragged grip and keeps that height", func() error {
		b, _ := a.ui.Bounds("textarea-notes")
		d.lastDelta = b.H - 90
		if d.lastDelta > -15 || d.lastDelta < -25 {
			return fmt.Errorf("height changed by %.1f", d.lastDelta)
		}
		return nil
	})
	// Dragging down must carry the card with it on the same frame.
	drag("textarea-notes", 40)
	d.check("the card grows with the textarea in real time (no overlap of its border)", func() error {
		ta, _ := a.ui.Bounds("textarea-notes")
		card, _ := a.ui.Bounds("page-textarea::preview")
		if ta.Y+ta.H > card.Y+card.H {
			return fmt.Errorf("textarea bottom %.1f is past the card bottom %.1f", ta.Y+ta.H, card.Y+card.H)
		}
		return nil
	})
	d.snap("05a-textareas.png")
	d.open("toggle")
	d.wait(3)
	d.snap("15-toggle-tones.png")
	d.open("badge")
	d.wait(3)
	d.snap("16-badges.png")
	d.open("alert")
	d.wait(3)
	d.snap("17-alerts.png")
}

// animatedSwitch checks the Switch thumb really animates: shortly after the
// click its checked amount is strictly between 0 and 1 and rising, and it then
// settles exactly at 1. It saves a mid-flight frame.
func (d *driver) animatedSwitch() {
	var first float64
	d.wait(1)
	d.check("switch thumb is mid-flight after the click", func() error {
		p, ok := d.app.ui.InteractionProgress("switch-airplane")
		if !ok || p.Checked <= 0 || p.Checked >= 1 {
			return fmt.Errorf("checked amount %.3f is not strictly between 0 and 1", p.Checked)
		}
		first = p.Checked
		return nil
	})
	d.snap("08-switch-mid.png")
	d.wait(2)
	d.check("switch thumb keeps moving towards on", func() error {
		p, _ := d.app.ui.InteractionProgress("switch-airplane")
		if p.Checked <= first {
			return fmt.Errorf("thumb stalled: %.3f after %.3f", p.Checked, first)
		}
		return nil
	})
	d.wait(40)
	d.check("switch thumb settles on", func() error {
		if p, _ := d.app.ui.InteractionProgress("switch-airplane"); p.Checked != 1 {
			return fmt.Errorf("checked amount %.4f, want 1", p.Checked)
		}
		return nil
	})
}

// slidingHighlight checks the Tabs highlight slides: mid-animation its
// rectangle lies strictly between the two tabs, and it ends on the new tab.
func (d *driver) slidingHighlight(from, to string) {
	var start float64
	d.wait(1)
	d.check("tab highlight is mid-slide after the click", func() error {
		a, _ := d.app.ui.Bounds(from)
		b, _ := d.app.ui.Bounds(to)
		hl, ok := d.app.ui.SelectionIndicator(to)
		if !ok {
			return fmt.Errorf("%s has no selection highlight", to)
		}
		pa, _ := d.app.ui.Lookup(from)
		pb, _ := d.app.ui.Lookup(to)
		if hl.X <= pa.Bounds.X || hl.X >= pb.Bounds.X {
			return fmt.Errorf("highlight x=%.2f is not between the tabs (%.2f .. %.2f)", hl.X, pa.Bounds.X, pb.Bounds.X)
		}
		_, _ = a, b
		start = hl.X
		return nil
	})
	d.snap("09-tabs-mid-slide.png")
	d.wait(2)
	d.check("tab highlight keeps sliding right", func() error {
		hl, _ := d.app.ui.SelectionIndicator(to)
		if hl.X <= start {
			return fmt.Errorf("highlight stalled: %.2f after %.2f", hl.X, start)
		}
		return nil
	})
	d.wait(40)
	d.check("tab highlight lands on the new tab", func() error {
		hl, _ := d.app.ui.SelectionIndicator(to)
		w, _ := d.app.ui.Lookup(to)
		if d := hl.X - w.Bounds.X; d < -.01 || d > .01 {
			return fmt.Errorf("highlight x=%.3f, tab x=%.3f", hl.X, w.Bounds.X)
		}
		return nil
	})
}

// accordion checks the items stack in one column, that opening one animates
// and swaps the open item, and saves frames before and after.
func (d *driver) accordion() {
	a := d.app
	d.open("accordion")
	d.wait(30)
	d.check("accordion items stack in one column", func() error {
		first, ok1 := a.ui.Bounds("accordion-demo::one::trigger")
		second, ok2 := a.ui.Bounds("accordion-demo::two::trigger")
		if !ok1 || !ok2 || second.Y < first.Y+first.H-.5 || second.X != first.X {
			return fmt.Errorf("first %+v, second %+v", first, second)
		}
		body, _ := a.ui.Lookup("accordion-demo::one::content")
		if body.Hidden {
			return fmt.Errorf("the first item should start open")
		}
		return nil
	})
	d.check("an open accordion item's content sits directly under its trigger", func() error {
		trigger, _ := a.ui.Bounds("accordion-demo::one::trigger")
		content, _ := a.ui.Bounds("accordion-demo::one::content")
		if gap := content.Y - (trigger.Y + trigger.H); gap < -.5 || gap > .5 {
			return fmt.Errorf("%.1f px between trigger and content", gap)
		}
		return nil
	})
	d.snap("10-accordion-icons.png")
	d.click("accordion-demo::two::trigger")
	d.wait(30)
	d.check("opening an item shows its content and closes the other", func() error {
		one, _ := a.ui.Lookup("accordion-demo::one::content")
		two, _ := a.ui.Lookup("accordion-demo::two::content")
		if two.Hidden || !one.Hidden {
			return fmt.Errorf("one hidden=%v, two hidden=%v", one.Hidden, two.Hidden)
		}
		return nil
	})
	d.snap("11-accordion-second-open.png")
}

// dropdowns opens the demo menu with every entrance style: shortly after the
// click the menu is strictly between closed and open (except none), it settles
// fully open, and closing animates too. A frame is saved mid-entrance.
func (d *driver) dropdowns() {
	a := d.app
	d.open("dropdown-menu")
	d.wait(30)
	for _, style := range fluidui.PopupAnimations() {
		style := style
		d.click("menu-style::" + string(style))
		d.wait(2)
		d.click("menu-trigger")
		d.wait(1)
		d.check("dropdown ("+string(style)+") enters", func() error {
			amount, ok := a.ui.PopupPresence("menu-trigger")
			if !ok {
				return fmt.Errorf("the menu did not open")
			}
			if style == fluidui.PopupNone {
				if amount != 1 {
					return fmt.Errorf("none should be open at once, got %.3f", amount)
				}
				return nil
			}
			if amount <= 0 || amount >= 1 {
				return fmt.Errorf("presence %.3f is not strictly between 0 and 1", amount)
			}
			return nil
		})
		d.snap("13-dropdown-" + string(style) + "-mid.png")
		d.wait(30)
		d.check("dropdown ("+string(style)+") settles open", func() error {
			if amount, _ := a.ui.PopupPresence("menu-trigger"); amount != 1 {
				return fmt.Errorf("presence %.4f, want 1", amount)
			}
			return nil
		})
		if style == fluidui.PopupSlideFade {
			d.snap("14-dropdown-open.png")
		}
		d.steps = append(d.steps, func() error { a.ui.KeyDown(fluidui.KeyEscape, false); return nil }, func() error { return nil })
		d.check("dropdown ("+string(style)+") closes", func() error {
			amount, ok := a.ui.PopupPresence("menu-trigger")
			if style == fluidui.PopupNone {
				if ok {
					return fmt.Errorf("none should close at once, still at %.3f", amount)
				}
				return nil
			}
			if !ok || amount <= 0 || amount >= 1 {
				return fmt.Errorf("closing presence %.3f (visible=%v) is not mid-flight", amount, ok)
			}
			return nil
		})
		d.wait(30)
	}
}

// iconDemos saves settled frames of the demos that show icons.
func (d *driver) iconDemos() {
	for _, id := range []string{"button", "toggle-group", "tabs"} {
		id := id
		d.open(id)
		d.wait(30)
		d.snap("12-icons-" + id + ".png")
	}
}

func (d *driver) open(id string) { d.click(sidebarID + "::item:" + id) }

func (d *driver) center(id string) (x, y float64, err error) {
	b, ok := d.app.ui.Bounds(id)
	if !ok || b.W <= 0 || b.H <= 0 {
		return 0, 0, fmt.Errorf("%s is not laid out (%+v)", id, b)
	}
	return b.X + b.W/2, b.Y + b.H/2, nil
}

func (d *driver) click(id string) {
	if strings.HasPrefix(id, sidebarID+"::item:") {
		// The sidebar list is longer than the window: bring the row into view
		// the way a user would, by scrolling the list, before pressing it.
		scroll := sidebarID + "::scroll"
		d.steps = append(d.steps,
			func() error { return d.app.ui.ScrollTo(scroll, 0, 0) },
			func() error {
				_, y, err := d.center(id)
				if err != nil {
					return err
				}
				return d.app.ui.ScrollTo(scroll, 0, max(0, y-300))
			},
			func() error { return nil })
	}
	d.steps = append(d.steps, func() error {
		x, y, err := d.center(id)
		if err != nil {
			return err
		}
		d.app.ui.PointerMove(x, y)
		d.app.ui.PointerDown(x, y)
		d.app.ui.PointerUp(x, y)
		return nil
	}, func() error { return nil }) // one idle frame so the click is processed
}

func (d *driver) wait(n int) {
	for i := 0; i < n; i++ {
		d.steps = append(d.steps, func() error { return nil })
	}
}

func (d *driver) snap(name string) {
	d.steps = append(d.steps, func() error { d.shot = name; return nil }, func() error { return nil })
}

func (d *driver) check(what string, fn func() error) {
	d.steps = append(d.steps, func() error {
		if err := fn(); err != nil {
			return fmt.Errorf("%s: %w", what, err)
		}
		d.passed = append(d.passed, what)
		return nil
	})
}

func (d *driver) done() { d.steps = append(d.steps, func() error { return gpu.Termination }) }

func (d *driver) text(id, want string) error {
	w, ok := d.app.ui.Lookup(id)
	if !ok || w.Text != want {
		return fmt.Errorf("%s text = %q, want %q", id, w.Text, want)
	}
	return nil
}

func (d *driver) disabled(id string, want bool) error {
	w, ok := d.app.ui.Lookup(id)
	if !ok || w.Disabled != want {
		return fmt.Errorf("%s disabled = %v, want %v", id, w != nil && w.Disabled, want)
	}
	return nil
}

// Input is Game.ScriptedInput: it runs the next step.
// clock is Game.UIClock: animation time follows scripted frames, not wall time.
func (d *driver) clock() time.Duration { return time.Duration(d.frames) * time.Second / 60 }

func (d *driver) Input(*fluidui.UI) error {
	d.frames++
	if d.failed != nil || d.next >= len(d.steps) {
		return gpu.Termination
	}
	step := d.steps[d.next]
	d.next++
	if err := step(); err != nil {
		if err != gpu.Termination {
			d.failed = err
		}
		return gpu.Termination
	}
	return nil
}

// observe saves the requested frame after it has been drawn.
func (d *driver) observe(image func() *gpu.Image) {
	if d.shot == "" || d.failed != nil {
		return
	}
	name := d.shot
	d.shot = ""
	if err := savePNG(image(), filepath.Join(d.dir, name)); err != nil {
		d.failed = err
	}
}

func (d *driver) result() error {
	if d.failed != nil {
		return fmt.Errorf("script: %w", d.failed)
	}
	if d.next < len(d.steps) {
		return fmt.Errorf("script stopped after %d of %d steps", d.next, len(d.steps))
	}
	for _, p := range d.passed {
		fmt.Println("ok:", p)
	}
	return nil
}
