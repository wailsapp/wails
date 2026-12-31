package constructor

import (
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/viewgen"
)

// revealRule goes to a rule of an object: the Rules tab on its object, the rule open
// for editing and scrolled into view, and the keyboard on its name, with the focus
// ring showing which rule it is.
func (e *Editor) revealRule(file, id string) {
	if dir := e.dataFolder(); e.rulesTab.folder != dir {
		e.rulesTab = rulesTabState{folder: dir} // as the tab starts on a folder it has not shown
	}
	if e.rulesTab.open == nil {
		e.rulesTab.open = map[string]bool{}
	}
	e.rulesTab.object = file
	e.rulesTab.open[file+":"+id] = true
	e.rulesTab.reveal = rulePrefix(file, id) + ":name"
	e.inspectorTab = rulesTabLabel
	e.inspectorDirty = true
	e.Status = "Rule " + id + " of " + file
	if object, err := viewgen.LoadObject(e.dataFolder(), file); err == nil {
		if at := slices.IndexFunc(object.Rules, func(r dataobject.Rule) bool { return r.ID == id }); at >= 0 {
			e.Status = "Rule " + ruleName(object.Rules[at]) + " of " + object.Name
		}
	}
}

// revealPending focuses the rule revealRule went to, once the Rules tab is built.
func (e *Editor) revealPending() {
	if e.rulesTab.reveal == "" || e.inspectorTab != rulesTabLabel {
		return
	}
	e.UI.FocusWidget(e.rulesTab.reveal)
	e.rulesTab.reveal = ""
}

// ruleLinks are a button under a "Used by" line for each rule among uses, which goes
// to that rule.
func (p *dataPage) ruleLinks(prefix string, uses []viewgen.Use) {
	seen := map[string]bool{}
	for _, use := range uses {
		id, isRule := strings.CutPrefix(use.Node, "rule ")
		if !isRule {
			continue
		}
		file := strings.TrimSuffix(path.Base(filepath.ToSlash(use.File)), dataobject.Extension)
		key := file + ":" + id
		if seen[key] {
			continue
		}
		seen[key] = true
		label := "Go to rule " + id
		if object, err := viewgen.LoadObject(p.e.dataFolder(), file); err == nil {
			if at := slices.IndexFunc(object.Rules, func(r dataobject.Rule) bool { return r.ID == id }); at >= 0 {
				label = "Go to rule " + ruleName(object.Rules[at])
			}
		}
		p.button(prefix+":rule:"+key, label, func() { p.e.revealRule(file, id) })
	}
}
