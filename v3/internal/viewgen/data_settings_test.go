package viewgen

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/dataobject"
)

func settingsObject(t *testing.T) *dataobject.Object {
	t.Helper()
	object := dataobject.New("product")
	for _, field := range [][2]string{{"Name", "string"}, {"Qty", "float64"}, {"Code", "int"}, {"Tags", "[]string"}} {
		if _, _, err := object.AddField(field[0], field[1]); err != nil {
			t.Fatal(err)
		}
	}
	return object
}

func TestFieldSettingsChangeOnlyWhatTheySay(t *testing.T) {
	object := settingsObject(t)
	label, kind, required := " Quantity ", "int", true
	if err := ApplyFieldSettings(object, "qty", FieldSettings{Label: &label, Type: &kind, Required: &required}); err != nil {
		t.Fatal(err)
	}
	qty, _ := object.Field("Qty")
	if qty.Label != "Quantity" || qty.Type != "int" || !qty.Required || qty.Key {
		t.Fatalf("qty = %+v", qty)
	}
	if err := ApplyFieldSettings(object, "code", FieldSettings{Key: true}); err != nil {
		t.Fatal(err)
	}
	if object.Key().Name != "Code" {
		t.Fatalf("the key is %s", object.Key().Name)
	}
	keys := 0
	for _, field := range object.Fields {
		if field.Key {
			keys++
		}
	}
	if keys != 1 {
		t.Fatalf("%d keys", keys)
	}
	for name, settings := range map[string]FieldSettings{"nothing": {}, "a type": {Type: new(string)}} {
		if err := ApplyFieldSettings(object, "qty", settings); err == nil {
			t.Errorf("%s was not refused", name)
		}
	}
	if err := ApplyFieldSettings(object, "cost", FieldSettings{Key: true}); err == nil || !strings.Contains(err.Error(), "no field cost") {
		t.Fatalf("err = %v", err)
	}
}

func TestComputedValuesAreAddedChangedAndRemovedByName(t *testing.T) {
	object := settingsObject(t)
	object.Computed = []dataobject.Computed{{ID: "qty_2", Name: "Other", Expr: "1"}}
	if err := ApplyComputed(object, "stock value", " qty * 2 ", nil); err != nil {
		t.Fatal(err)
	}
	if got := object.Computed[1]; got.ID != "stock_value" || got.Name != "StockValue" || got.Expr != "qty * 2" {
		t.Fatalf("added %+v", got)
	}
	if id := ComputedID(object, "Qty"); id != "qty_3" {
		t.Fatalf("ComputedID = %q: it must miss the field's ID and the other value's", id)
	}
	label := "Stock value"
	if err := ApplyComputed(object, "stockValue", "qty * 3", &label); err != nil {
		t.Fatal(err)
	}
	if len(object.Computed) != 2 || object.Computed[1].Expr != "qty * 3" || object.Computed[1].Label != label {
		t.Fatalf("changed %+v", object.Computed)
	}
	if err := ApplyComputed(object, "StockValue", "  ", nil); err == nil {
		t.Fatal("an empty expression was taken")
	}
	if err := ApplyComputed(object, "9 lives", "1", nil); err == nil {
		t.Fatal("a name that cannot be Go was taken")
	}
	if err := ApplyRemoveComputed(object, "stock_value"); err != nil || len(object.Computed) != 1 {
		t.Fatalf("remove: %v, %+v", err, object.Computed)
	}
	if err := ApplyRemoveComputed(object, "StockValue"); err == nil {
		t.Fatal("removed a value that is not there")
	}
}

// A tool's JSON and a person's typing come to the same stored value.
func TestSampleValuesFromJSONMatchWhatIsTyped(t *testing.T) {
	object := settingsObject(t)
	field := func(name string) dataobject.Field {
		found, _ := object.Field(name)
		return *found
	}
	for _, check := range []struct {
		field string
		given any
		typed string
	}{
		{"Qty", 4.5, "4.5"},
		{"Qty", "4.5", "4.5"},
		{"Code", float64(12), "12"},
		{"Code", 12, "12"},
		{"Name", float64(7), "7"},
		{"Tags", []any{"a", "b, c"}, `["a", "b, c"]`},
		{"Tags", "a, b", "a, b"},
	} {
		fromJSON, err := SampleValue(field(check.field), check.given)
		if err != nil {
			t.Fatalf("%s %v: %v", check.field, check.given, err)
		}
		typed, problem := ParseSample(field(check.field), check.typed)
		if problem != "" {
			t.Fatalf("%s %q: %s", check.field, check.typed, problem)
		}
		a, _ := json.Marshal(fromJSON)
		b, _ := json.Marshal(typed)
		if string(a) != string(b) {
			t.Errorf("%s: %v gives %s, and typing %q gives %s", check.field, check.given, a, check.typed, b)
		}
	}
	for _, check := range []struct {
		field string
		given any
	}{{"Code", 1.5}, {"Qty", "lots"}, {"Qty", []any{"a"}}, {"Tags", []any{1.0}}, {"Qty", map[string]any{}}} {
		if _, err := SampleValue(field(check.field), check.given); err == nil {
			t.Errorf("%s took %v", check.field, check.given)
		}
	}
}

func TestSamplesReplaceTheOnesThereAndSeedOnlyWhatThereIs(t *testing.T) {
	object := settingsObject(t)
	on := true
	if err := ApplySamples(object, []map[string]any{{"Name": "Cable", "qty": 12.0}}, &on); err != nil {
		t.Fatal(err)
	}
	if len(object.Samples) != 1 || object.Samples[0]["name"] != "Cable" || !object.Seed {
		t.Fatalf("samples %v, seed %v", object.Samples, object.Seed)
	}
	if err := ApplySamples(object, []map[string]any{{"cost": 1.0}}, nil); err == nil || !strings.Contains(err.Error(), "sample 1") {
		t.Fatalf("err = %v", err)
	}
	if err := ApplySamples(object, nil, nil); err != nil || object.Samples != nil || object.Seed {
		t.Fatalf("no samples leave nothing to seed: %v, %v, %v", err, object.Samples, object.Seed)
	}
}

func TestRulesAreWrittenTheSameHoweverTheyAreGiven(t *testing.T) {
	object := settingsObject(t)
	spaced := dataobject.Rule{Name: "Say hello!", On: []string{"create"}, Actions: []json.RawMessage{json.RawMessage(`{"type": "notification.send", "params": {"title": "<Hi>", "n": 1.50}}`)}}
	if err := ApplyRule(object, spaced); err != nil {
		t.Fatal(err)
	}
	if object.Rules[0].ID != "say-hello" {
		t.Fatalf("ID = %q", object.Rules[0].ID)
	}
	if got := string(object.Rules[0].Actions[0]); got != `{"params":{"n":1.50,"title":"<Hi>"},"type":"notification.send"}` {
		t.Fatalf("action written as %s", got)
	}
	if err := ApplyRule(object, dataobject.Rule{Name: "Say hello", On: []string{"update"}, Actions: spaced.Actions}); err != nil {
		t.Fatal(err)
	}
	if object.Rules[1].ID != "say-hello-2" {
		t.Fatalf("a second rule's ID = %q", object.Rules[1].ID)
	}
	if err := ApplyRule(object, dataobject.Rule{ID: "say-hello", On: []string{"delete"}, Actions: spaced.Actions}); err != nil || len(object.Rules) != 2 || object.Rules[0].On[0] != "delete" {
		t.Fatalf("replace: %v, %+v", err, object.Rules)
	}
	if err := ApplyRule(object, dataobject.Rule{On: []string{"create"}, Actions: []json.RawMessage{json.RawMessage(`{`)}}); err == nil {
		t.Fatal("an action that is not JSON was taken")
	}
	if err := ApplyRemoveRule(object, "say-hello"); err != nil || len(object.Rules) != 1 {
		t.Fatalf("remove: %v", err)
	}
	if err := ApplyRemoveRule(object, "say-hello"); err == nil {
		t.Fatal("removed a rule that is not there")
	}
}

// What a value may be is set and taken away the same way, and what no record could meet
// is left for Validate to refuse.
func TestFieldSettingsSayWhatAValueMayBe(t *testing.T) {
	object := settingsObject(t)
	zero, ten, length, on := 0.0, 10.0, 40, true
	choices := []string{" Calm ", "Busy"}
	calm, now := "Calm", "now"
	if err := ApplyFieldSettings(object, "name", FieldSettings{Choices: &choices, Default: &calm, Unique: &on, MaxLength: &length}); err != nil {
		t.Fatal(err)
	}
	if err := ApplyFieldSettings(object, "qty", FieldSettings{Min: &zero, ExclusiveMax: &ten}); err != nil {
		t.Fatal(err)
	}
	name, _ := object.Field("name")
	qty, _ := object.Field("qty")
	if strings.Join(name.Choices, "|") != "Calm|Busy" || name.Default != "Calm" || !name.Unique || *name.MaxLength != 40 || *qty.Min != 0 || *qty.ExclusiveMax != 10 || qty.Max != nil {
		t.Fatalf("name %+v, qty %+v", name, qty)
	}
	if err := object.Validate(); err != nil {
		t.Fatal(err)
	}
	if err := ApplyFieldSettings(object, "name", FieldSettings{Clear: []string{"choices", "default", "unique", "maxLength"}, OnUpdate: &now}); err != nil {
		t.Fatal(err)
	}
	if err := ApplyFieldSettings(object, "qty", FieldSettings{Clear: []string{"min", "exclusiveMax"}}); err != nil {
		t.Fatal(err)
	}
	name, _ = object.Field("name")
	qty, _ = object.Field("qty")
	if name.Choices != nil || name.Default != "" || name.Unique || name.MaxLength != nil || name.OnUpdate != "now" || qty.Min != nil || qty.ExclusiveMax != nil {
		t.Fatalf("not taken away: name %+v, qty %+v", name, qty)
	}
	none := []string{}
	if err := ApplyFieldSettings(object, "name", FieldSettings{Choices: &none}); err != nil || name.Choices != nil {
		t.Fatalf("an empty list of choices: %v, %v", err, name.Choices)
	}
	for what, settings := range map[string]FieldSettings{
		"an unknown key":          {Clear: []string{"colour"}},
		"given and cleared":       {Default: &calm, Clear: []string{"default"}},
		"the type, not clearable": {Clear: []string{"type"}},
	} {
		if err := ApplyFieldSettings(object, "name", settings); err == nil {
			t.Errorf("%s was taken", what)
		}
	}
	if err := ApplyFieldSettings(object, "name", FieldSettings{Min: &zero}); err != nil {
		t.Fatal(err)
	}
	if err := object.Validate(); err == nil || !strings.Contains(err.Error(), "min is for an int or float64 field") {
		t.Fatalf("a bound on a string validates: %v", err)
	}
}

// A computed value given again by the name it was first given, spaced or dashed, is
// that value, which takes the new expression; no second one is added.
func TestApplyComputedFindsAValueByTheNameItWasGiven(t *testing.T) {
	for _, name := range []string{"stock value", "stock-value"} {
		object := presetObject(t, [2]string{"Qty", "int"}, [2]string{"Price", "float64"})
		for _, expression := range []string{"qty * price", "qty * price * 2"} {
			if err := ApplyComputed(object, name, expression, nil); err != nil {
				t.Fatal(err)
			}
		}
		if len(object.Computed) != 1 || object.Computed[0].Expr != "qty * price * 2" {
			t.Errorf("%q twice made %+v", name, object.Computed)
		}
	}
}

// A list typed as JSON is what the same list given as a value is: [] is an empty
// list, not no value, and an item that is not text is refused.
func TestAListTypedAsJSONIsTheListGiven(t *testing.T) {
	field := dataobject.Field{ID: "tags", Name: "Tags", Type: "[]string"}
	typed, problem := ParseSample(field, "[]")
	given, err := SampleValue(field, []any{})
	if problem != "" || err != nil {
		t.Fatal(problem, err)
	}
	if a, b := mustJSON(t, typed), mustJSON(t, given); a != "[]" || b != "[]" {
		t.Errorf("[] typed is %s, given %s", a, b)
	}
	if _, problem := ParseSample(field, "[null]"); problem == "" {
		t.Error("[null] was taken as a list of text")
	}
	if _, err := SampleValue(field, []any{nil}); err == nil {
		t.Error("a list holding nothing was taken as a list of text")
	}
}

func mustJSON(t *testing.T, value any) string {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// A whole number given as a Go integer is the number typed, to the last digit.
func TestAWholeNumberGivenAsAnIntegerIsExact(t *testing.T) {
	field := dataobject.Field{ID: "count", Name: "Count", Type: "int"}
	typed, problem := ParseSample(field, "9007199254740993")
	if problem != "" {
		t.Fatal(problem)
	}
	for _, value := range []any{int64(9007199254740993), int(9007199254740993)} {
		if got, err := SampleValue(field, value); err != nil || got != typed {
			t.Errorf("%T %v is %v (%v), typed %v", value, value, got, err, typed)
		}
	}
	price := dataobject.Field{ID: "price", Name: "Price", Type: "float64"}
	if got, err := SampleValue(price, 12); err != nil || got != 12.0 {
		t.Errorf("12 for a number is %v (%v)", got, err)
	}
}

// A rule's condition or action that holds more than one JSON value, or a value and
// text after it, is refused rather than cut short.
func TestARulesPartsAreOneJSONValueEach(t *testing.T) {
	for _, raw := range []string{`{"type": "log"}]`, `{"type": "log"} {"type": "log"}`, `{"type": "log"} x`} {
		object := presetObject(t, [2]string{"Title", "string"})
		err := ApplyRule(object, dataobject.Rule{Name: "Log", On: []string{"create"}, Actions: []json.RawMessage{json.RawMessage(raw)}})
		if err == nil {
			t.Errorf("%s was taken as %s", raw, object.Rules[0].Actions[0])
		}
	}
	object := presetObject(t, [2]string{"Title", "string"})
	if err := ApplyRule(object, dataobject.Rule{Name: "Log", On: []string{"create"}, Actions: []json.RawMessage{json.RawMessage(" {\"type\": \"log\", \"n\": 1.50} \n")}}); err != nil || string(object.Rules[0].Actions[0]) != `{"n":1.50,"type":"log"}` {
		t.Errorf("one value with spaces about it: %v %s", err, object.Rules)
	}
}
