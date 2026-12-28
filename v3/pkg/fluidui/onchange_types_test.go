package fluidui

import (
	"strings"
	"testing"
)

// Tabs and an accordion refuse an OnChange of the wrong type, as every other
// control does, instead of dropping it without a word.
func TestOnChangeRefusesTheWrongTypeEverywhere(t *testing.T) {
	for name, build := range map[string]func() Element{
		"tabs":      func() Element { return Tabs() },
		"accordion": func() Element { return Accordion() },
		"switch":    func() Element { return Switch() },
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if r := recover(); r == nil || !strings.HasPrefix(r.(string), "fluidui: ") {
					t.Fatalf("OnChange(func(int)) did not panic with a fluidui message: %v", r)
				}
			}()
			build().OnChange(func(int) {})
		})
	}
}
