package viewtrace

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Close writes what was recorded and lets the file go, so its folder can be removed,
// which Windows refuses while the file is open.
func TestClosingASessionWritesItAndLetsTheFileGo(t *testing.T) {
	folder := t.TempDir()
	session := &Session{Recorder: New(8), File: filepath.Join(folder, "trace.jsonl")}
	session.Follow()
	session.Recorder.Add(Record{Kind: KindEvent, Event: "change"})
	session.Close()
	session.Close() // twice is harmless
	data, err := os.ReadFile(session.File)
	if err != nil || !strings.Contains(string(data), `"kind":"event"`) {
		t.Fatalf("%q, %v", data, err)
	}
	if err := os.RemoveAll(folder); err != nil {
		t.Fatal("the file is still held: ", err)
	}
	(&Session{Recorder: New(8)}).Close()
	var none *Session
	none.Close()
}
