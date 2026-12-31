package datasamples

import "github.com/wailsapp/wails/v3/internal/dataobject"

// referencedFile is the file of the object field's records point at, or ""
// for a field that holds a value of its own.
func referencedFile(field dataobject.Field) string {
	return field.References
}
