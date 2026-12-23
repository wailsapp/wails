package gallery

import (
	"testing"
	"time"

	. "github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestCatalogCoversDistinctFamilies(t *testing.T) {
	entries := Components()
	if len(entries) != 77 {
		t.Fatalf("catalog families = %d, want 77", len(entries))
	}
	seen := map[string]bool{}
	for _, entry := range entries {
		if entry.ID == "" || entry.Name == "" || seen[entry.ID] {
			t.Fatalf("invalid or duplicate family: %+v", entry)
		}
		seen[entry.ID] = true
	}
	entries[0].ID = "modified"
	if Components()[0].ID == "modified" {
		t.Fatal("Components exposes catalogue storage")
	}
}

func TestCatalogEveryFamilyMountsAndDrawsThroughGPU(t *testing.T) {
	for _, theme := range []Theme{NeutralLight(), NeutralDark()} {
		catalog, err := NewComponentCatalog(theme)
		if err != nil {
			t.Fatal(err)
		}
		for _, entry := range Components() {
			t.Run(entry.ID+map[bool]string{true: "/dark", false: "/light"}[theme.Dark], func(t *testing.T) {
				defer func() { catalog.UI.MeasureWidget = nil }()
				if err := catalog.Select(entry.ID); err != nil {
					t.Fatal(err)
				}
				for _, size := range [][2]int{{1200, 800}, {420, 700}} {
					r, backend := gpuRoutingRenderer(t, size[0], size[1], 1, theme)
					catalog.UI.MeasureWidget = r.MeasureWidget
					catalog.UI.Update(time.Second)
					catalog.UI.Draw(r)
					r.Flush()
					assertOnlyGPUStorage(t, r)
					if backend.texts < 5 || backend.fills == 0 || backend.bitmaps != 0 {
						t.Fatalf("page did not use native text/geometry: texts=%d fills=%d bitmap=%d", backend.texts, backend.fills, backend.bitmaps)
					}
					for _, w := range allWidgets(catalog.UI) {
						b := w.Bounds
						if !finite(b.X) || !finite(b.Y) || !finite(b.W) || !finite(b.H) || b.W < 0 || b.H < 0 {
							t.Fatalf("invalid geometry at %dx%d for %s: %+v", size[0], size[1], w.ID, b)
						}
					}
				}
			})
		}
		// Revisit pages in reverse order to exercise removal and generated IDs.
		entries := Components()
		for i := len(entries) - 1; i >= 0; i-- {
			if err := catalog.Select(entries[i].ID); err != nil {
				t.Fatalf("remount %s: %v", entries[i].ID, err)
			}
		}
	}
}

func TestCatalogUnknownFamilyPreservesSelection(t *testing.T) {
	catalog, err := NewComponentCatalog(NeutralDark())
	if err != nil {
		t.Fatal(err)
	}
	page, _ := catalog.UI.Lookup("catalog-page")
	if err := catalog.Select("missing"); err == nil {
		t.Fatal("unknown family accepted")
	}
	after, _ := catalog.UI.Lookup("catalog-page")
	if page != after || catalog.Selected() != "button" {
		t.Fatal("unknown family removed the current page")
	}
}

func TestCatalogueOwnedExampleLifecycleAndSearch(t *testing.T) {
	closed := 0
	example := ComponentExample{ComponentInfo: ComponentInfo{ID: "custom", Name: "User report"}, Build: func() (Element, func(), error) {
		return NewText("Report", TextProps{}).ID("report"), func() { closed++ }, nil
	}}
	c, err := NewComponentCatalogWithExamples(NeutralLight(), example)
	if err != nil {
		t.Fatal(err)
	}
	if err = c.Select("custom"); err != nil {
		t.Fatal(err)
	}
	c.Filter("user report")
	if !c.UI.Visible("catalog-nav::custom") || c.UI.Visible("catalog-nav::button") {
		t.Fatal("custom example search failed")
	}
	c.Filter("")
	if !c.UI.Visible("catalog-nav::button") {
		t.Fatal("clearing search lost entry")
	}
	if err = c.Select("button"); err != nil {
		t.Fatal(err)
	}
	if closed != 1 {
		t.Fatal("previous preview not released", closed)
	}
	if err = c.Select("custom"); err != nil {
		t.Fatal(err)
	}
	c.Close()
	c.Close()
	if closed != 2 {
		t.Fatal("close not idempotent", closed)
	}
	if _, err = NewComponentCatalogWithExamples(NeutralLight(), example, example); err == nil {
		t.Fatal("duplicate custom example accepted")
	}
}

func TestCatalogueHostThemeUpdateDoesNotOverridePreferences(t *testing.T) {
	c, err := NewComponentCatalog(NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	callbacks := 0
	c.OnThemeChange = func(Theme) error { callbacks++; return nil }
	if err := c.SetThemeState(NeutralDark()); err != nil {
		t.Fatal(err)
	}
	if callbacks != 0 || !c.Theme.Dark || byID(c.UI, "catalog-theme").Text != themeModeLabel(c.Theme) {
		t.Fatal("host update became a user override")
	}
	if err := c.SetTheme(NeutralLight()); err != nil {
		t.Fatal(err)
	}
	if callbacks != 1 {
		t.Fatal("explicit change did not reach host")
	}
}
