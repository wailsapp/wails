package constructor

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// A field a rule uses says so on the Data tab, with a button that goes to the rule:
// the Rules tab on its object, the rule open, and the keyboard on its name, so the
// rule shows which it is.
func TestAFieldsRuleIsOnePressAwayAndShowsWhichItIs(t *testing.T) {
	views := copyFolder(t, stockViews)
	e := openDataTab(t, filepath.Join(views, "stock"+viewdoc.ViewFileSuffix))
	pressWidget(t, e, "data:object:product:field:name")
	const link = "data:object:product:field:name:used:rule:product:product-added"
	w, ok := e.UI.Lookup(link)
	if !ok || w.Text != "Go to rule Confirm a new product" {
		t.Fatalf("the Name field's rule has no button to it: %v %+v", ok, w)
	}
	pressWidget(t, e, link)
	e.Tick()
	if e.inspectorTab != rulesTabLabel {
		t.Fatalf("the press went to the %s tab", e.inspectorTab)
	}
	const name = "rules:product:product-added:name"
	if _, ok := e.UI.Lookup(name); !ok {
		t.Fatal("the rule is not open for editing")
	}
	if focused := e.UI.Focused(); focused != name {
		t.Fatalf("the keyboard is on %q, want the rule's name", focused)
	}
	if !strings.Contains(e.Status, "Confirm a new product") {
		t.Fatalf("the status says %q", e.Status)
	}
}
