package hints

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestNearest(t *testing.T) {
	for _, test := range []struct {
		name       string
		candidates []string
		want       string
	}{
		{"lable", []string{"label", "icon", "variant"}, "label"},
		{"Preferences.Name", []string{"preferences.name", "preferences.age"}, "preferences.name"},
		{"sparklez", []string{"sparkle", "sparkles", "spade"}, "sparkle"},
		{"colour", []string{"color", "gap"}, "color"},
		{"zzz", []string{"label", "icon"}, ""},
		{"x", nil, ""},
	} {
		if got := Nearest(test.name, test.candidates); got != test.want {
			t.Errorf("Nearest(%q) = %q, want %q", test.name, got, test.want)
		}
	}
	if got := DidYouMean("lable", []string{"label"}); got != "; did you mean label?" {
		t.Errorf("DidYouMean = %q", got)
	}
	if got := DidYouMean("zzzzzz", []string{"label"}); got != "" {
		t.Errorf("DidYouMean with nothing near = %q", got)
	}
}

func TestPosition(t *testing.T) {
	data := []byte("ab\ncd\ne")
	for _, test := range []struct{ offset, line, column int }{{0, 1, 1}, {1, 1, 2}, {3, 2, 1}, {4, 2, 2}, {6, 3, 1}, {99, 3, 2}} {
		if line, column := Position(data, test.offset); line != test.line || column != test.column {
			t.Errorf("Position(%d) = %d:%d, want %d:%d", test.offset, line, column, test.line, test.column)
		}
	}
}

type wrapped struct {
	Name string `json:"name"`
}

func (w *wrapped) UnmarshalJSON(data []byte) error {
	type plain wrapped
	var value plain
	if err := json.Unmarshal(data, &value); err != nil {
		return &Nested{Raw: data, Err: err}
	}
	return nil
}

func TestJSONGivesLineAndColumn(t *testing.T) {
	for name, test := range map[string]struct{ data, want string }{
		"syntax":          {"{\n  \"a\": 1,\n  }\n", "line 3, column 3: invalid character '}'"},
		"truncated":       {"{\n  \"a\": 1", "line 2, column 8: unexpected end of JSON input"},
		"wrong type":      {"{\n  \"count\": \"x\"\n}", `line 2, column 14: "count" must be a number, not string`},
		"nested location": {"{\n  \"inner\": {\n    \"name\": 3\n  }\n}", `line 3, column 13: "name" must be text, not number`},
	} {
		t.Run(name, func(t *testing.T) {
			var target struct {
				Inner wrapped `json:"inner"`
				Count int     `json:"count"`
			}
			got := JSON([]byte(test.data), json.Unmarshal([]byte(test.data), &target))
			if !strings.HasPrefix(got, test.want) {
				t.Fatalf("got %q, want the prefix %q", got, test.want)
			}
		})
	}
}

func TestNearestWords(t *testing.T) {
	icons := []string{"circle-plus", "circle", "plus", "trash", "trash-2", "house"}
	for name, want := range map[string]string{"plus-circle": "circle-plus", "trash-can": "trash", "Circle-Thing": "circle", "qqq": ""} {
		if got := NearestWords(name, icons); got != want {
			t.Errorf("%s: got %q, want %q", name, got, want)
		}
	}
}

// A name that is not one is answered with the names near it: what other toolkits call
// a thing, then typos, then names it contains or that contain it.
func TestNearestNamesFindAliasesTyposAndWords(t *testing.T) {
	types := []string{"button", "input", "text", "textarea", "date", "dialog", "radio-group", "select"}
	aliases := map[string]string{"textbox": "input", "modal": "dialog", "date-picker": "date", "missing": "nowhere"}
	for name, want := range map[string]string{
		"date-picker": "; did you mean date?",
		"textbox":     "; did you mean input or text?",
		"buton":       "; did you mean button?",
		"modal":       "; did you mean dialog?",
		"radio":       "; did you mean radio-group?",
		"Date_Picker": "; did you mean date?",
		"missing":     "",
		"zzzz":        "",
		"button":      "",
	} {
		if got := DidYouMeanAny(NearestNames(name, types, aliases)); got != want {
			t.Errorf("%s: %q, want %q", name, got, want)
		}
	}
	if got := NearestNames("text", []string{"text", "textarea", "texts", "context", "tex"}, nil); len(got) != 3 {
		t.Errorf("no more than three names are offered: %q", got)
	}
}
