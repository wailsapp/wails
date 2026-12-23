package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"time"
)

// Terminal tapes are UTF-8 JSON Lines. Byte payloads are base64 encoded by
// encoding/json, so split ANSI/UTF-8 writes round-trip without interpretation.
const terminalTapeVersion = 1
const maxTerminalTapeBytes = 64 << 20

type terminalTapeRecord struct {
	Type    string `json:"type"`
	Version int    `json:"version,omitempty"`
	AtNS    int64  `json:"at_ns,omitempty"`
	Columns int    `json:"columns,omitempty"`
	Rows    int    `json:"rows,omitempty"`
	Data    []byte `json:"data,omitempty"`
}

type terminalTapeRecorder struct {
	started time.Time
	bytes   bytes.Buffer
	failed  error
}

func newTerminalTape(columns, rows int) *terminalTapeRecorder {
	r := &terminalTapeRecorder{started: time.Now()}
	r.write(terminalTapeRecord{Type: "header", Version: terminalTapeVersion, Columns: columns, Rows: rows})
	return r
}

func (r *terminalTapeRecorder) write(record terminalTapeRecord) {
	if r == nil || r.failed != nil {
		return
	}
	line, err := json.Marshal(record)
	if err == nil {
		line = append(line, '\n')
		_, err = r.bytes.Write(line)
	}
	if err != nil {
		r.failed = err
	} else if r.bytes.Len() > maxTerminalTapeBytes {
		r.failed = fmt.Errorf("terminal tape exceeds %d MiB", maxTerminalTapeBytes>>20)
	}
}

func (r *terminalTapeRecorder) event(kind string, data []byte, columns, rows int) {
	if r == nil {
		return
	}
	r.write(terminalTapeRecord{Type: kind, AtNS: time.Since(r.started).Nanoseconds(), Data: append([]byte(nil), data...), Columns: columns, Rows: rows})
}

func (r *terminalTapeRecorder) finish() ([]byte, error) {
	if r == nil {
		return nil, fmt.Errorf("no terminal tape is recording")
	}
	if r.failed != nil {
		return nil, r.failed
	}
	return append([]byte(nil), r.bytes.Bytes()...), nil
}

type terminalTapePlayback struct {
	columns, rows int
	started       time.Time
	records       []terminalTapeRecord
	next          int
}

func parseTerminalTape(data []byte) (*terminalTapePlayback, error) {
	if len(data) == 0 || len(data) > maxTerminalTapeBytes {
		return nil, fmt.Errorf("terminal tape size must be between 1 byte and %d MiB", maxTerminalTapeBytes>>20)
	}
	scanner := bufio.NewScanner(bytes.NewReader(data))
	scanner.Buffer(make([]byte, 4096), maxTerminalTapeBytes)
	playback := &terminalTapePlayback{}
	headerSeen := false
	for scanner.Scan() {
		var record terminalTapeRecord
		if err := json.Unmarshal(scanner.Bytes(), &record); err != nil {
			return nil, fmt.Errorf("decode terminal tape record %d: %w", len(playback.records)+1, err)
		}
		if !headerSeen {
			if record.Type != "header" || record.Version != terminalTapeVersion || record.Columns < 1 || record.Rows < 1 {
				return nil, fmt.Errorf("invalid terminal tape header")
			}
			playback.columns, playback.rows = record.Columns, record.Rows
			headerSeen = true
		} else {
			if record.AtNS < 0 || (len(playback.records) > 0 && record.AtNS < playback.records[len(playback.records)-1].AtNS) {
				return nil, fmt.Errorf("terminal tape timestamps must be nondecreasing")
			}
			switch record.Type {
			case "output", "input", "response", "native":
			case "resize":
				if record.Columns < 1 || record.Rows < 1 {
					return nil, fmt.Errorf("invalid terminal tape resize at record %d", len(playback.records)+1)
				}
			default:
				return nil, fmt.Errorf("unknown terminal tape record type %q", record.Type)
			}
			playback.records = append(playback.records, record)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if !headerSeen {
		return nil, io.ErrUnexpectedEOF
	}
	if len(playback.records) > 0 {
		origin := playback.records[0].AtNS
		for i := range playback.records {
			playback.records[i].AtNS -= origin
		}
	}
	return playback, nil
}

// applyDue replays output and geometry records against the same terminal
// component used by live PTY output. Inputs remain in the tape as an audit
// trail; they are not re-sent to a shell during visual playback.
func (p *terminalTapePlayback) applyDue(app *terminalApp, now time.Time) bool {
	if p == nil {
		return false
	}
	changed := false
	for p.next < len(p.records) && now.Sub(p.started) >= time.Duration(p.records[p.next].AtNS) {
		record := p.records[p.next]
		p.next++
		switch record.Type {
		case "output":
			_, _ = app.terminal.Write(record.Data)
			changed = true
		case "resize":
			if err := app.terminal.Resize(record.Columns, record.Rows); err == nil {
				app.columns, app.rows = record.Columns, record.Rows
				changed = true
			}
		}
	}
	return changed
}
