package datacsv

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestEncodeWritesRFC4180(t *testing.T) {
	got := string(Encode([]string{"Name", "Note"}, [][]string{{"Widget, large", `says "hi"`}, {"Two\nlines", ""}}))
	want := "Name,Note\r\n\"Widget, large\",\"says \"\"hi\"\"\"\r\n\"Two\r\nlines\",\r\n"
	if got != want {
		t.Fatalf("Encode = %q, want %q", got, want)
	}
}

// A carriage return alone in a field is kept, as Encode's line breaks are CRLF: the
// file reads back with the field as it was.
func TestEncodeKeepsACarriageReturnInAField(t *testing.T) {
	rows := [][]string{{"a\rb"}, {"Two\nlines"}, {"c\r\nd"}}
	got := string(Encode([]string{"Note"}, rows))
	want := "Note\r\n\"a\rb\"\r\n\"Two\r\nlines\"\r\n\"c\r\nd\"\r\n"
	if got != want {
		t.Fatalf("Encode = %q, want %q", got, want)
	}
	file, err := Parse([]byte(got))
	if err != nil {
		t.Fatal(err)
	}
	if read := [][]string{{"a\rb"}, {"Two\nlines"}, {"c\nd"}}; !slices.EqualFunc(file.Rows, read, slices.Equal) {
		t.Fatalf("the file read back as %q", file.Rows)
	}
}

func TestCellWritesYesNoTimesAndNumbersPlainly(t *testing.T) {
	day := time.Date(2026, 12, 24, 0, 0, 0, 0, time.Local)
	moment := time.Date(2026, 12, 24, 9, 30, 0, 0, time.Local)
	for _, c := range []struct {
		in   any
		want string
	}{
		{true, "true"}, {false, "false"},
		{day, "2026-12-24"}, {moment, "2026-12-24T09:30:00"}, {time.Time{}, ""},
		{2.5, "2.5"}, {1e21, "1000000000000000000000"}, {7, "7"},
		{"  as is ", "  as is "}, {nil, ""}, {[]string{"a", "b"}, "a; b"},
	} {
		if got := Cell(c.in); got != c.want {
			t.Errorf("Cell(%#v) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestParseReadsBOMSemicolonsQuotesAndLineBreaks(t *testing.T) {
	file, err := Parse([]byte("\ufeffName;Quantity\r\n\"Widget; large\";3\r\n\r\n\"Two\nlines\";\"4\"\r\nShort\r\n"))
	if err != nil {
		t.Fatal(err)
	}
	if file.Separator != ';' || !slices.Equal(file.Headers, []string{"Name", "Quantity"}) {
		t.Fatalf("separator %q, headers %q", file.Separator, file.Headers)
	}
	if len(file.Rows) != 3 || file.Rows[0][0] != "Widget; large" || file.Rows[1][0] != "Two\nlines" || file.Rows[2][0] != "Short" {
		t.Fatalf("rows %q", file.Rows)
	}
	if !slices.Equal(file.Lines, []int{2, 4, 5}) {
		t.Fatalf("record numbers %v; the blank record is left out but counted", file.Lines)
	}
	if file, _ := Parse([]byte("a\tb\n1\t2\n")); file.Separator != '\t' {
		t.Errorf("a tab-separated file sniffed %q", file.Separator)
	}
	if file, _ := Parse([]byte(`"a;b",c` + "\n")); file.Separator != ',' {
		t.Errorf("a semicolon inside quotes counted: %q", file.Separator)
	}
	if _, err := Parse(nil); err == nil {
		t.Error("an empty file parsed")
	}
	if _, err := Parse([]byte{0xff, 0xfe, 'a'}); err == nil || !strings.Contains(err.Error(), "UTF-8") {
		t.Errorf("a file that is not UTF-8: %v", err)
	}
}

// Blank lines before the header row are skipped, as the reader skips them, so the
// separator is sniffed from the header row and the records keep their numbers.
func TestParseSniffsTheHeaderRowAfterBlankLines(t *testing.T) {
	file, err := Parse([]byte("\n\r\nName;Quantity\nPen;3\n"))
	if err != nil {
		t.Fatal(err)
	}
	if file.Separator != ';' || !slices.Equal(file.Headers, []string{"Name", "Quantity"}) {
		t.Fatalf("separator %q, headers %q", file.Separator, file.Headers)
	}
	if len(file.Rows) != 1 || !slices.Equal(file.Rows[0], []string{"Pen", "3"}) || !slices.Equal(file.Lines, []int{4}) {
		t.Fatalf("rows %q, record numbers %v", file.Rows, file.Lines)
	}
}

func TestMatchFindsColumnsByNameOrLabel(t *testing.T) {
	columns := []Column{{Name: "name", Label: "Name"}, {Name: "qty", Label: "Quantity"}, {Name: "dueDate", Label: "Due date"}}
	got := Match(columns, []string{"ID", "NAME", "quantity", "Due-date", "Name", "Other"})
	if want := []string{Skip, "name", "qty", "dueDate", Skip, Skip}; !slices.Equal(got, want) {
		t.Fatalf("mapping %q, want %q", got, want)
	}
	file, _ := Parse([]byte("Name,Quantity\n  Pen , 3\nInk\n"))
	rows, lines := Values(file, Match(columns, file.Headers))
	if len(rows) != 2 || rows[0]["name"] != "Pen" || rows[0]["qty"] != "3" || rows[1]["qty"] != "" || !slices.Equal(lines, []int{2, 3}) {
		t.Fatalf("values %v at %v", rows, lines)
	}
}

func TestReportSummaryNamesTheFirstRowsItRefused(t *testing.T) {
	report := Report{Imported: 42, Problems: []RowProblem{{7, "Qty must be 0 or more"}, {9, "Name is required"}, {12, "x"}, {13, "y"}}}
	if got, want := report.Summary(), "42 imported, 4 skipped: row 7 Qty must be 0 or more; row 9 Name is required; row 12 x; and 1 more"; got != want {
		t.Fatalf("Summary = %q, want %q", got, want)
	}
	if got := report.Details(); strings.Count(got, "\n") != 3 || !strings.HasPrefix(got, "row 7 Qty") {
		t.Fatalf("Details = %q", got)
	}
	if got := (Report{Imported: 3}).Summary(); got != "3 imported" {
		t.Fatalf("a clean import: %q", got)
	}
	if got := (Report{Failed: "the database is locked"}).Summary(); got != "Nothing imported: the database is locked" {
		t.Fatalf("a failed write: %q", got)
	}
	if got := Problem(errors.New("Qty\n   must be  0")); got != "Qty must be 0" {
		t.Fatalf("Problem = %q", got)
	}
}

// TestTakenReadsTheRecordsOnceAndTheFileItself: a unique field refuses a value a
// record has, and a value an earlier row of the same file has, from one reading of the
// records; empty is no one's, and a row refused already takes no value.
func TestTakenReadsTheRecordsOnceAndTheFileItself(t *testing.T) {
	held := map[string][]string{"email": {"ada@example.com", ""}}
	rows := []map[string]string{
		{"email": "ada@example.com"},
		{"email": "grace@example.com"},
		{"email": "grace@example.com"},
		{"email": ""},
		{"email": ""},
		{"email": "Ada@example.com"},
		nil, // refused already, by its own checks
		{"email": "Ada@example.com"},
	}
	got := Taken([]string{"email"}, held, rows)
	if want := []string{"email", "", "email", "", "", "", "", "email"}; !slices.Equal(got, want) {
		t.Fatalf("clashes %q, want %q", got, want)
	}
}

func TestSafeFileNameKeepsToABareName(t *testing.T) {
	for _, tc := range []struct{ name, fallback, want string }{
		{"../../x", "orders.csv", "x.csv"},
		{"/etc/passwd", "orders.csv", "passwd.csv"},
		{"a/b.csv", "orders.csv", "b.csv"},
		{`a\b.csv`, "orders.csv", "b.csv"},
		{`C:\Windows\win.ini`, "orders.csv", "win.ini.csv"},
		{"", "orders.csv", "orders.csv"},
		{"   ", "orders.csv", "orders.csv"},
		{".bashrc", "orders.csv", "bashrc.csv"},
		{"..", "orders.csv", "orders.csv"},
		{"../..", "orders.csv", "orders.csv"},
		{"x/..", "orders.csv", "orders.csv"},
		{"CON", "orders.csv", "orders.csv"},
		{"nul.csv", "orders.csv", "orders.csv"},
		{"COM¹", "orders.csv", "orders.csv"},
		{"com².csv", "orders.csv", "orders.csv"},
		{"LPT³.report", "orders.csv", "orders.csv"},
		{"CONIN$", "orders.csv", "orders.csv"},
		{"conout$.csv", "orders.csv", "orders.csv"},
		{"", "LPT¹", "export.csv"},
		{"COM10", "orders.csv", "COM10.csv"},
		{"re\x00po\nrt\x1b", "orders.csv", "report.csv"},
		{"Q4: sales?", "orders.csv", "Q4 sales.csv"},
		{"orders.CSV", "x.csv", "orders.CSV"},
		{"inventory", "x.csv", "inventory.csv"},
		{"../evil", "../../.ssh/keys", "evil.csv"},
		{"", "../../.ssh/keys", "keys.csv"},
		{"", "", "export.csv"},
	} {
		got := SafeFileName(tc.name, tc.fallback)
		if got != tc.want {
			t.Errorf("SafeFileName(%q, %q) = %q, want %q", tc.name, tc.fallback, got, tc.want)
		}
		if filepath.Base(got) != got || strings.ContainsAny(got, `/\`) || strings.HasPrefix(got, ".") || strings.Contains(got, "..") {
			t.Errorf("SafeFileName(%q) = %q is not a bare file name", tc.name, got)
		}
	}
}

// TestWriteNewNeverReplacesAFile: with no chooser an export writes a new file,
// numbering the name when it is taken, inside the folder only.
func TestWriteNewNeverReplacesAFile(t *testing.T) {
	dir := t.TempDir()
	existing := filepath.Join(dir, "orders.csv")
	if err := os.WriteFile(existing, []byte("keep me"), 0o644); err != nil {
		t.Fatal(err)
	}
	first, err := WriteNew(dir, "orders.csv", []byte("a\r\n"))
	if err != nil {
		t.Fatal(err)
	}
	second, err := WriteNew(dir, "orders.csv", []byte("b\r\n"))
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(first) != "orders (2).csv" || filepath.Base(second) != "orders (3).csv" {
		t.Fatalf("wrote %q and %q", first, second)
	}
	if kept, _ := os.ReadFile(existing); string(kept) != "keep me" {
		t.Fatalf("the existing file now holds %q", kept)
	}
	escaped, err := WriteNew(dir, "../../escape", []byte("c\r\n"))
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Dir(escaped) != dir || filepath.Base(escaped) != "escape.csv" {
		t.Fatalf("a name with folders wrote %q, outside %q", escaped, dir)
	}
}

// TestWriteWholeReplacesAChosenFileWhole: a path the chooser picked, and said could be
// replaced, holds the new file whole and keeps its permissions, with nothing left
// beside it.
func TestWriteWholeReplacesAChosenFileWhole(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "orders.csv")
	if err := os.WriteFile(path, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	// Wider than the umask lets a new file be, so the replacement must be given it; and
	// the mode Windows, which keeps only a read-only bit, gives a file it can write.
	if err := os.Chmod(path, 0o666); err != nil {
		t.Fatal(err)
	}
	if err := WriteWhole(path, []byte("new\r\n")); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(path); string(got) != "new\r\n" {
		t.Fatalf("the file holds %q", got)
	}
	if info, _ := os.Stat(path); info.Mode().Perm() != 0o666 {
		t.Fatalf("the replaced file's mode is %v", info.Mode().Perm())
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 1 {
		t.Fatalf("the folder holds %d files", len(entries))
	}
}

// TestWriteWholeReplacesTheFileALinkNames: a chosen path that is a link stays a link,
// and the file it names is replaced whole, as a file chosen itself is, not written in
// place.
func TestWriteWholeReplacesTheFileALinkNames(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "orders.csv")
	if err := os.WriteFile(target, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "latest.csv")
	if err := os.Symlink("orders.csv", link); err != nil {
		t.Skipf("no links here: %v", err)
	}
	before, err := os.Stat(target)
	if err != nil {
		t.Fatal(err)
	}
	if err := WriteWhole(link, []byte("new\r\n")); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Lstat(link); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("the link is gone: %v, %v", info, err)
	}
	if got, _ := os.ReadFile(target); string(got) != "new\r\n" {
		t.Fatalf("the file the link names holds %q", got)
	}
	if after, err := os.Stat(target); err != nil || os.SameFile(before, after) {
		t.Fatalf("the file the link names was written in place, not replaced whole (%v)", err)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 2 {
		t.Fatalf("the folder holds %d files", len(entries))
	}
}

// TestWriteWholeWritesInPlaceWhereNoFileCanBeMadeBesideIt: a chosen file that can be
// written, in a folder that takes no new file, is still written, in place, as a
// sandboxed app may be given the file a chooser picked and not its folder.
func TestWriteWholeWritesInPlaceWhereNoFileCanBeMadeBesideIt(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("a folder's mode does not stop a file being made in it on Windows")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "orders.csv")
	if err := os.WriteFile(path, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	before, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
	// A process that may write anywhere, such as root in a container, makes the file
	// beside it whatever the folder's mode, and never needs to write in place.
	probe, err := os.OpenFile(filepath.Join(dir, ".probe"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err == nil {
		probe.Close()
		_ = os.Remove(probe.Name())
		t.Skip("this process can make a file in a folder of mode 0555, so the folder cannot refuse one")
	}
	if !errors.Is(err, fs.ErrPermission) {
		t.Fatalf("making a file in a folder of mode 0555 = %v, want a permission error", err)
	}
	if err := WriteWhole(path, []byte("new\r\n")); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(path); string(got) != "new\r\n" {
		t.Fatalf("the file holds %q", got)
	}
	if after, err := os.Stat(path); err != nil || !os.SameFile(before, after) {
		t.Fatalf("the file was not written in place (%v)", err)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 1 {
		t.Fatalf("the folder holds %d files", len(entries))
	}
}
