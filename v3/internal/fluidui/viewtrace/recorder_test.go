package viewtrace

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"sync"
	"testing"
	"unicode/utf8"
)

func TestSinceReadsInOrderAcrossTheRingLimit(t *testing.T) {
	r := New(4) // the session record is seq 1
	for i := range 9 {
		r.Add(Record{Kind: KindEvent, Node: fmt.Sprint(i)})
	}
	page := r.Since(0, 0)
	if len(page.Records) != 4 || page.Records[0].Seq != 7 || page.Records[3].Seq != 10 {
		t.Fatalf("held %+v", page.Records)
	}
	if page.Missed != 6 || page.Dropped != 6 || page.Latest != 10 || page.Next != 10 || page.Capacity != 4 {
		t.Fatalf("page %+v", page)
	}
	if later := r.Since(9, 0); later.Missed != 0 || len(later.Records) != 1 || later.Dropped != 6 {
		t.Fatalf("later %+v", later)
	}
	if caught := r.Since(10, 0); len(caught.Records) != 0 || caught.Next != 10 {
		t.Fatalf("nothing new should leave since alone: %+v", caught)
	}
}

func TestSinceLimitsAPage(t *testing.T) {
	r := New(MaxPage * 2)
	for range MaxPage + 10 {
		r.Add(Record{Kind: KindEvent})
	}
	if got := len(r.Since(0, 3).Records); got != 3 {
		t.Fatalf("limit 3 gave %d", got)
	}
	page := r.Since(0, MaxPage*2)
	if len(page.Records) != MaxPage || page.Next != MaxPage {
		t.Fatalf("got %d, next %d", len(page.Records), page.Next)
	}
}

func TestTimesAndSequencesOnlyRise(t *testing.T) {
	r := New(1000)
	var group sync.WaitGroup
	for range 8 {
		group.Go(func() {
			for range 100 {
				r.Add(Record{Kind: KindEvent})
			}
		})
	}
	group.Wait()
	records := r.Since(0, 0).Records
	if len(records) != 801 {
		t.Fatalf("%d records", len(records))
	}
	for i := 1; i < len(records); i++ {
		if records[i].Seq != records[i-1].Seq+1 || records[i].Time < records[i-1].Time {
			t.Fatalf("out of order at %d: %+v then %+v", i, records[i-1], records[i])
		}
	}
}

func TestAttribution(t *testing.T) {
	r := New(16)
	background := r.Add(Record{Kind: KindProperty})
	event := r.Add(Record{Kind: KindEvent, View: "a"})
	first := r.Add(Record{Kind: KindAction, Phase: PhaseStart, View: "a", Cause: event})
	second := r.Add(Record{Kind: KindAction, Phase: PhaseStart, View: "b"})
	overlapped := r.Add(Record{Kind: KindProperty})
	certain := r.Add(Record{Kind: KindProperty, Cause: event})
	r.Add(Record{Kind: KindAction, Phase: PhaseEnd, Cause: second})
	during := r.Add(Record{Kind: KindProperty})
	r.Add(Record{Kind: KindAction, Phase: PhaseEnd, Cause: first})
	r.Delivering(event)
	delivering := r.Add(Record{Kind: KindProperty})
	r.Delivering(0)
	after := r.Add(Record{Kind: KindProperty})
	// The action an event started can run before that event's delivery ends.
	pressed := r.Add(Record{Kind: KindEvent, View: "c"})
	r.Delivering(pressed)
	started := r.Add(Record{Kind: KindAction, Phase: PhaseStart, View: "c", Cause: pressed})
	early := r.Add(Record{Kind: KindProperty})
	r.Delivering(0)
	r.Add(Record{Kind: KindAction, Phase: PhaseEnd, Cause: started})
	got := map[uint64]Record{}
	for _, record := range r.Since(0, 0).Records {
		got[record.Seq] = record
	}
	check := func(name string, seq uint64, attribution Attribution, cause uint64, view string, also ...uint64) {
		t.Helper()
		record := got[seq]
		if record.Attribution != attribution || record.Cause != cause || record.View != view || !slices.Equal(record.Also, also) {
			t.Fatalf("%s: %+v", name, record)
		}
	}
	check("nothing running", background, Background, 0, "")
	check("two actions", overlapped, During, second, "b", first)
	check("a stated cause", certain, Certain, event, "a")
	check("one action", during, During, first, "a")
	check("an event", delivering, During, event, "a")
	check("everything finished", after, Background, 0, "")
	check("an action the event started", early, During, started, "c", pressed)
}

func TestValues(t *testing.T) {
	type mode string
	type names []string
	r := New(4)
	if r.Capture(nil) != nil {
		t.Fatal("nil is no value")
	}
	for _, test := range []struct {
		value any
		kind  string
		data  any
	}{
		{"a", "string", "a"},
		{mode("b"), "string", "b"},
		{true, "bool", true},
		{.5, "float64", .5},
		{math.NaN(), "float64", "NaN"},
		{math.Inf(-1), "float64", "-Inf"},
		{[]string{"x", "y"}, "[]string", []string{"x", "y"}},
		{names{"z"}, "[]string", []string{"z"}},
		{3, "text", "3"},
	} {
		got := r.Capture(test.value)
		if got.Type != test.kind || fmt.Sprint(got.Data) != fmt.Sprint(test.data) || got.Length != 0 {
			t.Errorf("%#v captured as %+v", test.value, got)
		}
	}
	if r.Since(0, 0).Truncated != 0 {
		t.Fatal("nothing was shortened")
	}
}

// explosive cannot be encoded as JSON either, so it is described by fmt.
type explosive struct{ C chan int }

func (explosive) String() string { panic("boom") }

func TestAValueThatPanicsIsDescribed(t *testing.T) {
	if got := New(4).Capture(explosive{}); !strings.Contains(got.Data.(string), "boom") {
		t.Fatalf("got %+v", got)
	}
}

func TestEveryValueEncodes(t *testing.T) {
	for _, value := range []any{math.NaN(), math.Inf(1), "\xff not utf-8", []string{"\xff"}} {
		if _, err := json.Marshal(Record{Value: New(4).Capture(value)}); err != nil {
			t.Errorf("%v: %v", value, err)
		}
	}
}

func TestLongStringsAreCutOnACharacter(t *testing.T) {
	r := New(4)
	long := strings.Repeat("é", MaxBytes) // two bytes each
	got := r.Capture(long)
	text := got.Data.(string)
	if len(text) > MaxBytes || !utf8.ValidString(text) || got.Length != len(long) {
		t.Fatalf("kept %d bytes of %d, valid %v", len(text), got.Length, utf8.ValidString(text))
	}
	if r.Since(0, 0).Truncated != 1 {
		t.Fatal("the cut was not counted")
	}
	offset := strings.Repeat("a", MaxBytes-1) + "é"
	if kept := r.Capture(offset).Data.(string); len(kept) != MaxBytes-1 {
		t.Fatalf("split a character: %d", len(kept))
	}
}

func TestLongListsAreBounded(t *testing.T) {
	r := New(4)
	for name, list := range map[string][]string{
		"many short items": make([]string, 1_000_000),
		"one long item":    {strings.Repeat("x", 1<<20)},
		"middling items":   slices.Repeat([]string{strings.Repeat("y", 300)}, 50),
	} {
		got := r.Capture(list)
		size := 0
		items := got.Data.([]string)
		for _, item := range items {
			size += len(item) + listItemCost
		}
		if size > MaxBytes || got.Length != len(list) {
			t.Errorf("%s: kept %d items, %d bytes, length %d", name, len(items), size, got.Length)
		}
	}
}

func TestAListIsCopied(t *testing.T) {
	list := []string{"before"}
	got := New(4).Capture(list)
	list[0] = "after"
	if got.Data.([]string)[0] != "before" {
		t.Fatal("the record follows the caller's slice")
	}
}

func TestClip(t *testing.T) {
	r := New(4)
	if r.Clip("short") != "short" {
		t.Fatal("short text changed")
	}
	long := r.Clip(strings.Repeat("x", 2*MaxBytes))
	if !strings.HasSuffix(long, clipped) || len(long) > MaxBytes+len(clipped) {
		t.Fatalf("clipped to %d", len(long))
	}
	if r.Since(0, 0).Truncated != 1 {
		t.Fatal("the cut was not counted")
	}
}

func TestScrubClearsHeldValues(t *testing.T) {
	r := New(8)
	secret := r.Add(Record{Kind: KindProperty, Name: "a", Before: r.Capture("x"), After: r.Capture("y")})
	other := r.Add(Record{Kind: KindProperty, Name: "b", After: r.Capture("z")})
	action := r.Add(Record{Kind: KindAction, Name: "a", In: r.Capture("x"), Out: r.Capture("y")})
	r.Scrub(func(record *Record) bool { return record.Name == "a" })
	for _, record := range r.Since(0, 0).Records {
		switch record.Seq {
		case secret, action:
			if record.Before != nil || record.After != nil || record.In != nil || record.Out != nil || !record.Redacted {
				t.Fatalf("scrubbed %+v", record)
			}
		case other:
			if record.After == nil || record.Redacted {
				t.Fatalf("left alone %+v", record)
			}
		}
	}
}

func TestGuardCountsFailures(t *testing.T) {
	r := New(4)
	func() {
		defer r.Guard()
		panic("inside the recorder")
	}()
	if r.Since(0, 0).Failed != 1 {
		t.Fatal("the failure was not counted")
	}
}

func follow(t *testing.T, r *Recorder, while func()) []Record {
	t.Helper()
	var out bytes.Buffer
	stop := make(chan struct{})
	done := make(chan error, 1)
	go func() { done <- r.Follow(&out, stop) }()
	while()
	close(stop)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	var records []Record
	for line := range strings.Lines(out.String()) {
		var record Record
		if err := json.Unmarshal([]byte(line), &record); err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		records = append(records, record)
	}
	return records
}

func TestFollowWritesOneRecordPerLine(t *testing.T) {
	r := New(32)
	records := follow(t, r, func() {
		for i := range 5 {
			r.Add(Record{Kind: KindProperty, Name: "p", After: r.Capture(fmt.Sprintf("<%d>", i))})
		}
	})
	if len(records) != 6 || records[0].Kind != KindSession || records[0].Format != Format || records[0].PID == 0 || records[0].Wall == "" {
		t.Fatalf("%+v", records)
	}
	if got := records[5].After.Data; got != "<4>" {
		t.Fatalf("last value %v", got)
	}
}

func TestFollowCountsWhatItMissed(t *testing.T) {
	r := New(4)
	for range 20 {
		r.Add(Record{Kind: KindEvent})
	}
	records := follow(t, r, func() {})
	if records[0].Kind != KindDropped || records[0].Dropped != 17 || len(records) != 5 || records[4].Seq != 21 {
		t.Fatalf("%+v", records)
	}
}

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, errors.New("disk full") }

func TestFollowReportsAFailedWrite(t *testing.T) {
	if err := New(4).Follow(brokenWriter{}, nil); err == nil {
		t.Fatal("no error")
	}
}

type computer struct {
	Name         string
	PreventSleep bool
}

func (c computer) String() string { return c.Name }

type loud struct{}

func (loud) MarshalJSON() ([]byte, error) { panic("boom") }

func TestAStructIsCapturedAsJSON(t *testing.T) {
	r := New(4)
	got := r.Capture(computer{Name: "gaming-pc", PreventSleep: true})
	if got.Type != "json" || string(got.Data.(json.RawMessage)) != `{"Name":"gaming-pc","PreventSleep":true}` || got.Length != 0 {
		t.Fatalf("got %+v", got)
	}
	if got := r.Capture(&computer{Name: "a"}); got.Type != "json" {
		t.Fatalf("a pointer is %+v", got)
	}
	if got := r.Capture(map[string]int{"a": 1}); got.Type != "json" || FormatValue(got) != `{"a":1}` {
		t.Fatalf("a map is %+v", got)
	}
	list := r.Capture([]computer{{Name: "x"}})
	if list.Type != "json" {
		t.Fatalf("a slice of structs is %+v", list)
	}
	encoded, err := json.Marshal(Record{After: list})
	if err != nil || !strings.Contains(string(encoded), `"value":[{"Name":"x"`) {
		t.Fatalf("record %s, %v", encoded, err)
	}
}

func TestLongJSONIsCutAndCounted(t *testing.T) {
	r := New(4)
	got := r.Capture(computer{Name: strings.Repeat("é", MaxBytes)})
	text, ok := got.Data.(string)
	if got.Type != "json" || !ok || len(text) > MaxBytes || got.Length <= MaxBytes || !utf8.ValidString(text) {
		t.Fatalf("got type %s, %d bytes, length %d", got.Type, len(text), got.Length)
	}
	if r.Since(0, 0).Truncated != 1 {
		t.Fatal("the cut was not counted")
	}
}

func TestJSONThatFailsFallsBackToText(t *testing.T) {
	for _, value := range []any{struct{ C chan int }{}, loud{}} {
		if got := New(4).Capture(value); got.Type != "text" {
			t.Errorf("%T captured as %+v", value, got)
		}
	}
}
