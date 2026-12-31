package datalogic

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// A count condition's filterBy and where read the fields of the rows it counts, as a
// bound table's do. One that names something the object does not have counts no rows
// at all, or every one, whatever the data holds. This check reads them against the
// data file of the data-source the condition counts, and offers the field it most
// likely meant; viewdoc's own conditions check finds the components, data-sources and
// views a condition names.

// The codes of what checkConditions finds.
const (
	// CodeConditionField is a count condition filtering by a field its rows do not have.
	CodeConditionField = "condition.field"
	// CodeConditionWhere is a count condition whose where cannot run over its rows.
	CodeConditionWhere = "condition.where"
)

func init() { viewdoc.RegisterDesignCheck("condition-fields", checkConditions) }

func checkConditions(project *viewdoc.Project, context *viewdoc.DesignContext) []viewdoc.Problem {
	files := context.Options.Data
	if files == nil {
		return nil
	}
	var found []viewdoc.Problem
	for _, w := range project.Windows {
		objects := map[string]*Logic{}
		w.Root.Walk(func(node *viewdoc.Node) bool {
			if node.Type != viewdoc.DataSourceType {
				return true
			}
			props := viewdoc.NodeProps(node)
			object, _ := props["object"].(string)
			name, _ := props["name"].(string)
			if name == "" {
				name = object + "s"
			}
			if logic := readLogic(files, object); logic != nil {
				objects[name] = logic
			}
			return true
		})
		for _, item := range viewdoc.NodeConditions(w) {
			c := item.Condition
			logic := objects[strings.TrimSuffix(c.Source, ".rows")]
			if c.Kind != viewdoc.ConditionRowCount || logic == nil {
				continue
			}
			add := func(code, message string, fix *viewdoc.Fix) {
				p := viewdoc.Problem{Code: code, Severity: viewdoc.SeverityError, Group: viewdoc.GroupLogic,
					Window: w.ID, Node: item.Node.ID, Property: item.Property, Message: message}
				if fix != nil {
					p.Fixes = []viewdoc.Fix{*fix}
				}
				found = append(found, p)
			}
			if by := viewdoc.FieldOf(c.FilterBy); by != "" && !slices.Contains(logic.names(), by) {
				var fix *viewdoc.Fix
				if near := logic.nearestName(by); near != "" {
					fixed := c
					fixed.FilterBy = near
					f := viewdoc.SetPropFix(FixSourceName, "Filter by "+near, item.Node.ID, item.Property, fixed.Map(), true)
					fix = &f
				}
				add(CodeConditionField, fmt.Sprintf("%s filters the rows of %s by %s, which %s has no field or computed value called, so it counts none. It has %s.",
					item.Property, strconv.Quote(c.Source), by, logic.object.Name, strings.Join(logic.names(), ", ")), fix)
			}
			if c.Where == "" {
				continue
			}
			if _, err := logic.Query(Arrangement{Where: c.Where}); err != nil {
				var fix *viewdoc.Fix
				if respelt, near, ok := logic.respellWhere(c.Where); ok {
					fixed := c
					fixed.Where = respelt
					f := viewdoc.SetPropFix(FixSourceName, "Read "+near, item.Node.ID, item.Property, fixed.Map(), true)
					fix = &f
				}
				add(CodeConditionWhere, fmt.Sprintf("%s counts the rows of %s where %s, which cannot run over them: %v", item.Property, strconv.Quote(c.Source), c.Where, err), fix)
			}
		}
	}
	return found
}
