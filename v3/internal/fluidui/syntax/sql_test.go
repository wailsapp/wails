package syntax

import (
	"reflect"
	"testing"
)

func TestSQLLexicalForms(t *testing.T) {
	source := "SeLeCt \"odd name\", [group], `table`, 'it''s fine', 12.5, :name, ?1\nFROM projects -- comment\nWHERE name = 'two\nlines'; /* block\ncomment */"
	spans := Highlight(source, SQL)
	want := map[string]Kind{"SeLeCt": Keyword, `"odd name"`: Property, "[group]": Property, "`table`": Property, "'it''s fine'": String, "12.5": Number, ":name": Variable, "?1": Variable, "-- comment": Comment, "'two": String, "lines'": String, "/* block": Comment, "comment */": Comment}
	for _, span := range spans {
		if kind, ok := want[source[span.Start:span.End]]; ok {
			if span.Kind != kind {
				t.Fatalf("token %q has kind %d, want %d", source[span.Start:span.End], span.Kind, kind)
			}
			delete(want, source[span.Start:span.End])
		}
	}
	if len(want) > 0 {
		t.Fatalf("missing tokens: %v", want)
	}
	if !SQL.Valid() {
		t.Fatal("SQL should be a valid language")
	}
}

func TestSQLIncrementalQuotedState(t *testing.T) {
	var doc Document
	for _, source := range []string{"SELECT 'first\nsecond';", "SELECT first\nsecond';", "SELECT /* first\nsecond */ x", "SELECT /* first */\nsecond */ x", "SELECT \"first\nsecond\" FROM x"} {
		doc.SetText(source, SQL)
		if got, want := doc.AppendSpans(nil, 0, len(source)), Highlight(source, SQL); !reflect.DeepEqual(got, want) {
			t.Fatalf("incremental SQL differs for %q: %v vs %v", source, got, want)
		}
	}
}
