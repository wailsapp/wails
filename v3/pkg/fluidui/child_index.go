package fluidui

// childIndex answers children() from one scan of the widgets instead of a scan per call, for
// the walks that ask it for every widget (layout and drawing): without it they cost the number
// of widgets squared. It is used only while on (withChildIndex), built anew for each walk, and
// rebuilt during one when the widgets were added, removed or reordered (widgetsGen). Code that
// changes a widget's Parent or the order of the widgets in place during a walk must bump
// widgetsGen.
type childIndex struct {
	on    int
	valid bool
	gen   uint64
	n     int
	of    map[string][]*Widget
	// builds counts the scans, for tests of how often a walk makes one.
	builds int
}

func (ui *UI) withChildIndex(walk func()) {
	ui.childIndexOn()
	defer ui.childIndexOff()
	walk()
}

// childIndexOn starts a walk that uses the index. The outermost one starts from a new index,
// so what changed between walks (a Parent or an order set in place) is always seen.
func (ui *UI) childIndexOn() {
	if ui.kids.on == 0 {
		ui.kids.valid = false
	}
	ui.kids.on++
}

func (ui *UI) childIndexOff() { ui.kids.on-- }

// indexedChildrenOf is children(parent) from the index: in the order of the widgets, the
// dialog close buttons last. The slice is the caller's.
func (ui *UI) indexedChildrenOf(parent string) []*Widget {
	list := ui.childIndexFor(parent)
	if len(list) == 0 {
		return nil
	}
	return append([]*Widget(nil), list...)
}

// childIndexFor is the index's own list of parent's children, rebuilt when the
// widgets have changed. Callers copy it: a rebuild reuses its storage.
func (ui *UI) childIndexFor(parent string) []*Widget {
	k := &ui.kids
	if !k.valid || k.gen != ui.widgetsGen || k.n != len(ui.widgets) {
		if k.of == nil {
			k.of = make(map[string][]*Widget)
		}
		for key, list := range k.of {
			k.of[key] = list[:0]
		}
		for _, w := range ui.widgets {
			if w.Kind != dialogCloseKind {
				k.of[w.Parent] = append(k.of[w.Parent], w)
			}
		}
		for _, w := range ui.widgets {
			if w.Kind == dialogCloseKind {
				k.of[w.Parent] = append(k.of[w.Parent], w)
			}
		}
		k.valid, k.gen, k.n = true, ui.widgetsGen, len(ui.widgets)
		k.builds++
	}
	return k.of[parent]
}
