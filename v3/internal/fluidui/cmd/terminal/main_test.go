package main

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/stage"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

type localEchoTestPTY struct{ values []bool }

func (p *localEchoTestPTY) Read([]byte) (int, error)  { return 0, nil }
func (p *localEchoTestPTY) Write([]byte) (int, error) { return 0, nil }
func (p *localEchoTestPTY) Close() error              { return nil }
func (p *localEchoTestPTY) Resize(int, int) error     { return nil }
func (p *localEchoTestPTY) SetLocalEcho(enabled bool) error {
	p.values = append(p.values, enabled)
	return nil
}

func TestTerminalShellEnvironmentAdvertisesColorSupport(t *testing.T) {
	got := terminalShellEnvironment([]string{
		"PATH=/usr/bin",
		"NO_COLOR=1",
		"TERM=dumb",
		"COLORTERM=",
		"TERM=vt100",
	})
	values := make(map[string][]string)
	for _, entry := range got {
		key, value, _ := strings.Cut(entry, "=")
		values[key] = append(values[key], value)
	}
	if _, exists := values["NO_COLOR"]; exists {
		t.Fatal("inherited NO_COLOR disables colours in the color-capable terminal")
	}
	for key, want := range map[string]string{"TERM": "xterm-256color", "COLORTERM": "truecolor"} {
		if got := values[key]; len(got) != 1 || got[0] != want {
			t.Errorf("%s values = %#v, want one %q", key, got, want)
		}
	}
	if got := values["PATH"]; len(got) != 1 || got[0] != "/usr/bin" {
		t.Errorf("PATH values = %#v, want preserved PATH", got)
	}
}

func TestTerminalAppAppliesSRMLocalEchoToPTY(t *testing.T) {
	pty := &localEchoTestPTY{}
	app := &terminalApp{shell: &terminalShell{pty: pty}}
	app.setLocalEcho(true)
	app.setLocalEcho(false)
	if len(pty.values) != 2 || !pty.values[0] || pty.values[1] {
		t.Fatalf("PTY local-echo transitions = %v, want [true false]", pty.values)
	}
}

func TestTerminalTapeRecordsNativeInputBeforeWidgetDispatch(t *testing.T) {
	app := &terminalApp{tape: newTerminalTape(80, 24)}
	app.recordNativeInput(stage.NativeInputEvent{Type: "focus", Focused: true})
	app.recordNativeInput(stage.NativeInputEvent{
		Type: "key", Key: fluidui.KeyUp, Modifiers: fluidui.Modifiers{Shift: true, Control: true},
	})
	data, err := app.tape.finish()
	if err != nil {
		t.Fatal(err)
	}
	playback, err := parseTerminalTape(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(playback.records) != 2 || playback.records[0].Type != "native" || playback.records[1].Type != "native" {
		t.Fatalf("native input tape records = %#v, want two native events", playback.records)
	}
	var focus stage.NativeInputEvent
	if err := json.Unmarshal(playback.records[0].Data, &focus); err != nil {
		t.Fatal(err)
	}
	if focus.Type != "focus" || !focus.Focused {
		t.Fatalf("native window focus event = %+v, want focused", focus)
	}
	var event stage.NativeInputEvent
	if err := json.Unmarshal(playback.records[1].Data, &event); err != nil {
		t.Fatal(err)
	}
	if event.Type != "key" || event.Key != fluidui.KeyUp || !event.Modifiers.Shift || !event.Modifiers.Control {
		t.Fatalf("native input event = %+v, want modified Up key", event)
	}
}
