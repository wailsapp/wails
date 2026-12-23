package viewdoc

import "fmt"

// MenuDefinition is one top-level menu container in a Constructor project.
// Menu data lives in the project's preserved "menus" field so newer project
// writers keep round-tripping without this editor understanding every field.
type MenuDefinition struct {
	ID    string     `json:"id,omitempty"`
	Name  string     `json:"name,omitempty"`
	Kind  string     `json:"kind,omitempty"`
	Items []MenuItem `json:"items,omitempty"`
}

// MenuItem is a nested entry in a MenuDefinition. Type is one of item,
// submenu, separator, or role. Event names a declared project event that is
// published when the item is selected.
type MenuItem struct {
	ID          string     `json:"id,omitempty"`
	Type        string     `json:"type,omitempty"`
	Label       string     `json:"label,omitempty"`
	Role        string     `json:"role,omitempty"`
	Accelerator string     `json:"accelerator,omitempty"`
	Event       string     `json:"event,omitempty"`
	Items       []MenuItem `json:"items,omitempty"`
}

// Menus decodes the project's menu definitions. The raw "menus" value remains
// untouched in Project.Extra so saving never rewrites what this editor does not change.
func (p *Project) Menus() ([]MenuDefinition, error) {
	if p == nil {
		return nil, fmt.Errorf("project is required")
	}
	return decodeLogic[MenuDefinition](p.Extra["menus"], "menus")
}
