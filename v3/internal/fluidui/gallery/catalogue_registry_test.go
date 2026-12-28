package gallery

import (
	"testing"
)

func TestCatalogueCoversComponentsAndEveryGallerySection(t *testing.T) {
	entries := Catalogue()
	seen := map[string]bool{}
	sections := map[string]bool{}
	for _, group := range CatalogueGroups() {
		for _, section := range group.Sections {
			sections[section.ID] = true
		}
	}
	for _, entry := range entries {
		if entry.ID == "" || seen[entry.ID] {
			t.Fatalf("duplicate catalogue entry %q", entry.ID)
		}
		seen[entry.ID] = true
		if len(entry.Examples) == 0 {
			t.Fatal("no runnable example", entry.ID)
		}
		for _, example := range entry.Examples {
			if example.Section != "" && !sections[example.Section] {
				t.Fatal("unknown gallery section", example.Section)
			}
		}
	}
	for _, component := range Components() {
		if !seen[component.ID] {
			t.Fatal("missing shared component", component.ID)
		}
	}
	for section := range sections {
		if !seen[section] {
			t.Fatal("missing advanced specimen", section)
		}
	}
	for _, query := range []string{"map", "rich text", "grid layout", "checkbox", "tabs"} {
		if len(SearchCatalogue(query, "")) == 0 {
			t.Fatal("missing search result", query)
		}
	}
	for _, entry := range SearchCatalogue("rich text", CatalogueAustralis) {
		t.Fatal("advertised unavailable Australis specimen", entry)
	}
	entries[0].Examples[0].Family = "corrupt"
	if Catalogue()[0].Examples[0].Family != "borealis" {
		t.Fatal("registry aliases caller data")
	}
}
