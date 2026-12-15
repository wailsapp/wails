package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gallery"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/fluiduidemo"
	"github.com/wailsapp/wails/v3/internal/fluidui/transitioneditor"
	components "github.com/wailsapp/wails/v3/internal/templates/fluid-components/gallery"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestCatalogueRoutingAndLiveInspector(t *testing.T) {
	for _, family := range []gallery.CatalogueFamily{gallery.CatalogueBorealis, gallery.CatalogueAustralis} {
		example, err := catalogueExample("checkbox", family)
		if err != nil || example.Component != "checkbox" {
			t.Fatal(example, err)
		}
		c, err := newCatalogue(family, false, "checkbox", "check")
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		editor, err := mountInspector(c.UI, "catalog-main", transitioneditor.Options{})
		if err != nil {
			t.Fatal(err)
		}
		if err = c.UI.Layout(fluidui.Rect{W: 1280, H: 820}); err != nil {
			t.Fatal(err)
		}
		c.OnSelect = func(string) {
			if err := editor.Refresh(); err != nil {
				t.Error(err)
			}
		}
		if err = c.Select("input"); err != nil {
			t.Fatal(err)
		}
		if !editor.SetTarget("catalog-page") {
			t.Fatal("live target not updated")
		}
		if err = c.UI.Layout(fluidui.Rect{W: 1280, H: 820}); err != nil {
			t.Fatal(err)
		}
		if !c.UI.Visible("catalogue-inspector-hierarchy") {
			t.Fatal("hierarchy not mounted")
		}
	}
	example, err := catalogueExample("rich-text", gallery.CatalogueBorealis)
	if err != nil || example.Section != "rich-text" {
		t.Fatal(example, err)
	}
	if _, err := catalogueExample("rich-text", gallery.CatalogueAustralis); err == nil {
		t.Fatal("invented Australis specimen")
	}
	if _, err := catalogueExample("absent", gallery.CatalogueBorealis); err == nil {
		t.Fatal("missing ID accepted")
	}
	if _, err := catalogueFamily("other"); err == nil {
		t.Fatal("missing family accepted")
	}
	var out bytes.Buffer
	listCatalogue(&out, "rich", gallery.CatalogueBorealis)
	if !strings.Contains(out.String(), "rich-text") || strings.Contains(out.String(), "checkbox") {
		t.Fatal(out.String())
	}
}
func TestCatalogueInspectorMountsInGalleryAndWorkspace(t *testing.T) {
	for _, workspace := range []bool{false, true} {
		build, parent := func(dark bool) (shownDemo, error) { return shownGallery(components.New(dark)) }, "workspace"
		if workspace {
			build, parent = func(dark bool) (shownDemo, error) { return shown(fluiduidemo.NewWorkspace(dark)) }, "workspace-host"
		}
		app, err := build(false)
		if err != nil {
			t.Fatal(err)
		}
		defer app.Close()
		if _, err = mountInspector(app.View(), parent, transitioneditor.Options{}); err != nil {
			t.Fatal(workspace, err)
		}
		if err = app.View().Layout(fluidui.Rect{W: 1440, H: 960}); err != nil {
			t.Fatal(workspace, err)
		}
	}
}

func TestUnifiedCatalogueIncludesExistingMediaAndTimeExamples(t *testing.T) {
	for _, family := range []gallery.CatalogueFamily{gallery.CatalogueBorealis, gallery.CatalogueAustralis} {
		c, err := newCatalogue(family, false, "", "")
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		for _, id := range []string{"map", "pdf", "time-picker"} {
			example, err := catalogueExample(id, family)
			if err != nil || example.Component != id {
				t.Fatal(example, err)
			}
			if err := c.Select(id); err != nil {
				t.Fatal(id, err)
			}
			if err := c.UI.Layout(fluidui.Rect{W: 1280, H: 820}); err != nil {
				t.Fatal(id, err)
			}
		}
	}
}
