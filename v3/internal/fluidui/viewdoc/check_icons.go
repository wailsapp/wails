package viewdoc

import (
	"fmt"
	"slices"
)

// CodeRenamedIcon is a retired Lucide name, which still draws as the icon it
// became. The fix writes the new name, so the file keeps drawing when the old one
// is dropped.
const CodeRenamedIcon = "render.renamed-icon"

func init() { RegisterDesignCheck("icons", checkIcons) }

func checkIcons(project *Project, _ *DesignContext) []Problem {
	var found []Problem
	for _, w := range project.Windows {
		w.Root.Walk(func(n *Node) bool {
			spec, ok := Component(n.Type)
			if !ok {
				return true
			}
			for _, key := range sortedStringKeys(n.Props) {
				name, _ := n.Props[key].(string)
				renamed := lucideRenamed[name]
				if renamed == "" || !slices.ContainsFunc(spec.Props, func(field PropertySpec) bool { return field.Key == key && field.Type == "icon" }) {
					continue
				}
				found = append(found, Problem{Code: CodeRenamedIcon, Severity: SeverityInfo, Group: GroupLayout, Window: w.ID, Node: n.ID, Property: key,
					Message: fmt.Sprintf("Lucide renamed the icon %q to %q. It still draws; use the new name so it keeps drawing.", name, renamed),
					Fixes:   []Fix{{ID: FixUseIcon, Title: fmt.Sprintf("Use %q", renamed), Property: key, All: true, action: setPropFix{node: n.ID, key: key, value: renamed}}}})
			}
			return true
		})
	}
	return found
}
