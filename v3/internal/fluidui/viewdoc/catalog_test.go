package viewdoc

import (
	"testing"
)

func TestCatalogPreservesPrototypeDefaultsAndConstraints(t *testing.T) {
	if len(readCatalog()) != 57 {
		t.Fatalf("imported prototype catalogue has %d components", len(readCatalog()))
	}
	if CanContain("page", "tab") || !CanContain("tabs", "tab") || CanContain("tabs", "button") || CanContain("button", "text") {
		t.Fatal("prototype containment rules lost")
	}
	tabs, err := NewNode("tabs", "new-tabs")
	if err != nil {
		t.Fatal(err)
	}
	if len(tabs.Children) != 2 || tabs.Children[0].Props["label"] != "General" || tabs.Children[1].Props["label"] != "Advanced" {
		t.Fatal("prototype seeded tab content lost")
	}
	second, _ := NewNode("tabs", "other-tabs")
	tabs.Children[0].Props["label"] = "Changed"
	if second.Children[0].Props["label"] != "General" {
		t.Fatal("catalogue defaults alias editable instances")
	}
}

func TestNativeColorPickerKeepsTheImportedCatalogue(t *testing.T) {
	if len(readCatalog()) != 57 {
		t.Fatal("native addition changed imported catalogue")
	}
	spec, ok := Component("color-picker")
	if !ok || spec.Category != "inputs" || !CanContain("page", spec.Type) {
		t.Fatal("native colour picker is unavailable to the palette")
	}
}
