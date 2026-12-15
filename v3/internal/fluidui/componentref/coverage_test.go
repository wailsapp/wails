package componentref

import (
	"bufio"
	"os"
	"regexp"
	"slices"
	"testing"
)

// notOnAPage are package ui constructors that have no page of their own: parts
// documented on their parent's page, and hooks for building new widgets.
var notOnAPage = []string{
	// Parts of another component, on its page.
	"NewButtonGroupSeparator", "NewButtonGroupText", "NewCalendarControls", "NewCollapsibleContent",
	"NewFieldError", "NewInputGroupAddon", "NewInputGroupButton", "NewInputGroupText",
	// For making new widgets, not using them.
	"NewCustom", "NewCustomElement", "NewEmbeddedSurface",
	// Not yet part of the toolkit's public look.
	"NewHoneycomb", "NewSystemWebView",
}

var elementConstructor = regexp.MustCompile(`^pkg/fluidui func (New[A-Za-z]+)\(.*\) (Element|\*[A-Za-z]+|\([^)]*\))$`)

// TestEveryComponentHasAPage holds that each public constructor of a component
// is on a reference page, or on purpose in notOnAPage.
func TestEveryComponentHasAPage(t *testing.T) {
	documented := map[string]string{}
	ids := map[string]bool{}
	for _, e := range Entries() {
		if ids[e.ID] {
			t.Errorf("two entries are %s", e.ID)
		}
		ids[e.ID] = true
		if _, err := e.Source(); err != nil {
			t.Error(err)
		}
		if e.Summary == "" || e.Alt == "" || len(e.API) == 0 {
			t.Errorf("%s needs a summary, alt text and API", e.ID)
		}
		for _, name := range e.API {
			documented[name] = e.ID
		}
	}
	f, err := os.Open("../../../pkg/fluidui/testdata/api.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	lines := bufio.NewScanner(f)
	for lines.Scan() {
		m := elementConstructor.FindStringSubmatch(lines.Text())
		if m == nil || !isComponent(m) {
			continue
		}
		name := m[1]
		if _, ok := documented[name]; !ok && !slices.Contains(notOnAPage, name) {
			t.Errorf("%s has no reference page: add an entry, or add it to notOnAPage with the reason", name)
		}
	}
}

// isComponent is true of a constructor that makes something to put on
// screen: an Element, or a widget such as *Map that is one.
func isComponent(m []string) bool {
	switch m[2] {
	case "Element", "*Map", "*PDFViewer", "(*PDFViewer, error)", "*ColorPicker", "*Flow", "*ForceGraph",
		"(*DockWorkspace, error)", "(*Workspace, error)", "(*SourceList, error)", "(*Video, error)":
		return true
	}
	return false
}
