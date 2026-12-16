package report

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type recorder struct {
	Nop
	got []string
}

func (r *recorder) StepInfo(id StepID, msg string) {
	r.got = append(r.got, fmt.Sprintf("%d:%s", id, msg))
}

// The wire format is shared between producer and consumer processes.
func TestWireFormatGolden(t *testing.T) {
	var b strings.Builder
	r := &recorder{}
	for _, ev := range []Event{
		{Kind: KindInfo, Msg: "plain"}, {Kind: KindStatus}, {Kind: KindWarn, Msg: "a\nb \"q\" <&>"},
		{Kind: KindError, Msg: "bad"}, {Kind: "other", Msg: "ignored by Route"},
	} {
		line := Encode(ev)
		got, ok := Decode(line)
		fmt.Fprintf(&b, "%q ok=%t %+q\n", line, ok, got.Msg)
		Route(r, 7, ev)
	}
	fmt.Fprintf(&b, "routed=%q\n", r.got)
	Emit(io.Discard, Event{})
	path := filepath.Join("testdata", "golden", "wire.golden")
	if os.Getenv("UPDATE_GOLDEN") == "1" {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.ReplaceAll(string(want), "\r\n", "\n") != b.String() {
		t.Errorf("wire format changed:\n%s", b.String())
	}
}

func TestSetActive(t *testing.T) {
	saved := Active()
	t.Cleanup(func() { SetActive(saved) })
	r := &recorder{}
	SetActive(r)
	if Active() != Reporter(r) {
		t.Error("reporter was not installed")
	}
	SetActive(nil)
	if Active() != Reporter(Nop{}) {
		t.Errorf("nil did not reset to Nop: %T", Active())
	}
}
