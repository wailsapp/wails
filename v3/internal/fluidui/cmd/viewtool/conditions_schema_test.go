package main

import (
	"os"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// What an agent is told about a component's conditions and remembered value comes
// from here: wails3 edit list is the listing wails_view_catalog returns, and wails3
// edit check is what wails_view_write and wails_view_check report.

// TestTheListingDescribesConditionsAndRemember: every component a condition can hide
// lists visibleWhen and enabledWhen with what they take, and the controls that can
// keep their value list remember; a button does not.
func TestTheListingDescribesConditionsAndRemember(t *testing.T) {
	listed, err := listing(fstest.MapFS{})
	if err != nil {
		t.Fatal(err)
	}
	props := map[string]map[string]listedProperty{}
	for _, component := range listed["components"].([]listedComponent) {
		props[component.Type] = map[string]listedProperty{}
		for _, p := range component.Props {
			props[component.Type][p.Name] = p
		}
	}
	for _, kind := range []string{"button", "text", "slider", "input", "table"} {
		for _, key := range []string{viewdoc.PropVisibleWhen, viewdoc.PropEnabledWhen} {
			p, ok := props[kind][key]
			if !ok || p.Type != "json" || !strings.Contains(p.Help, `"source"`) && !strings.Contains(p.Help, `"node"`) {
				t.Errorf("%s lists %s as %+v", kind, key, p)
			}
		}
	}
	if help := props["button"][viewdoc.PropVisibleWhen].Help; !strings.Contains(help, `"count"`) || !strings.Contains(help, `"window"`) || !strings.Contains(help, `"checked"`) {
		t.Errorf("visibleWhen's help does not say what it takes: %s", help)
	}
	for _, kind := range []string{"slider", "switch", "checkbox", "input", "textarea", "select", "radio-group", "toggle-group"} {
		if p, ok := props[kind][viewdoc.PropRemember]; !ok || p.Type != "bool" || p.Help == "" {
			t.Errorf("%s lists remember as %+v", kind, p)
		}
	}
	if _, ok := props["button"][viewdoc.PropRemember]; ok {
		t.Errorf("a button lists remember, which it cannot do")
	}
	if _, ok := props["data-source"][viewdoc.PropVisibleWhen]; ok {
		t.Errorf("a data-source, which shows nothing, lists visibleWhen")
	}
	guide, err := os.ReadFile("../../../templates/_views/AGENTS.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, word := range []string{"`visibleWhen`", "`enabledWhen`", `"remember": true`} {
		if !strings.Contains(string(guide), word) {
			t.Errorf("the agents' guide does not mention %s", word)
		}
	}
}

// TestTheCheckRefusesAConditionOrRememberThatDoesNotRead: a malformed visibleWhen,
// enabledWhen or remember fails wails3 edit check, naming the node and the property,
// and saying what it takes.
func TestTheCheckRefusesAConditionOrRememberThatDoesNotRead(t *testing.T) {
	for _, bad := range []struct{ prop, value, says string }{
		{viewdoc.PropVisibleWhen, `{"source": "tasks"}`, "needs count"},
		{viewdoc.PropVisibleWhen, `"not a condition"`, "a condition is an object"},
		{viewdoc.PropEnabledWhen, `{"node": "a", "value": "x", "checked": true}`, "sets value"},
		{viewdoc.PropEnabledWhen, `{"source": "tasks", "node": "a", "count": "> 0"}`, "names one of"},
		{viewdoc.PropVisibleWhen, `{"window": "settings", "open": "maybe"}`, "true or false"},
		{viewdoc.PropRemember, `"yes"`, ""},
	} {
		files := fstest.MapFS{"a.view.json": viewFile(`{"id": "a", "type": "input", "props": {"label": "A"}},
			{"id": "x", "type": "input", "props": {"label": "X", "` + bad.prop + `": ` + bad.value + `}}`)}
		err := runCheck(files, false)
		if err == nil || !strings.Contains(err.Error(), "node x property "+bad.prop) || !strings.Contains(err.Error(), bad.says) {
			t.Errorf("%s %s gave %v", bad.prop, bad.value, err)
		}
	}
	good := fstest.MapFS{"a.view.json": viewFile(`{"id": "a", "type": "checkbox", "props": {"label": "A"}},
		{"id": "x", "type": "input", "props": {"label": "X", "remember": true, "enabledWhen": {"node": "a", "checked": true}}}`)}
	if err := runCheck(good, false); err != nil && strings.Contains(err.Error(), "node x") {
		t.Errorf("a condition that reads fails the check: %v", err)
	}
}

// TestTheCheckOffersTheNameAConditionMeant: what wails_view_check gives an agent for a
// condition naming a component there is none of carries the fix to the one meant.
func TestTheCheckOffersTheNameAConditionMeant(t *testing.T) {
	files := fstest.MapFS{"a.view.json": viewFile(`{"id": "search", "type": "input", "props": {"label": "Search"}},
		{"id": "finding", "type": "text", "props": {"text": "Finding", "visibleWhen": {"node": "serch", "value": "!= ''"}}}`)}
	for _, p := range designProblems(files, "a.view.json") {
		if p.Code == viewdoc.CodeConditionComponent && p.Node == "finding" {
			if len(p.Fixes) != 1 || p.Fixes[0].ID != viewdoc.FixConditionName || p.Fixes[0].Title != "Use search" {
				t.Fatalf("the problem's fixes are %+v", p.Fixes)
			}
			return
		}
	}
	t.Fatalf("the check does not report the misspelt component: %+v", designProblems(files, "a.view.json"))
}
