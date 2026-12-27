package constructor

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/internal/viewgen"
)

// A rule that creates a record without what the record's object requires says so
// under its sentence, with a value the record it follows has, and a button that gives
// the field that value as one step of history. Once given, the advice is gone and the
// project passes wails3 edit check.
func TestARuleIsAdvisedWhatItsCreateLeavesOutAndGivesIt(t *testing.T) {
	views := copyFolder(t, stockViews)
	history := `{"version": 1, "name": "Restock", "table": "restock", "fields": [
	  {"id": "id", "name": "ID", "type": "int", "key": true},
	  {"id": "product", "name": "Product", "type": "string", "required": true},
	  {"id": "name", "name": "Name", "type": "string", "required": true},
	  {"id": "note", "name": "Note", "type": "string"}]}`
	if err := os.WriteFile(filepath.Join(views, "data", "restock.data.json"), []byte(history), 0o644); err != nil {
		t.Fatal(err)
	}
	setRuleAsCommand(t, views, "product", "restocked", "Restocked", []string{"update"}, nil,
		[]string{`{"type": "record.create", "params": {"object": "restock", "values": {"note": "Restocked"}}}`})
	e := openRulesTab(t, filepath.Join(views, "stock"+viewdoc.ViewFileSuffix))

	for field, value := range map[string]string{"product": "${event.id}", "name": "${event.name}"} {
		w, ok := e.UI.Lookup("rules:product:restocked:advice:0:" + field)
		if !ok || !strings.HasSuffix(w.Text, "Give it "+value+".") || !strings.Contains(w.Text, "would be undone") {
			t.Fatalf("the advice on %s is %v %q", field, ok, w.Text)
		}
	}
	before := folderState(t, views)
	pressWidget(t, e, "rules:product:restocked:advice:0:product:give")
	e.Tick()
	if _, ok := e.UI.Lookup("rules:product:restocked:advice:0:product"); ok {
		t.Fatalf("the advice on Product is still shown; status %q", e.Status)
	}
	if _, ok := e.UI.Lookup("rules:product:restocked:advice:0:name"); !ok {
		t.Fatal("the advice on Name went with Product's")
	}
	pressWidget(t, e, "rules:product:restocked:advice:0:name:give")
	e.Tick()

	objects, err := viewgen.Objects(filepath.Join(views, "data"))
	if err != nil {
		t.Fatal(err)
	}
	if advice := datalogic.AdviseRules(objects); len(advice) != 0 {
		t.Fatalf("after both were given the rules are still advised %+v", advice)
	}
	rule := string(readObject(t, views, "product").Rules[len(readObject(t, views, "product").Rules)-1].Actions[0])
	for _, want := range []string{`"product":"${event.id}"`, `"name":"${event.name}"`, `"note":"Restocked"`} {
		if !strings.Contains(strings.ReplaceAll(rule, " ", ""), want) {
			t.Errorf("the create is %s, without %s", rule, want)
		}
	}
	checkRulesData(t, views)

	undoStep(t, e)
	undoStep(t, e)
	if after := folderState(t, views); !mapsEqual(after, before) {
		t.Fatal("two undos do not put back the rule as it was before the two values were given")
	}
}
