package importer

import "testing"

// The runtime binds a record's text, number and yes-or-no fields to a form's
// controls, and a list of text is not one control's value. The probe must find
// them so, or every imported form would lose its fields.
func TestTheProbeFindsTheFieldsAFormCanEdit(t *testing.T) {
	for _, kind := range []string{"string", "text", "bool", "float64"} {
		if !editable(kind) {
			t.Errorf("a %s field is not editable", kind)
		}
	}
	if editable("[]string") {
		t.Error("a list of text is editable in one control")
	}
}
