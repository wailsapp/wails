package datasamples

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// offerNow is dogfood 19's clock: Saturday 26 December 2026, 14:00, a
// week that started on Monday the 21st.
var offerNow = time.Date(2026, 12, 26, 14, 0, 0, 0, time.Local)

// offerCall is one agent tool call.
type offerCall struct {
	Tool string
	Args json.RawMessage
}

// schemaCalls are fixture's calls that make its schema: its tables,
// columns and settings, without its sample rows or its screens.
func schemaCalls(t *testing.T, fixture string) []offerCall {
	t.Helper()
	file, err := os.Open(filepath.Join("agentmcp", "testdata", fixture))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var calls []offerCall
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 64<<10), 1<<20)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		var call struct {
			Tool      string          `json:"tool"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal([]byte(line), &call); err != nil {
			t.Fatalf("%s: %v", fixture, err)
		}
		switch call.Tool {
		case "constructor_add_table", "constructor_add_column", "constructor_update_column", "constructor_delete_column", "constructor_rename_column", "constructor_update_settings":
			calls = append(calls, offerCall{call.Tool, call.Arguments})
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	return calls
}

// offerTally counts what TestPresetSamplesAgree checked.
type offerTally struct {
	stage, oneEach, dated, visits int
}
