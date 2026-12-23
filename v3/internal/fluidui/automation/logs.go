package automation

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"strings"
	"sync"
	"time"
)

// logsTool reads what the run has logged, as a browser's console does.
const logsTool = "logs"

// Limits of the log book: how many lines it keeps, how long one may be, and how many
// one call returns.
const (
	logCapacity   = 2000
	logLineLimit  = 4096
	logPageLimit  = 500
	logPageNormal = 200
)

// LogRecord is one line the run logged.
type LogRecord struct {
	Seq  uint64    `json:"seq"`
	Time time.Time `json:"time"`
	Text string    `json:"text"`
}

// LogPage is a reply of the logs tool. Next is the since of the call that reads on.
// Missed counts lines logged after since that the book no longer holds.
type LogPage struct {
	Records []LogRecord `json:"records"`
	Next    uint64      `json:"next"`
	Missed  uint64      `json:"missed,omitempty"`
}

// logBook keeps the last logCapacity lines written to it. It is an io.Writer for the
// log package, which writes a whole entry in one call, but it puts lines together across
// writes all the same.
type logBook struct {
	mu      sync.Mutex
	records []LogRecord // ring, oldest at start once full
	start   int
	seq     uint64 // of the last line kept
	partial []byte
	now     func() time.Time
}

func (b *logBook) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	data := p
	for len(data) > 0 {
		line, rest, found := bytes.Cut(data, []byte{'\n'})
		if len(b.partial) < logLineLimit {
			b.partial = append(b.partial, line[:min(len(line), logLineLimit-len(b.partial))]...)
		}
		if !found {
			break
		}
		b.add(string(b.partial))
		b.partial, data = b.partial[:0], rest
	}
	return len(p), nil
}

func (b *logBook) add(text string) {
	now := time.Now
	if b.now != nil {
		now = b.now
	}
	b.seq++
	record := LogRecord{Seq: b.seq, Time: now(), Text: strings.TrimRight(text, "\r")}
	if len(b.records) < logCapacity {
		b.records = append(b.records, record)
		return
	}
	b.records[b.start] = record
	b.start = (b.start + 1) % logCapacity
}

// since returns up to limit lines after seq, oldest first.
func (b *logBook) since(seq uint64, limit int) LogPage {
	b.mu.Lock()
	defer b.mu.Unlock()
	if limit <= 0 {
		limit = logPageNormal
	}
	page := LogPage{Records: []LogRecord{}, Next: max(seq, b.seq)}
	if seq >= b.seq || len(b.records) == 0 {
		page.Next = b.seq
		return page
	}
	oldest := b.records[b.start].Seq
	if seq+1 < oldest {
		page.Missed = oldest - seq - 1
	}
	for i := range len(b.records) {
		r := b.records[(b.start+i)%len(b.records)]
		if r.Seq <= seq {
			continue
		}
		if len(page.Records) == limit {
			break
		}
		page.Records = append(page.Records, r)
		page.Next = r.Seq
	}
	return page
}

var (
	runLogs     logBook
	captureOnce sync.Once
)

// captureLogs starts copying what the log package writes into the run's log book. What
// it wrote before stays where it went; nothing changes where the log goes. slog's
// default logger writes through the log package, so it is in the book too, until the
// application sets a default of its own.
func captureLogs() {
	// The book first: its Write never fails, and MultiWriter stops at the first that does.
	captureOnce.Do(func() { log.SetOutput(io.MultiWriter(&runLogs, log.Writer())) })
}

func logsDefinition() ToolDefinition {
	return ToolDefinition{
		Name: logsTool, ReadOnly: true,
		Description: "Read what this run has logged since its first window opened, as a browser's console shows it: the Go log package, including slog's default logger and the toolkit's own messages. Not what is written straight to stderr, nor a logger the application made with a handler of its own (such as the Wails application logger). Pass the previous reply's next as since to read on; missed counts lines no longer kept. The run keeps its last 2000 lines.",
		Schema:      json.RawMessage(fmt.Sprintf(`{"type":"object","properties":{"since":{"type":"integer","minimum":0,"description":"Return lines after this sequence number."},"limit":{"type":"integer","minimum":1,"maximum":%d,"default":%d}},"additionalProperties":false}`, logPageLimit, logPageNormal)),
	}
}

func readLogs(args json.RawMessage) (Reply, error) {
	var query struct {
		Since uint64 `json:"since"`
		Limit int    `json:"limit"`
	}
	if err := decode(args, &query); err != nil {
		return Reply{}, err
	}
	if query.Limit < 0 || query.Limit > logPageLimit {
		return Reply{}, fmt.Errorf("limit must be 1-%d", logPageLimit)
	}
	return Reply{Data: runLogs.since(query.Since, query.Limit)}, nil
}
