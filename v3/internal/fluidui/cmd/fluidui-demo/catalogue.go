package main

import (
	"fmt"
	"io"

	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/internal/fluidui/gallery"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/catalogueexamples"
	"github.com/wailsapp/wails/v3/internal/fluidui/transitioneditor"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func catalogueFamily(name string) (gallery.CatalogueFamily, error) {
	switch name {
	case "borealis":
		return gallery.CatalogueBorealis, nil
	case "australis":
		return gallery.CatalogueAustralis, nil
	default:
		return "", fmt.Errorf("unknown widget family %q: use borealis or australis", name)
	}
}
func catalogueExample(id string, family gallery.CatalogueFamily) (gallery.CatalogueExample, error) {
	entry, ok := gallery.LookupCatalogue(id)
	if !ok {
		return gallery.CatalogueExample{}, fmt.Errorf("unknown component %q; use --list to find an example", id)
	}
	for _, example := range entry.Examples {
		if example.Family == family {
			return example, nil
		}
	}
	return gallery.CatalogueExample{}, fmt.Errorf("%s has no %s specimen; use --list --family %s", id, family, family)
}
func listCatalogue(out io.Writer, query string, family gallery.CatalogueFamily) {
	for _, entry := range gallery.SearchCatalogue(query, family) {
		fmt.Fprintf(out, "%-24s %s · %s\n", entry.ID, entry.Name, entry.Category)
	}
}
func catalogueTheme(family gallery.CatalogueFamily, dark bool) fluidui.Theme {
	if family == gallery.CatalogueAustralis {
		if dark {
			return fluidui.NeutralDark()
		}
		return fluidui.NeutralLight()
	}
	if dark {
		return borealis.Dark()
	}
	return borealis.Light()
}
func newCatalogue(family gallery.CatalogueFamily, dark bool, component, query string) (*gallery.ComponentCatalog, error) {
	c, err := gallery.NewComponentCatalogWithExamples(catalogueTheme(family, dark), catalogueexamples.Examples()...)
	if err != nil {
		return nil, err
	}
	if family == gallery.CatalogueBorealis {
		c.UI.SetSkin(borealis.Skin())
	}
	if brand, ok := c.UI.Lookup("catalog-brand"); ok {
		brand.Text = string(family) + " / FluidUI"
	}
	if component != "" {
		if err = c.Select(component); err != nil {
			return nil, err
		}
	}
	c.Filter(query)
	return c, nil
}
func mountInspector(app *fluidui.UI, parent string, options transitioneditor.Options) (*transitioneditor.Editor, error) {
	editor := transitioneditor.New("catalogue-inspector", options)
	panel := fluidui.ScrollArea(editor.Element()).ID("catalogue-inspector-scroll").WithFlex(fluidui.FlexStyle{Width: fluidui.Px(380), Height: fluidui.Percent(100), NoShrink: true})
	if err := app.AddChildTree(parent, panel); err != nil {
		return nil, err
	}
	if err := editor.Attach(app, ""); err != nil {
		return nil, err
	}
	editor.SetView("hierarchy")
	return editor, nil
}
