package datalogic

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

func conditionFieldProblems(t *testing.T, project *viewdoc.Project) []viewdoc.Problem {
	t.Helper()
	var found []viewdoc.Problem
	for _, p := range viewdoc.CheckDesign(project, viewdoc.DesignOptions{Views: true, Data: productData}) {
		if p.Code == CodeConditionField || p.Code == CodeConditionWhere {
			found = append(found, p)
		}
	}
	return found
}

// TestACountConditionReadingAFieldTheRowsLackIsAProblemWithAFix: a count condition
// that filters by, or a where that reads, a field the data file does not have counts
// no rows whatever the data holds, so the check says so and offers the field meant,
// and the fix rewrites the condition as an agent writes one.
func TestACountConditionReadingAFieldTheRowsLackIsAProblemWithAFix(t *testing.T) {
	project := sourceView(t, `{"object": "product"}`)
	root := project.Windows[0].Root
	for _, raw := range []string{
		`{"id": "cheap", "type": "text", "props": {"text": "Cheap", "visibleWhen": {"source": "products", "filterBy": "titel", "filterValue": "Cable", "count": "> 0"}}}`,
		`{"id": "low", "type": "badge", "props": {"text": "Low", "visibleWhen": {"source": "products.rows", "where": "unitprice < 2", "count": "> 0"}}}`,
		`{"id": "fine", "type": "text", "props": {"text": "Fine", "visibleWhen": {"source": "products", "filterBy": "qty", "filterOp": "atLeast", "filterValue": "1", "count": "> 0"}}}`,
	} {
		var node viewdoc.Node
		if err := json.Unmarshal([]byte(raw), &node); err != nil {
			t.Fatal(err)
		}
		root.Children = append(root.Children, &node)
	}
	found := conditionFieldProblems(t, project)
	if len(found) != 2 {
		t.Fatalf("found %+v, want the filter and the where", found)
	}
	filter, where := found[0], found[1]
	if filter.Node != "cheap" || filter.Code != CodeConditionField || filter.Property != viewdoc.PropVisibleWhen || filter.Group != viewdoc.GroupLogic ||
		!strings.Contains(filter.Message, "by titel") || len(filter.Fixes) != 1 || filter.Fixes[0].Title != "Filter by title" {
		t.Fatalf("the filter's problem is %+v", filter)
	}
	if where.Node != "low" || where.Code != CodeConditionWhere || len(where.Fixes) != 1 || where.Fixes[0].Title != "Read unitPrice" {
		t.Fatalf("the where's problem is %+v", where)
	}
	options := viewdoc.DesignOptions{Views: true, Data: productData}
	fixed, _, err := viewdoc.ApplyFix(project, options, viewdoc.FixRequest{Problem: filter.ID, Fix: FixSourceName})
	if err == nil {
		fixed, _, err = viewdoc.ApplyFix(fixed, options, viewdoc.FixRequest{Problem: where.ID, Fix: FixSourceName})
	}
	if err != nil {
		t.Fatal(err)
	}
	if left := conditionFieldProblems(t, fixed); len(left) != 0 {
		t.Fatalf("after the fixes: %+v", left)
	}
	conditions := map[string]string{}
	for _, item := range viewdoc.NodeConditions(fixed.Windows[0]) {
		conditions[item.Node.ID] = item.Condition.Describe()
	}
	if conditions["cheap"] != "products row count where title is 'Cable' > 0" || conditions["low"] != "products row count where unitPrice < 2 > 0" {
		t.Errorf("the fixed conditions are %v", conditions)
	}
	// What the fix wrote reads as the condition an agent would write.
	agent, _, err := viewdoc.ParseCondition(`{"source": "products", "filterBy": "title", "filterValue": "Cable", "count": "> 0"}`)
	if err != nil {
		t.Fatal(err)
	}
	if got := viewdoc.NodeProps(fixed.Windows[0].Root.Children[1])[viewdoc.PropVisibleWhen]; !sameCondition(t, got, agent) {
		t.Errorf("the fix wrote %v, an agent %v", got, agent.Map())
	}
}

func sameCondition(t *testing.T, value any, want viewdoc.Condition) bool {
	t.Helper()
	got, _, err := viewdoc.ParseCondition(value)
	return err == nil && got.Describe() == want.Describe()
}
