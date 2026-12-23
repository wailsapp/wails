package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestTerminalTapeRoundTripPreservesANSIBytesAndEvents(t *testing.T) {
	gotBytes := []byte{0x1b, '[', '3', '1', 'm', 0xff, '\n'}
	recorder := newTerminalTape(120, 32)
	recorder.event("input", []byte("printf '\\033[31m'"), 0, 0)
	recorder.event("native", []byte(`{"type":"key","key":"up"}`), 0, 0)
	recorder.event("output", gotBytes, 0, 0)
	recorder.event("resize", nil, 96, 24)
	data, err := recorder.finish()
	if err != nil {
		t.Fatal(err)
	}
	playback, err := parseTerminalTape(data)
	if err != nil {
		t.Fatal(err)
	}
	if playback.columns != 120 || playback.rows != 32 || len(playback.records) != 4 {
		t.Fatalf("header/events = %dx%d, %d records", playback.columns, playback.rows, len(playback.records))
	}
	if playback.records[0].Type != "input" || playback.records[1].Type != "native" ||
		!bytes.Equal(playback.records[1].Data, []byte(`{"type":"key","key":"up"}`)) ||
		playback.records[2].Type != "output" || !bytes.Equal(playback.records[2].Data, gotBytes) {
		t.Fatalf("tape records did not round-trip: %+v", playback.records)
	}
	if playback.records[3].Type != "resize" || playback.records[3].Columns != 96 || playback.records[3].Rows != 24 {
		t.Fatalf("resize record = %+v", playback.records[3])
	}
}

func TestTerminalTapeRejectsMalformedRecords(t *testing.T) {
	for _, tape := range []string{
		`{"type":"header","version":2,"columns":80,"rows":24}`,
		`{"type":"header","version":1,"columns":80,"rows":24}` + "\n" + `{"type":"surprise","at_ns":1}`,
		`{"type":"header","version":1,"columns":80,"rows":24}` + "\n" + `{"type":"output","at_ns":10}` + "\n" + `{"type":"output","at_ns":9}`,
	} {
		if _, err := parseTerminalTape([]byte(tape)); err == nil {
			t.Fatalf("accepted malformed tape: %s", tape)
		}
	}
	if _, err := parseTerminalTape([]byte(strings.Repeat("x", maxTerminalTapeBytes+1))); err == nil {
		t.Fatal("accepted an oversized tape")
	}
}
