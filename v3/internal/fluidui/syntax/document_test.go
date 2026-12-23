package syntax

import (
	"math/rand"
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestLanguages(t *testing.T) {
	cases := []struct {
		language      Language
		source, token string
		kind          Kind
	}{
		{Go, "package main\nfunc greet() { println(`hello\nworld`) } // note", "func", Keyword},
		{Go, "var π = 0x1.fp+2", "0x1.fp+2", Number},
		{Go, "/* first\nsecond */ var x = 2", "second */", Comment},
		{JSON, `{"name": "native", "value": -1.5e+2, "ready": true}`, `"name"`, Property},
		{JSON, `{"value": -1.5e+2}`, "1.5e+2", Number},
		{JavaScript, "export const greet = (name) => `hello ${name}`; // hi", "export", Keyword},
		{TypeScript, "interface Person { readonly name: string }", "readonly", Keyword},
		{Python, "async def greet(name):\n    return \"\"\"hello\nworld\"\"\" # note", "world\"\"\"", String},
		{Shell, "if [ -n \"$HOME\" ]; then\necho ${USER}\nfi", "${USER}", Variable},
		{Shell, "cat <<'EOF'\n$HOME # literal\nEOF\necho done", "$HOME # literal", String},
	}
	for _, test := range cases {
		t.Run(string(test.language)+"/"+test.token, func(t *testing.T) {
			spans := Highlight(test.source, test.language)
			for _, span := range spans {
				if test.source[span.Start:span.End] == test.token && span.Kind == test.kind {
					return
				}
			}
			t.Fatalf("missing %q kind %d: %+v", test.token, test.kind, spans)
		})
	}
}

func TestIncrementalMatchesFresh(t *testing.T) {
	rng := rand.New(rand.NewSource(49))
	for _, language := range []Language{Go, JSON, JavaScript, TypeScript, Python, Shell, SQL} {
		var d Document
		source := "func greet() {\n/* comment\nend */\nreturn `hello`\n}\n"
		for range 200 {
			at := rng.Intn(len(source) + 1)
			pieces := []string{"\n", "/*", "*/", "\"", "`", "'", "# hi", "x", ""}
			end := min(len(source), at+rng.Intn(3))
			source = source[:at] + pieces[rng.Intn(len(pieces))] + source[end:]
			d.SetText(source, language)
			got := d.AppendSpans(nil, 0, len(source))
			want := Highlight(source, language)
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("%s incremental mismatch for %q", language, source)
			}
		}
	}
}

func TestTokenRangesAndCache(t *testing.T) {
	source := "var café = \"猫 🐳\" // unicode\n"
	var d Document
	d.SetText(source, Go)
	for _, span := range d.AppendSpans(nil, 0, len(source)) {
		if !utf8.ValidString(source[span.Start:span.End]) {
			t.Fatal("split UTF-8 token")
		}
	}
	if n := testing.AllocsPerRun(100, func() { d.SetText(source, Go) }); n != 0 {
		t.Fatalf("unchanged document allocates %g", n)
	}
	d.SetText(source, Plain)
	if len(d.AppendSpans(nil, 0, len(source))) != 0 {
		t.Fatal("plain text retained colours")
	}
}

func FuzzHighlight(f *testing.F) {
	f.Add("/* x */ var a = `hello`\n")
	f.Add("\"é🐳\\\"\"\x00")
	f.Fuzz(func(t *testing.T, text string) {
		if len(text) > 65536 {
			t.Skip()
		}
		for _, language := range []Language{Go, JSON, JavaScript, TypeScript, Python, Shell, SQL} {
			end := 0
			for _, span := range Highlight(text, language) {
				if span.Start < end || span.End <= span.Start || span.End > len(text) {
					t.Fatalf("invalid span %+v", span)
				}
				end = span.End
			}
		}
	})
}

var result []Span

func BenchmarkHighlight(b *testing.B) {
	source := strings.Repeat("func greet(name string) string { // native UI\n return \"hello \" + name\n}\n", 256)
	b.SetBytes(int64(len(source)))
	b.ReportAllocs()
	for b.Loop() {
		result = Highlight(source, Go)
	}
}

func BenchmarkHighlightLongStrings(b *testing.B) {
	source := strings.Repeat("var text = `"+strings.Repeat("x", 4096)+"`\n", 32)
	b.SetBytes(int64(len(source)))
	b.ReportAllocs()
	for b.Loop() {
		result = Highlight(source, Go)
	}
}

func BenchmarkDocument(b *testing.B) {
	source := strings.Repeat("var message = `hello world`\n", 4096)
	var d Document
	d.SetText(source, Go)
	b.Run("Unchanged", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			d.SetText(source, Go)
		}
	})
	b.Run("EditMiddle", func(b *testing.B) {
		edited := source[:len(source)/2] + "/* changed */\n" + source[len(source)/2:]
		b.ReportAllocs()
		for b.Loop() {
			d.SetText(edited, Go)
			d.SetText(source, Go)
		}
	})
}
