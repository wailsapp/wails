package constructor

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/internal/viewgen"
)

// The Data tab gives a money field its currency and an object its locale, written as
// wails3 edit data set-field writes them, and the canvas shows the table in them at
// once: the stock app's prices in euros, written in German. A field that becomes money
// takes the currency the project's money is already in, so it is chosen once.
func TestTheDataTabSetsAFieldsCurrencyAndAnObjectsLocale(t *testing.T) {
	skipSlow(t)
	views := copyFolder(t, stockViews)
	cli := copyFolder(t, stockViews)
	e := openDataTab(t, filepath.Join(views, "stock"+viewdoc.ViewFileSuffix))
	pressWidget(t, e, "data:object:product:field:price")
	chooseOption(t, e, "data:object:product:field:price:currency:code", "EUR")
	euros := "EUR"
	mustChange(t)(viewgen.UpdateObject(cli, "product", func(object *dataobject.Object) error {
		return viewgen.ApplyFieldSettings(object, "price", viewgen.FieldSettings{Currency: &euros})
	}))
	sameFolders(t, "currency", views, cli)
	if _, ok := e.UI.Lookup("data:object:product:field:qty:currency:code"); ok {
		t.Fatal("a number offers a currency")
	}

	chooseOption(t, e, "data:object:product:locale:tag", "de-DE")
	mustChange(t)(viewgen.UpdateObject(cli, "product", func(object *dataobject.Object) error {
		return viewgen.ApplyObjectLocale(object, "de-DE")
	}))
	sameFolders(t, "locale", views, cli)
	if got := tableShown(e, "products_table"); len(got) < 2 || !slices.Equal(got[1], []string{"Cable", "12", "4,50 €", "54,00 €"}) {
		t.Fatalf("the canvas shows %v", got)
	}

	pressWidget(t, e, "data:object:product:field:qty")
	chooseOption(t, e, "data:object:product:field:qty:type", dataobject.TypeMoney)
	if qty, _ := readObject(t, views, "product").Field("qty"); qty.Type != dataobject.TypeMoney || qty.Currency != "EUR" {
		t.Fatalf("qty became %+v, not money in the project's euros", qty)
	}
	undoStep(t, e)
	undoStep(t, e)
	undoStep(t, e)
	if object := readObject(t, views, "product"); object.Locale != "" {
		t.Fatalf("undo left the locale %q", object.Locale)
	} else if price, _ := object.Field("price"); price.Currency != "" {
		t.Fatalf("undo left the currency %q", price.Currency)
	}
}
