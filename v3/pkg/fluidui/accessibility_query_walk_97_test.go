package fluidui

import (
	"fmt"
	"math/rand"
	"testing"
)

func (ui *UI) originalAccessibilityVisible97(w *Widget) bool {
	if !ui.visible(w) || ui.inert(w) || !ui.resizableAvailable(w) {
		return false
	}
	for p := w; p != nil; p = ui.parentOf(p) {
		if p.Accessibility != nil && p.Accessibility.Hidden {
			return false
		}
	}
	return true
}

func TestAccessibilityQueryWalkFrozen97(t *testing.T) {
	build := func(seed int64) *UI {
		rng := rand.New(rand.NewSource(seed))
		app := NewUI()
		kinds := []Kind{FlexKind, ScrollAreaKind, ButtonKind, CollapsibleContentKind, TabsContentKind, ResizableKind}
		for i := 0; i < 8; i++ {
			w := &Widget{ID: fmt.Sprint(i), Kind: kinds[rng.Intn(len(kinds))], Bounds: Rect{W: 100, H: 100}, Inert: rng.Intn(8) == 0, Hidden: rng.Intn(8) == 0, Open: rng.Intn(2) == 0}
			if parent := rng.Intn(11) - 2; parent >= 0 {
				w.Parent = fmt.Sprint(parent)
			}
			if rng.Intn(2) == 0 {
				w.Accessibility = &AccessibilityOptions{Hidden: rng.Intn(4) == 0}
			}
			if rng.Intn(2) == 0 {
				w.Resizable = &ResizableOptions{sizes: map[string]float64{}}
				for j := 0; j < 8; j++ {
					w.Resizable.sizes[fmt.Sprint(j)] = float64(rng.Intn(2)) * 50
				}
			}
			app.widgets = append(app.widgets, w)
			app.byID[w.ID] = w
		}
		return app
	}
	capture := func(f func() bool) (value bool, panicked string) {
		defer func() {
			if p := recover(); p != nil {
				panicked = fmt.Sprint(p)
			}
		}()
		value = f()
		return
	}
	queries, panics := 0, 0
	for seed := int64(0); seed < 1024; seed++ {
		before, after := build(seed), build(seed)
		for i := 0; i <= 8; i++ {
			var a, b *Widget
			if i < 8 {
				a, b = before.widgets[i], after.widgets[i]
			}
			va, pa := capture(func() bool { return before.originalAccessibilityVisible97(a) })
			vb, pb := capture(func() bool { return after.accessibilityVisible(b) })
			if va != vb || pa != pb {
				t.Fatalf("seed%d index%d: original(%v,%q), candidate(%v,%q)", seed, i, va, pa, vb, pb)
			}
			queries++
			if pa != "" {
				panics++
			}
		}
	}
	if panics == 0 {
		t.Fatal("malformed-state controls did not reach legacy panic paths")
	}
	t.Logf("%d frozen result/panic comparisons (%d legacy panics)", queries, panics)
}
