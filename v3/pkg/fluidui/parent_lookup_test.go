package fluidui

import "testing"

func TestParentLookupTracksMutableRelations(t *testing.T) {
	app := NewUI()
	a := &Widget{ID: "a", Kind: FlexKind, Bounds: Rect{X: 10, W: 100, H: 100}}
	b := &Widget{ID: "b", Kind: FlexKind, Bounds: Rect{X: 80, W: 100, H: 100}}
	child := &Widget{ID: "child", Parent: "a", Kind: ButtonKind, Bounds: Rect{X: 3, W: 20, H: 20}}
	for _, w := range []*Widget{a, b, child} {
		addWidget(t, app, w)
	}
	check := func(x float64) {
		t.Helper()
		if got := app.worldBounds(child).X; got != x {
			t.Fatalf("parent %q gave x=%g, want %g", child.Parent, got, x)
		}
	}
	check(13)
	child.Parent = "b"
	check(83)
	b.Disabled = true
	if app.enabled(child) {
		t.Fatal("reparented child ignored disabled ancestor")
	}
	b.Hidden = true
	if app.visible(child) {
		t.Fatal("reparented child ignored hidden ancestor")
	}
	child.Parent = "missing"
	check(3)
	addWidget(t, app, &Widget{ID: "missing", Kind: FlexKind, Bounds: Rect{X: 140, W: 100, H: 100}})
	check(143)
	child.Parent = "a"
	check(13)
	child.Parent = ""
	check(3)
	if child.parentLookup != (widgetParentLookup{}) {
		t.Fatal("root reparent retains its previous parent lookup")
	}
	child.Parent = "a"
	check(13)
	a.ID = "renamed"
	child.Parent = "renamed"
	check(3) // Lookup follows registry keys, not a cached parent's mutable ID.
	child.Parent = "a"
	check(13)
}

func TestParentLookupDetachedCopyAcrossRegistryEdits(t *testing.T) {
	app := NewUI()
	addWidget(t, app, &Widget{ID: "a", Kind: FlexKind, Bounds: Rect{X: 10, W: 100, H: 100}})
	child := &Widget{ID: "child", Parent: "a", Kind: ButtonKind, Bounds: Rect{X: 3, W: 20, H: 20}}
	addWidget(t, app, child)
	if app.worldBounds(child).X != 13 {
		t.Fatal("initial geometry")
	}
	copy := *child
	if err := app.Replace("a", &Widget{Kind: FlexKind, Bounds: Rect{X: 60, W: 100, H: 100}}); err != nil {
		t.Fatal(err)
	}
	if child.parentLookup != (widgetParentLookup{}) {
		t.Fatal("replaced widget retains its registry lookup")
	}
	if got := app.worldBounds(&copy).X; got != 63 {
		t.Fatalf("replacement retained old parent: %g", got)
	}
	if err := app.Remove("a"); err != nil {
		t.Fatal(err)
	}
	if got := app.worldBounds(&copy).X; got != 3 {
		t.Fatalf("removed parent remained visible: %g", got)
	}
	addWidget(t, app, &Widget{ID: "a", Kind: FlexKind, Bounds: Rect{X: 90, W: 100, H: 100}})
	if got := app.worldBounds(&copy).X; got != 93 {
		t.Fatalf("readded parent not found: %g", got)
	}
	other := NewUI()
	addWidget(t, other, &Widget{ID: "a", Kind: FlexKind, Bounds: Rect{X: 200, W: 100, H: 100}})
	if got := other.worldBounds(&copy).X; got != 203 {
		t.Fatalf("copy resolved against wrong UI: %g", got)
	}
	if got := app.worldBounds(&copy).X; got != 93 {
		t.Fatalf("cross-UI lookup polluted original: %g", got)
	}
}

func TestParentLookupReparentInsideCallback(t *testing.T) {
	app := NewUI()
	addWidget(t, app, &Widget{ID: "a", Kind: FlexKind, Bounds: Rect{W: 100, H: 100}})
	addWidget(t, app, &Widget{ID: "b", Kind: FlexKind, Bounds: Rect{X: 150, W: 100, H: 100}})
	child := &Widget{ID: "child", Parent: "a", Kind: ButtonKind, Bounds: Rect{X: 3, W: 20, H: 20}}
	var clicked bool
	child.OnEvent = func(e Event) {
		if e.Type == Click {
			child.Parent = "b"
			clicked = true
			if got := app.worldBounds(child).X; got != 153 {
				t.Fatalf("callback saw stale parent: %g", got)
			}
		}
	}
	addWidget(t, app, child)
	app.PointerDown(10, 10)
	app.PointerUp(10, 10)
	if !clicked {
		t.Fatal("callback not reached")
	}
	if app.hit(160, 10) != child {
		t.Fatal("reparented control not hittable at new location")
	}
}

func TestParentLookupClonesReleaseRegistryReferences(t *testing.T) {
	app := NewUI()
	addWidget(t, app, &Widget{ID: "parent", Kind: FlexKind})
	child := &Widget{ID: "child", Parent: "parent", Kind: ButtonKind}
	addWidget(t, app, child)
	_ = app.worldBounds(child)
	for name, clone := range map[string]*Widget{"element": cloneElementWidget(child), "edit": cloneEditWidget(child)} {
		if clone.parentLookup != (widgetParentLookup{}) {
			t.Fatalf("%s clone retains a live registry lookup", name)
		}
	}
	trial := app.elementTrial()
	trial.byID["parent"].Bounds.X = 40
	if got := trial.worldBounds(trial.byID["child"]).X; got != 40 {
		t.Fatalf("trial lookup escaped its cloned registry: %g", got)
	}
	if got := app.worldBounds(child).X; got != 0 {
		t.Fatalf("trial mutated live ancestry: %g", got)
	}
	if err := app.Remove("child"); err != nil {
		t.Fatal(err)
	}
	if child.parentLookup != (widgetParentLookup{}) {
		t.Fatal("removed widget retains its registry lookup")
	}
}

func TestParentLookupClipCallbackTracksAddedAncestor(t *testing.T) {
	app := NewUI()
	for _, w := range []*Widget{
		{ID: "root", Kind: ScrollAreaKind, Bounds: Rect{W: 300, H: 300}},
		{ID: "middle", Parent: "root", Kind: ScrollAreaKind, Bounds: Rect{W: 100, H: 100}},
		{ID: "leaf", Parent: "middle", Kind: ButtonKind, Bounds: Rect{W: 20, H: 20}},
	} {
		addWidget(t, app, w)
	}
	var clipped []string
	app.dragAncestorClips(app.byID["leaf"], 0, func(owner *Widget, _ Rect, _ float64) {
		clipped = append(clipped, owner.ID)
		if owner.ID == "middle" {
			owner.Parent = "added"
			_ = app.worldBounds(owner) // Cache the missing parent before adding it.
			addWidget(t, app, &Widget{ID: "added", Kind: ScrollAreaKind, Bounds: Rect{X: 500, W: 160, H: 180}})
		}
	})
	if len(clipped) != 2 || clipped[0] != "middle" || clipped[1] != "added" {
		t.Fatalf("callback parent/registry change used stale clips: %v", clipped)
	}
}
