package commands

import (
	"reflect"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/dataobject"
)

// The help for a new object's fields names every type a data file can hold, in the
// command and in its agent tool, so a person or an agent reading it can use each one.
func TestANewObjectsFieldsHelpNamesEveryType(t *testing.T) {
	for _, c := range []struct {
		name string
		of   any
		tag  string
	}{
		{"wails3 edit data new --fields", EditDataNewOptions{}, "description"},
		{"wails_data_new fields", mcpDataNewInput{}, "jsonschema"},
	} {
		field, ok := reflect.TypeOf(c.of).FieldByName("Fields")
		if !ok {
			t.Fatalf("%s has no Fields", c.name)
		}
		help := field.Tag.Get(c.tag)
		for _, name := range dataobject.TypeNames() {
			if !strings.Contains(help, name) {
				t.Errorf("%s does not name the type %s: %q", c.name, name, help)
			}
		}
	}
}
