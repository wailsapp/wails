package viewtrace

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// recorded runs fill against a real Recorder and returns what its Follow wrote, so
// that these tests read what a run writes rather than what they imagine it does.
func recorded(t *testing.T, fill func(*Recorder)) []Record {
	t.Helper()
	recorder := New(SessionCapacity)
	fill(recorder)
	var file bytes.Buffer
	stop := make(chan struct{})
	close(stop)
	if err := recorder.Follow(&file, stop); err != nil {
		t.Fatal(err)
	}
	var records []Record
	if _, err := Decode(&file, func(record Record) { records = append(records, record) }); err != nil {
		t.Fatal(err)
	}
	return records
}

// click records a click that runs an action, which changes a property: the chain
// every other test here reads.
func click(r *Recorder, wrote string) (event, start, property uint64) {
	event = r.Add(Record{Kind: KindEvent, Node: "save", Event: "click", Value: r.Capture(true)})
	r.Delivering(event)
	start = r.Add(Record{Kind: KindAction, Phase: PhaseStart, Name: "preferences.save", Cause: event})
	r.Delivering(0)
	property = r.Add(Record{Kind: KindProperty, Name: "preferences.status", Before: r.Capture("old"), After: r.Capture(wrote)})
	r.Add(Record{Kind: KindControl, Cause: property, Name: "preferences.status", Node: "status", Target: "text", Phase: PhaseApplied})
	r.Add(Record{Kind: KindAction, Phase: PhaseEnd, Name: "preferences.save", Cause: start, Duration: 1500})
	return event, start, property
}

func filled(t *testing.T, records ...[]Record) *Log {
	t.Helper()
	log := NewLog(SessionCapacity)
	for _, run := range records {
		for _, record := range run {
			log.Add(record)
		}
	}
	return log
}

func TestLogPairsAnActionsStartAndEnd(t *testing.T) {
	var start uint64
	log := filled(t, recorded(t, func(r *Recorder) { _, start, _ = click(r, "Saved") }))
	item := log.Item(log.Find(1, start))
	end := log.Item(item.End)
	if end == nil || end.Phase != PhaseEnd || end.Duration != 1500 || end.Start != item.Pos {
		t.Fatalf("start %+v, end %+v", item, end)
	}
}

// A compile fix restarts the application, and the new process appends to the same
// file with its numbers starting again.
func TestSecondRunInAFileKeepsItsOwnNumbers(t *testing.T) {
	var first, second uint64
	one := recorded(t, func(r *Recorder) { first, _, _ = click(r, "one") })
	two := recorded(t, func(r *Recorder) { second, _, _ = click(r, "two") })
	if first != second {
		t.Fatalf("the two runs should reuse a number: %d, %d", first, second)
	}
	log := filled(t, one, two)
	if log.Runs() != 2 {
		t.Fatalf("%d runs", log.Runs())
	}
	early, late := log.Item(log.Find(1, first)), log.Item(log.Find(2, first))
	if early == nil || late == nil || early.Pos == late.Pos || late.At <= early.At {
		t.Fatalf("early %+v, late %+v", early, late)
	}
	for pos := log.Oldest() + 1; pos <= log.Newest(); pos++ {
		if log.Item(pos).At < log.Item(pos-1).At {
			t.Fatalf("time went backwards at %d", pos)
		}
	}
	// A cause never reaches into the other run.
	graph := log.Graph(log.Find(2, first), 16)
	for _, node := range graph.Nodes {
		if node.Item != nil && node.Item.Run != 2 {
			t.Fatalf("node %+v is from run 1", node)
		}
	}
	if state := log.StateAt(log.Find(2, first)); state.Properties[0].Value.Data != "old" {
		t.Fatalf("state %+v", state)
	}
}

func TestLogKeepsOnlyTheLatest(t *testing.T) {
	log := NewLog(100)
	for seq := range uint64(250) {
		log.Add(Record{Seq: seq + 1, Time: int64(seq) * 1000, Kind: KindEvent})
	}
	if log.Len() != 100 || log.Item(log.Oldest()).Seq != 151 || log.Item(log.Newest()).Seq != 250 {
		t.Fatalf("%d held, %d to %d", log.Len(), log.Item(log.Oldest()).Seq, log.Item(log.Newest()).Seq)
	}
	if log.Find(1, 150) != 0 || log.Find(1, 151) == 0 {
		t.Fatal("Find does not follow the ring")
	}
	log.Clear()
	if log.Len() != 0 || log.Item(log.Newest()) != nil {
		t.Fatalf("%d held after Clear", log.Len())
	}
	if len(log.Records()) != 0 {
		t.Fatal("Records after Clear")
	}
	log.Add(Record{Seq: 251, Kind: KindEvent})
	if log.Len() != 1 {
		t.Fatalf("%d held", log.Len())
	}
}

// A dropped record is timed when it is written, after records it comes before.
func TestDroppedRecordStaysInPlace(t *testing.T) {
	log := NewLog(16)
	log.Add(Record{Seq: 1, Time: 100, Kind: KindSession})
	gap := log.Add(Record{Time: 9000, Kind: KindDropped, Dropped: 7})
	next := log.Add(Record{Seq: 9, Time: 200, Kind: KindEvent})
	if log.Item(gap).At != 100 || log.Item(next).At != 200 {
		t.Fatalf("dropped at %d, next at %d", log.Item(gap).At, log.Item(next).At)
	}
	if log.Find(1, 9) != next || log.Find(1, 0) != 0 {
		t.Fatal("a dropped record gets in the way of Find")
	}
}

func TestGraphFollowsCausesBothWays(t *testing.T) {
	var event, start, property uint64
	log := filled(t, recorded(t, func(r *Recorder) { event, start, property = click(r, "Saved") }))
	graph := log.Graph(log.Find(1, start), 16)
	if graph.Selected != start {
		t.Fatalf("selected %d, want %d", graph.Selected, start)
	}
	depth := map[uint64]int{}
	for _, node := range graph.Nodes {
		depth[node.Seq] = node.Depth
	}
	if depth[event] != -1 || depth[property] != 1 {
		t.Fatalf("depths %v", depth)
	}
	links := map[Link]int{}
	for _, edge := range graph.Edges {
		links[edge.Link]++
	}
	// The event queued the action, the action was running as the property changed,
	// and the property reached a control.
	if links[LinkDirect] != 2 || links[LinkDuring] != 1 {
		t.Fatalf("links %v from %+v", links, graph.Edges)
	}

	// From the end of the action the same graph comes back.
	end := log.Item(log.Find(1, start)).End
	again := log.Graph(end, 16)
	if again.Selected != start || len(again.Nodes) != len(graph.Nodes) {
		t.Fatalf("from the end: %+v", again)
	}
}

func TestGraphIsHonestAboutWhatItDoesNotKnow(t *testing.T) {
	var background, overlapping, first, second uint64
	log := filled(t, recorded(t, func(r *Recorder) {
		background = r.Add(Record{Kind: KindProperty, Name: "ticker", After: r.Capture(1.0)})
		first = r.Add(Record{Kind: KindAction, Phase: PhaseStart, Name: "a.first"})
		second = r.Add(Record{Kind: KindAction, Phase: PhaseStart, Name: "a.second"})
		overlapping = r.Add(Record{Kind: KindProperty, Name: "ticker", After: r.Capture(2.0)})
	}))
	if item := log.Item(log.Find(1, background)); item.Attribution != Background || item.Cause != 0 {
		t.Fatalf("background %+v", item)
	}
	if graph := log.Graph(log.Find(1, background), 16); len(graph.Edges) != 0 {
		t.Fatalf("a background change gained a cause: %+v", graph.Edges)
	}
	graph := log.Graph(log.Find(1, overlapping), 16)
	links := map[uint64]Link{}
	for _, edge := range graph.Edges {
		links[edge.From] = edge.Link
	}
	// The newest running action is the guess, and the other only overlapped.
	if links[second] != LinkDuring || links[first] != LinkAlso {
		t.Fatalf("links %v", links)
	}
	// The older action reaches the change only as something else that was running.
	from := log.Graph(log.Find(1, first), 16)
	if len(from.Edges) != 1 || from.Edges[0].Link != LinkAlso || from.Edges[0].To != overlapping {
		t.Fatalf("from the older action: %+v", from.Edges)
	}
}

func TestGraphNamesWhatLeftTheBuffer(t *testing.T) {
	log := NewLog(4)
	for seq := uint64(1); seq <= 3; seq++ {
		log.Add(Record{Seq: seq, Kind: KindEvent})
	}
	log.Add(Record{Seq: 4, Kind: KindEvent})
	log.Add(Record{Seq: 5, Kind: KindAction, Phase: PhaseStart, Name: "a.b", Cause: 1})
	graph := log.Graph(log.Newest(), 16)
	if len(graph.Nodes) != 2 || graph.Nodes[1].Seq != 1 || graph.Nodes[1].Item != nil {
		t.Fatalf("nodes %+v", graph.Nodes)
	}
}

func TestGraphStopsAtItsLimitAndSaysSo(t *testing.T) {
	log := NewLog(SessionCapacity)
	log.Add(Record{Seq: 1, Kind: KindEvent})
	for seq := uint64(2); seq < 100; seq++ {
		log.Add(Record{Seq: seq, Kind: KindAction, Phase: PhaseStart, Name: "a.b", Cause: 1})
	}
	graph := log.Graph(log.Oldest(), 8)
	if len(graph.Nodes) != 8 || graph.Omitted != 91 {
		t.Fatalf("%d nodes, %d omitted", len(graph.Nodes), graph.Omitted)
	}
}

// A file can say anything: a cause after its effect must not hang a reader.
func TestGraphSurvivesARecordingThatLies(t *testing.T) {
	log := NewLog(16)
	log.Add(Record{Seq: 1, Kind: KindEvent, Cause: 2})
	log.Add(Record{Seq: 2, Kind: KindEvent, Cause: 2, Also: []uint64{2, 5}})
	log.Add(Record{Seq: 3, Kind: KindAction, Phase: PhaseEnd, Cause: 3})
	if graph := log.Graph(log.Newest(), 16); len(graph.Nodes) == 0 {
		t.Fatal("no graph")
	}
	if len(log.Graph(log.Find(1, 2), 16).Nodes) == 0 {
		t.Fatal("no graph")
	}
}

func TestStateAtRebuildsPropertiesWithoutRunningAnything(t *testing.T) {
	var a, b, c uint64
	log := filled(t, recorded(t, func(r *Recorder) {
		a = r.Add(Record{Kind: KindProperty, Name: "count", Before: r.Capture(0.0), After: r.Capture(1.0)})
		b = r.Add(Record{Kind: KindProperty, Name: "name", Before: r.Capture("Ada"), After: r.Capture("Grace")})
		c = r.Add(Record{Kind: KindProperty, Name: "count", Before: r.Capture(1.0), After: r.Capture(2.0)})
		r.Add(Record{Kind: KindProperty, Name: "secret", Redacted: true})
	}))
	state := log.StateAt(log.Find(1, a))
	values := map[string]PropertyState{}
	for _, property := range state.Properties {
		values[property.Name] = property
	}
	if values["count"].Value.Data != 1.0 || values["count"].Source != FromChange {
		t.Fatalf("count %+v", values["count"])
	}
	// It had not changed yet, and its next change says what it was.
	if values["name"].Value.Data != "Ada" || values["name"].Source != FromNext || values["name"].Seq != b {
		t.Fatalf("name %+v", values["name"])
	}
	if !values["secret"].Redacted || values["secret"].Value != nil {
		t.Fatalf("secret %+v", values["secret"])
	}
	if got := log.StateAt(log.Find(1, c)).Properties[0]; got.Name != "count" || got.Value.Data != 2.0 {
		t.Fatalf("at the end %+v", got)
	}
}

func TestStateAtNamesItsHorizon(t *testing.T) {
	log := NewLog(4)
	for seq := uint64(1); seq <= 6; seq++ {
		log.Add(Record{Seq: seq, Kind: KindProperty, Name: "n", After: &Value{Type: "float64", Data: float64(seq)}})
	}
	if state := log.StateAt(log.Newest()); state.Horizon != 3 {
		t.Fatalf("horizon %d", state.Horizon)
	}
}

// Recorder.Scrub cannot reach what Follow has already written.
func TestLogRedactsWhatTurnedSecretAfterItWasWritten(t *testing.T) {
	log := filled(t, []Record{
		{Seq: 1, Kind: KindSession},
		{Seq: 2, Kind: KindProperty, Name: "password", After: &Value{Type: "string", Data: "hunter2"}},
		{Seq: 3, Kind: KindAction, Phase: PhaseStart, Name: "a.login", Arg: "password", In: &Value{Type: "string", Data: "hunter2"}},
		{Seq: 4, Kind: KindAction, Phase: PhaseEnd, Name: "a.login", Arg: "password", Cause: 3, Error: "bad hunter2"},
		{Seq: 5, Kind: KindEvent, View: "v", Node: "field", Value: &Value{Type: "string", Data: "hunter2"}},
		{Seq: 6, Kind: KindProperty, Name: "other", After: &Value{Type: "string", Data: "kept"}},
		{Seq: 7, Kind: KindProperty, Name: "password", Redacted: true},
		{Seq: 8, Kind: KindEvent, View: "v", Node: "field", Redacted: true},
		{Seq: 9, Kind: KindProperty, Name: "password", After: &Value{Type: "string", Data: "late"}},
	})
	var saved bytes.Buffer
	if err := WriteRecords(&saved, log.Records()); err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{"hunter2", "late"} {
		if strings.Contains(saved.String(), secret) {
			t.Fatalf("%q was saved:\n%s", secret, saved.String())
		}
	}
	if !strings.Contains(saved.String(), "kept") {
		t.Fatal("redacted too much")
	}
}

func TestSavedRecordsReadBackAsTheyWere(t *testing.T) {
	first := recorded(t, func(r *Recorder) { click(r, "one") })
	second := recorded(t, func(r *Recorder) { click(r, "two") })
	log := filled(t, first, second)
	var saved bytes.Buffer
	if err := WriteRecords(&saved, log.Records()); err != nil {
		t.Fatal(err)
	}
	reopened := NewLog(SessionCapacity)
	bad, err := Decode(&saved, func(record Record) { reopened.Add(record) })
	if err != nil || bad != 0 {
		t.Fatalf("bad %d, %v", bad, err)
	}
	if reopened.Len() != log.Len() || reopened.Runs() != 2 {
		t.Fatalf("%d of %d records, %d runs", reopened.Len(), log.Len(), reopened.Runs())
	}
	for pos := log.Oldest(); pos <= log.Newest(); pos++ {
		was, is := log.Item(pos), reopened.Item(pos)
		if was.Seq != is.Seq || was.Run != is.Run || was.At != is.At || was.End != is.End || FormatValue(was.After) != FormatValue(is.After) {
			t.Fatalf("at %d: %+v became %+v", pos, was, is)
		}
	}
}

func TestDecodeLeavesOutWhatIsNotARecord(t *testing.T) {
	text := `{"seq":1,"kind":"session","format":1}` + "\nnot json\n\n" + `{"seq":2}` + "\n" + `{"seq":3,"kind":"event"}`
	var records []Record
	bad, err := Decode(strings.NewReader(text), func(record Record) { records = append(records, record) })
	if err != nil || bad != 2 || len(records) != 2 {
		t.Fatalf("%d records, %d bad, %v", len(records), bad, err)
	}
}

func TestDecodeSurvivesAnEndlessLine(t *testing.T) {
	text := `{"seq":1,"kind":"session"}` + "\n" + strings.Repeat("x", 3*maxLine) + "\n" + `{"seq":2,"kind":"event"}` + "\n"
	var records []Record
	bad, err := Decode(strings.NewReader(text), func(record Record) { records = append(records, record) })
	if err != nil || bad != 1 || len(records) != 2 {
		t.Fatalf("%d records, %d bad, %v", len(records), bad, err)
	}
}

func TestFormatValue(t *testing.T) {
	for _, test := range []struct {
		value *Value
		want  string
	}{
		{nil, "nothing"},
		{&Value{Type: "string", Data: "a"}, `"a"`},
		{&Value{Type: "text", Data: "a"}, "a"},
		{&Value{Type: "bool", Data: true}, "true"},
		{&Value{Type: "float64", Data: 1.5}, "1.5"},
		{&Value{Type: "float64", Data: "NaN"}, "NaN"},
		{&Value{Type: "[]string", Data: []any{"a", "b"}}, `["a","b"]`},
		{&Value{Type: "[]string", Data: []any{"a"}, Length: 40}, `["a"] … cut, 40 items in all`},
		{&Value{Type: "string", Data: "a", Length: 4000}, `"a" … cut, 4000 bytes in all`},
		{&Value{Type: "Order", Data: map[string]any{"id": 1.0}}, `{"id":1}`},
	} {
		if got := FormatValue(test.value); got != test.want {
			t.Errorf("%+v shows as %q, want %q", test.value, got, test.want)
		}
	}
}

func drainUntil(t *testing.T, tail *Tail, want int) []Record {
	t.Helper()
	var records []Record
	for deadline := time.Now().Add(3 * time.Second); len(records) < want; time.Sleep(5 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("%d of %d records", len(records), want)
		}
		more, _ := tail.Drain()
		records = append(records, more...)
	}
	return records
}

func TestTailWaitsForTheFileAndFollowsIt(t *testing.T) {
	path := filepath.Join(t.TempDir(), "trace.jsonl")
	tail := TailFile(path)
	defer tail.Stop()
	time.Sleep(2 * TailPoll) // The run has nothing to record yet.
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	// A write can stop in the middle of a line.
	fmt.Fprint(file, `{"seq":1,"kind":"session"}`+"\n"+`{"seq":2,"ki`)
	if records := drainUntil(t, tail, 1); records[0].Seq != 1 {
		t.Fatalf("%+v", records)
	}
	fmt.Fprint(file, `nd":"event"}`+"\n")
	if records := drainUntil(t, tail, 1); records[0].Seq != 2 || records[0].Kind != KindEvent {
		t.Fatalf("%+v", records)
	}
	// A restart's process appends after the last.
	fmt.Fprint(file, `{"seq":1,"kind":"session"}`+"\n")
	drainUntil(t, tail, 1)
	fmt.Fprint(file, `{"seq":2,"kind":"event"`) // and its last line may never finish
	tail.Stop()
	for deadline := time.Now().Add(3 * time.Second); !tail.Done(); time.Sleep(5 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the Tail did not finish")
		}
	}
	if more, _ := tail.Drain(); len(more) != 0 {
		t.Fatalf("half a line came through: %+v", more)
	}
}

func TestTailStartsAgainWhenTheFileIsCut(t *testing.T) {
	path := filepath.Join(t.TempDir(), "trace.jsonl")
	line := `{"seq":1,"kind":"session"}` + "\n"
	if err := os.WriteFile(path, []byte(line+line), 0o600); err != nil {
		t.Fatal(err)
	}
	tail := TailFile(path)
	defer tail.Stop()
	drainUntil(t, tail, 2)
	if err := os.WriteFile(path, []byte(line), 0o600); err != nil {
		t.Fatal(err)
	}
	drainUntil(t, tail, 1)
}

func TestTailReportsWhatNothingDrained(t *testing.T) {
	path := filepath.Join(t.TempDir(), "trace.jsonl")
	var text strings.Builder
	for seq := 1; seq <= SessionCapacity+25; seq++ {
		fmt.Fprintf(&text, `{"seq":%d,"kind":"event"}`+"\n", seq)
	}
	if err := os.WriteFile(path, []byte(text.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	tail := TailFile(path)
	tail.Stop()
	for deadline := time.Now().Add(3 * time.Second); !tail.Done(); time.Sleep(5 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the Tail did not finish")
		}
	}
	records, lost := tail.Drain()
	if len(records) != SessionCapacity || lost != 25 || records[0].Seq != 26 {
		t.Fatalf("%d records, %d lost, from %d", len(records), lost, records[0].Seq)
	}
}

func BenchmarkLogAdd(b *testing.B) {
	log := NewLog(SessionCapacity)
	value := &Value{Type: "string", Data: "Ada"}
	b.ReportAllocs()
	for i := range b.N {
		log.Add(Record{Seq: uint64(i) + 1, Time: int64(i) * 1000, Kind: KindProperty, Name: "name", After: value})
	}
}

// fullLog is a recording's whole buffer: events, actions and what they change.
func fullLog() (log *Log, middle uint64) {
	log = NewLog(SessionCapacity)
	seq := uint64(0)
	add := func(record Record) uint64 {
		seq++
		record.Seq, record.Time = seq, int64(seq)*20_000
		log.Add(record)
		return seq
	}
	for log.Len() < SessionCapacity {
		event := add(Record{Kind: KindEvent, Node: "save", Event: "click"})
		start := add(Record{Kind: KindAction, Phase: PhaseStart, Name: "a.save", Cause: event})
		for n := range 6 {
			property := add(Record{Kind: KindProperty, Name: fmt.Sprintf("a.p%d", n), Cause: start, Attribution: During, After: &Value{Type: "float64", Data: 1.0}})
			add(Record{Kind: KindControl, Name: "a.p", Node: "n", Target: "text", Cause: property})
		}
		add(Record{Kind: KindAction, Phase: PhaseEnd, Name: "a.save", Cause: start, Duration: 90_000})
	}
	return log, log.Oldest() + SessionCapacity/2
}

func BenchmarkGraph(b *testing.B) {
	log, middle := fullLog()
	b.ReportAllocs()
	for range b.N {
		log.Graph(middle, 48)
	}
}

func BenchmarkStateAt(b *testing.B) {
	log, middle := fullLog()
	b.ReportAllocs()
	for range b.N {
		log.StateAt(middle)
	}
}
