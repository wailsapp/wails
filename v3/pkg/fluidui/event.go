package fluidui

import "fmt"

func eventText(e Event) string {
	if e.Value == nil {
		return fmt.Sprintf("%s: %s", e.ID, e.Type)
	}
	return fmt.Sprintf("%s: %s → %v", e.ID, e.Type, e.Value)
}
