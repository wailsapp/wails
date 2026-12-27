package constructor

import (
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// A rule's value-of menus hold the record's fields, then, on a rule that follows an
// update or a delete, the same fields as they were. Listed flat, the values from
// before doubled a long menu and put "The write" a field count of presses away. Here
// the fields stay at the top, where most choices are, the values from before open
// from one entry, and typing filters every level: "qty" finds Qty and, under Before
// the change, Qty as it was.

// ruleValueMenu is values (ruleValues) with the values from before under one entry.
func ruleValueMenu(values []fluidui.SelectOption) []fluidui.SelectOption {
	var menu, before []fluidui.SelectOption
	for _, option := range values {
		if strings.HasPrefix(option.Value, "${event.before.") {
			option.Label = strings.TrimSuffix(option.Label, " before")
			before = append(before, option)
			continue
		}
		menu = append(menu, option)
	}
	if len(before) == 0 {
		return menu
	}
	group := fluidui.SelectOption{Value: "rules:before", Label: "Before the change", Children: before}
	// The write comes last, after the fields and their values from before.
	if last := len(menu) - 1; last >= 0 && menu[last].Value == "${event.action}" {
		return append(append(menu[:last:last], group), menu[last])
	}
	return append(menu, group)
}
