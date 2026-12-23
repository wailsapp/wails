package fluidui

import (
	"fmt"
	"testing"
)

func TestVirtualListHitOcclusionAndViewportLeave(t *testing.T) {
	ui, list, _ := listFixture(t, 50)
	if got := list.RowAt(50, 50); got != 2 {
		t.Fatalf("visible row = %d", got)
	}
	cover := &Widget{ID: "cover", Kind: ButtonKind, Bounds: Rect{40, 20, 80, 50}}
	addWidget(t, ui, cover)
	if got := list.RowAt(50, 50); got != -1 {
		t.Fatalf("covered row accepted pointer: %d", got)
	}
	cover.Hidden = true
	ui.PointerMove(50, 50)
	if list.Hovered() != 2 {
		t.Fatal("uncovered row did not regain hover")
	}
	ui.PointerMove(300, 50)
	if list.Hovered() != -1 {
		t.Fatal("leaving viewport did not clear hover")
	}
	for _, horizontal := range []bool{false, true} {
		if bar, _, visible := ui.scrollBar(list.root, horizontal); visible {
			if got := list.RowAt(bar.X+bar.W/2, bar.Y+bar.H/2); got != -1 {
				t.Fatalf("scrollbar selected row %d", got)
			}
		}
	}
}

func BenchmarkVirtualListOutsideViewport(b *testing.B) {
	for _, widgets := range []int{0, 1000} {
		b.Run(fmt.Sprint(widgets), func(b *testing.B) {
			ui := NewUI()
			list, err := ui.AddVirtualList(VirtualListOptions{ID: "list", Bounds: Rect{W: 200, H: 100}, RowHeight: 20, Count: 10000,
				Paint: func(*Renderer, int, Rect, VirtualRowState) {}})
			if err != nil {
				b.Fatal(err)
			}
			for i := range widgets {
				if err := ui.Add(&Widget{ID: fmt.Sprint("other-", i), Kind: ButtonKind, Bounds: Rect{400, 400, 100, 30}}); err != nil {
					b.Fatal(err)
				}
			}
			b.ReportAllocs()
			for b.Loop() {
				if list.RowAt(300, 150) != -1 {
					b.Fatal("outside pointer selected a row")
				}
			}
		})
	}
}
