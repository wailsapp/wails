package damage

import (
	"slices"
	"testing"
)

func items(boxes ...Rect) []Item {
	out := make([]Item, len(boxes))
	for i, b := range boxes {
		out[i] = Item{Hash: uint64(i + 1), Box: b}
	}
	return out
}

func plan(t *testing.T, old, now []Item) ([]Rect, bool) {
	t.Helper()
	var p Plan
	p.Reset(1000, 800)
	p.Diff(old, now)
	return p.Regions()
}

func TestNothingChangedIsNoDamage(t *testing.T) {
	a := items(Rect{0, 0, 1000, 800}, Rect{10, 10, 50, 30}, Rect{10, 40, 50, 60})
	var p Plan
	p.Reset(1000, 800)
	if p.Diff(a, slices.Clone(a)) {
		t.Fatal("identical frames differ")
	}
	if r, ok := p.Regions(); !ok || len(r) != 0 {
		t.Fatalf("regions %v, %v", r, ok)
	}
}

func TestAChangedItemDamagesItsOldAndNewBoxes(t *testing.T) {
	old := items(Rect{0, 0, 1000, 800}, Rect{10, 10, 50, 30}, Rect{600, 600, 700, 700})
	now := slices.Clone(old)
	now[1].Hash, now[1].Box = 99, Rect{12, 10, 52, 30} // (it moved 2px)
	r, ok := plan(t, old, now)
	if !ok || len(r) != 1 || r[0] != (Rect{10, 10, 52, 30}) {
		t.Fatalf("regions %v, %v", r, ok)
	}
}

func TestInsertedAndRemovedItemsAreResynchronised(t *testing.T) {
	old := items(Rect{0, 0, 1000, 800}, Rect{10, 10, 20, 20}, Rect{100, 100, 110, 110}, Rect{500, 500, 510, 510})
	now := []Item{old[0], old[1], {Hash: 77, Box: Rect{300, 300, 320, 320}}, old[2], old[3]}
	r, ok := plan(t, old, now)
	if !ok || len(r) != 1 || r[0] != (Rect{300, 300, 320, 320}) {
		t.Fatalf("an insertion damaged %v, %v", r, ok)
	}
	r, ok = plan(t, now, old)
	if !ok || len(r) != 1 || r[0] != (Rect{300, 300, 320, 320}) {
		t.Fatalf("a removal damaged %v, %v", r, ok)
	}
}

func TestFarApartChangesStaySeparateRegions(t *testing.T) {
	old := items(Rect{0, 0, 1000, 800}, Rect{10, 10, 40, 40}, Rect{900, 700, 940, 740})
	now := slices.Clone(old)
	now[1].Hash, now[2].Hash = 50, 51
	r, ok := plan(t, old, now)
	if !ok || len(r) != 2 {
		t.Fatalf("regions %v, %v", r, ok)
	}
}

func TestDamageOverMuchOfThePictureIsWhole(t *testing.T) {
	old := items(Rect{0, 0, 1000, 800}, Rect{0, 0, 980, 780}, Rect{0, 0, 500, 500}, Rect{600, 400, 1000, 800})
	now := slices.Clone(old)
	now[1].Hash = 5
	if r, ok := plan(t, old, now); ok {
		t.Fatalf("a near-whole damage gave regions %v", r)
	}
	now = slices.Clone(old)
	now[2].Hash, now[3].Hash = 6, 7 // (two regions, over half of the picture)
	if r, ok := plan(t, old, now); ok {
		t.Fatalf("two large regions were not whole: %v", r)
	}
	now = slices.Clone(old)
	now[2].Hash, now[2].Box = 8, Rect{0, 0, 900, 500} // (one region over half of it: still a region)
	if r, ok := plan(t, old, now); !ok || len(r) != 1 {
		t.Fatalf("one large region gave %v, %v", r, ok)
	}
}

func TestAnItemOfUnknownExtentIsWhole(t *testing.T) {
	old := items(Rect{0, 0, 1000, 800}, Rect{10, 10, 20, 20})
	now := slices.Clone(old)
	now[1].Hash, now[1].Flags = 9, Whole
	if _, ok := plan(t, old, now); ok {
		t.Fatal("an item of unknown extent gave regions")
	}
}

func TestARegionReachingIntoAReaderHoldsAllOfIt(t *testing.T) {
	glass := Item{Hash: 40, Box: Rect{100, 100, 300, 300}, Flags: Reads}
	old := []Item{{Hash: 1, Box: Rect{0, 0, 1000, 800}}, {Hash: 2, Box: Rect{250, 250, 260, 260}}, glass}
	now := slices.Clone(old)
	now[1].Hash = 3
	r, ok := plan(t, old, now)
	if !ok || len(r) != 1 || r[0] != (Rect{100, 100, 300, 300}) {
		t.Fatalf("regions %v, %v", r, ok)
	}
	// damage away from the reader leaves it alone
	now = slices.Clone(old)
	now = append(now, Item{Hash: 8, Box: Rect{800, 600, 810, 610}})
	r, ok = plan(t, old, now)
	if !ok || len(r) != 1 || r[0] != (Rect{800, 600, 810, 610}) {
		t.Fatalf("regions %v, %v", r, ok)
	}
}

func TestVolatileItemsAreAlwaysDamage(t *testing.T) {
	page := Item{Hash: 4, Box: Rect{200, 100, 900, 700}, Flags: Volatile}
	a := []Item{{Hash: 1, Box: Rect{0, 0, 1000, 800}}, page}
	var p Plan
	p.Reset(1000, 800)
	if !p.Diff(a, slices.Clone(a)) {
		t.Fatal("a volatile item is no damage")
	}
	if p.Whole() {
		t.Fatal("whole")
	}
	if len(p.Rects) != 1 || p.Rects[0] != page.Box {
		t.Fatalf("damage %v", p.Rects)
	}
}

func TestManyRegionsAreJoinedToMaxRegions(t *testing.T) {
	var old, now []Item
	old = append(old, Item{Hash: 1, Box: Rect{0, 0, 1000, 800}})
	now = append(now, old[0])
	for i := range 40 {
		b := Rect{(i % 8) * 120, (i / 8) * 150, (i%8)*120 + 6, (i/8)*150 + 6}
		old = append(old, Item{Hash: uint64(10 + i), Box: b})
		now = append(now, Item{Hash: uint64(100 + i), Box: b})
	}
	r, ok := plan(t, old, now)
	if !ok || len(r) > MaxRegions {
		t.Fatalf("%d regions, %v", len(r), ok)
	}
	for i := 1; i < len(old); i++ { // (every damaged box is inside a region)
		in := false
		for _, q := range r {
			in = in || q.has(old[i].Box)
		}
		if !in {
			t.Fatalf("box %v is in no region", old[i].Box)
		}
	}
}

func TestAPartialItemDamagesWhatChangedOfIt(t *testing.T) {
	page := Item{Hash: 4, Box: Rect{200, 100, 500, 400}, Flags: Partial}
	old := []Item{{Hash: 1, Box: Rect{0, 0, 1000, 800}}, page}
	now := slices.Clone(old)
	now[1].Changed = Rect{300, 300, 340, 320}
	r, ok := plan(t, old, now)
	if !ok || len(r) != 1 || r[0] != now[1].Changed {
		t.Fatalf("regions %v, %v", r, ok)
	}
	now[1].Changed = Rect{}
	if r, ok := plan(t, old, now); !ok || len(r) != 0 {
		t.Fatalf("an unchanged partial item damaged %v, %v", r, ok)
	}
	now[1].Hash, now[1].Box = 5, Rect{200, 100, 500, 420} // (it moved: all of it, old and new)
	if r, ok := plan(t, old, now); !ok || len(r) != 1 || r[0] != (Rect{200, 100, 500, 420}) {
		t.Fatalf("a moved partial item damaged %v, %v", r, ok)
	}
}
