package viewgen

import (
	"encoding/json"
	"testing"

	"github.com/wailsapp/wails/v3/internal/dataobject"
)

// A form chooses a reference from the records it can point at, and a Pick many is a
// toggle-group of many over a link's picks. These are the controls a made view's form
// and an imported Constructor form both have.
func TestAFormChoosesAReferenceAndPicksManyThroughALink(t *testing.T) {
	for _, c := range []struct {
		field dataobject.Field
		want  string
	}{
		{dataobject.Field{ID: "customer", Name: "Customer", Type: "int", References: "customer"},
			`{"id":"field-customer","type":"select","props":{"label":"Customer","placeholder":"Choose customer"},` +
				`"bindings":{"items":{"source":"orders.options.customer","mode":"oneWay"},"value":{"source":"orders.current.customer","mode":"twoWay"}}}`},
	} {
		if got := string(FormControl("orders", c.field)); got != c.want {
			t.Errorf("%s is\n%s\nwant\n%s", c.field.ID, got, c.want)
		}
	}
	link := dataobject.Link{Name: "order-tag", Picked: "tag"}
	want := `{"id":"picks-order-tag","type":"toggle-group","props":{"label":"Tags","multiple":true},` +
		`"bindings":{"items":{"source":"orders.picks.order-tag.options","mode":"oneWay"},"value":{"source":"orders.picks.order-tag","mode":"twoWay"}}}`
	if got := string(PickManyControl("orders", link, &dataobject.Object{Name: "Tag"})); got != want {
		t.Errorf("a Pick many is\n%s\nwant\n%s", got, want)
	}
	var none json.RawMessage
	if got := FormControl("orders", dataobject.Field{ID: "tags", Name: "Tags", Type: "[]string"}); string(got) != string(none) {
		t.Errorf("a list of text has a control: %s", got)
	}
}
