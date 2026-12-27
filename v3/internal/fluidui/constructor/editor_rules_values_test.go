package constructor

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// A value-of menu on a rule that follows an update lists the record's fields at the
// top, the values as they were under one entry, and the write last, and typing
// filters it: a value from before is two presses from the top, not a field count.
func TestARulesValueOfMenuGroupsTheValuesFromBefore(t *testing.T) {
	views := copyFolder(t, stockViews)
	e := openRulesTab(t, filepath.Join(views, "stock"+viewdoc.ViewFileSuffix))
	const changed = "rules:product:product-changed"
	chooseOption(t, e, "rules:new:on", "update")
	pressWidget(t, e, changed+":condition:add")
	chooseOption(t, e, changed+":condition:0:type", "notEquals")
	menu, ok := e.UI.Lookup(changed + ":condition:0:right-of")
	if !ok {
		t.Fatalf("a condition has no value-of menu; status %q", e.Status)
	}
	if !menu.FilterMenu {
		t.Fatal("typing does not filter the value-of menu")
	}
	if left, _ := e.UI.Lookup(changed + ":condition:0:left"); !left.FilterMenu {
		t.Fatal("typing does not filter what a condition tests")
	}
	var labels []string
	var before fluidui.SelectOption
	for _, option := range menu.Options {
		labels = append(labels, option.Label)
		if len(option.Children) > 0 {
			before = option
		}
	}
	if !slices.Contains(labels, "Name") || slices.ContainsFunc(labels, func(l string) bool { return strings.HasSuffix(l, " before") }) {
		t.Fatalf("the top of the menu is %v", labels)
	}
	if before.Label != "Before the change" || labels[len(labels)-2] != before.Label || !strings.HasPrefix(labels[len(labels)-1], "The write") {
		t.Fatalf("the values from before and the write are not last: %v", labels)
	}
	if len(before.Children) != len(labels)-2 || before.Children[0].Value != "${event.before."+readObject(t, views, "product").Fields[0].ID+"}" {
		t.Fatalf("before the change holds %+v", before.Children)
	}
	if !fluidui.MenuFilterMatches(before, "qty") {
		t.Fatal("typing qty does not reach Qty before the change")
	}
	chooseOption(t, e, changed+":condition:0:right-of", "${event.before.qty}")
	for _, rule := range readObject(t, views, "product").Rules {
		var condition viewdoc.LogicCondition
		if rule.ID == "product-changed" && len(rule.Conditions) == 1 && json.Unmarshal(rule.Conditions[0], &condition) == nil && condition.Right == "${event.before.qty}" {
			return
		}
	}
	t.Fatalf("a value from before was not written; rules %+v; status %q", readObject(t, views, "product").Rules, e.Status)
}
