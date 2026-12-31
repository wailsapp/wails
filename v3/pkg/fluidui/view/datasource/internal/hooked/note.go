package hooked

import "errors"

// BeforeSave is handwritten Go beside a generated struct, as a project's would be.
func (n *Note) BeforeSave() error {
	if n.Title == "" {
		return errors.New("a note needs a title")
	}
	n.Stamp = "stamped"
	return nil
}
