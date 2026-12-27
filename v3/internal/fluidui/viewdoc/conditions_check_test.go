package viewdoc

import (
	"encoding/json"
	"strings"
	"testing"
	"testing/fstest"
)

// conditionsProject is a view with a search field, a data-source of tasks and
// conditions that each misspell what they read.
func conditionsProject(t *testing.T) *Project {
	t.Helper()
	var project Project
	err := json.Unmarshal([]byte(`{"version": 1, "name": "Tasks", "windows": [{"id": "main", "name": "Main", "title": "Tasks", "width": 400, "height": 300,
	  "root": {"id": "page", "type": "page", "children": [
	    {"id": "tasks", "type": "data-source", "props": {"object": "task"}},
	    {"id": "search", "type": "input", "props": {"label": "Search"}},
	    {"id": "finding", "type": "text", "props": {"text": "Finding", "visibleWhen": {"node": "serch", "value": "!= ''"}}},
	    {"id": "empty", "type": "text", "props": {"text": "Nothing to do", "visibleWhen": {"source": "task", "count": "== 0"}}},
	    {"id": "tip", "type": "text", "props": {"text": "Settings are open", "visibleWhen": {"window": "setings", "open": true}}},
	    {"id": "kept", "type": "text", "props": {"text": "Elsewhere", "visibleWhen": {"source": "model.items", "count": "> 0"}}}
	  ]}}]}`), &project)
	if err != nil {
		t.Fatal(err)
	}
	return &project
}

var conditionsFolder = fstest.MapFS{
	"tasks.view.json":    {Data: []byte(`{}`)},
	"settings.view.json": {Data: []byte(`{}`)},
}

func conditionProblems(t *testing.T, project *Project) []Problem {
	t.Helper()
	var found []Problem
	for _, p := range CheckDesign(project, DesignOptions{Views: true, Data: conditionsFolder}) {
		if strings.HasPrefix(p.Code, "condition.") {
			found = append(found, p)
		}
	}
	return found
}

// TestAConditionNamingWhatTheWindowLacksIsAProblemWithAFix: a condition that names a
// component, data-source or view there is none of reads nothing, so it holds or fails
// for good. The check says so, offers the name meant, and the fixes leave none.
func TestAConditionNamingWhatTheWindowLacksIsAProblemWithAFix(t *testing.T) {
	project := conditionsProject(t)
	found := conditionProblems(t, project)
	byNode := map[string]Problem{}
	for _, p := range found {
		byNode[p.Node] = p
	}
	if len(found) != 3 {
		t.Fatalf("found %+v, want the component, the data-source and the view", found)
	}
	for node, want := range map[string]struct{ code, fix string }{
		"finding": {CodeConditionComponent, "Use search"},
		"empty":   {CodeConditionSource, "Use tasks"},
		"tip":     {CodeConditionView, "Use settings"},
	} {
		p := byNode[node]
		if p.Code != want.code || p.Group != GroupLogic || p.Severity != SeverityError || p.Property != PropVisibleWhen ||
			len(p.Fixes) != 1 || p.Fixes[0].Title != want.fix || p.Fixes[0].ID != FixConditionName {
			t.Errorf("%s: %+v, want %s with %q", node, p, want.code, want.fix)
		}
	}
	options := DesignOptions{Views: true, Data: conditionsFolder}
	fixed := project
	for range found {
		next := conditionProblems(t, fixed)
		var err error
		if fixed, _, err = ApplyFix(fixed, options, FixRequest{Problem: next[0].ID, Fix: FixConditionName}); err != nil {
			t.Fatal(err)
		}
	}
	if left := conditionProblems(t, fixed); len(left) != 0 {
		t.Fatalf("after the fixes: %+v", left)
	}
	described := map[string]string{}
	for _, item := range NodeConditions(fixed.Windows[0]) {
		described[item.Node.ID] = item.Condition.Describe()
	}
	want := map[string]string{"finding": "search value != ''", "empty": "tasks row count == 0", "tip": "window settings is open", "kept": "model.items row count > 0"}
	for node, text := range want {
		if described[node] != text {
			t.Errorf("%s reads %q after the fix, want %q", node, described[node], text)
		}
	}
	// Compiling the window no longer says the same about the component as well.
	_, issues, err := BuildWidgetsWithOptions(project.Windows[0], "", RenderOptions{})
	if err != nil {
		t.Fatal(err)
	}
	for _, issue := range issues {
		if issue.NodeID == "finding" {
			t.Errorf("compiling says it too: %s", issue.Message)
		}
	}
}
