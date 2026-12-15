package main

import (
	"context"
	"encoding/json"
	"fmt"
	"image"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/automation"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// terminalAutomation extends the common MCP controls with terminal-session
// tapes. Screenshots and video continue to use the shared capture tools.
type terminalAutomation struct {
	base   *automation.Session
	app    *terminalApp
	queue  chan *terminalAutomationRequest
	mu     sync.Mutex
	tapes  map[string][]byte
	serial uint64
}

type terminalAutomationRequest struct {
	ctx    context.Context
	method string
	args   json.RawMessage
	result chan terminalAutomationResult
}

type terminalAutomationResult struct {
	reply automation.Reply
	err   error
}

func (h *terminalAutomation) Update(app *fluidui.UI) bool {
	changed := h.base.Update(app)
	for range 16 {
		select {
		case request := <-h.queue:
			if err := request.ctx.Err(); err != nil {
				request.result <- terminalAutomationResult{err: err}
				continue
			}
			reply, err := h.invokeOnUI(request.method, request.args)
			request.result <- terminalAutomationResult{reply: reply, err: err}
			changed = changed || request.method == "play_tape" && err == nil
		default:
			return changed
		}
	}
	return changed
}

func (h *terminalAutomation) BlocksPhysicalInput() bool                 { return h.base.BlocksPhysicalInput() }
func (h *terminalAutomation) NeedsFrame(now time.Time) bool             { return h.base.NeedsFrame(now) }
func (h *terminalAutomation) Capture(pixels *image.RGBA, now time.Time) { h.base.Capture(pixels, now) }
func (h *terminalAutomation) CaptureFailed(err error)                   { h.base.CaptureFailed(err) }

func (h *terminalAutomation) AutomationTools() []automation.ToolDefinition {
	return []automation.ToolDefinition{
		{Name: "start_tape", Description: "Record PTY output, delivered terminal input, native host key/text events, query replies and resize events in a replayable fluidui terminal JSONL tape.", Schema: json.RawMessage(`{"type":"object","properties":{},"additionalProperties":false}`)},
		{Name: "stop_tape", Description: "Stop terminal tape recording and return the tape as a downloadable application/x-ndjson resource.", Schema: json.RawMessage(`{"type":"object","properties":{},"additionalProperties":false}`)},
		{Name: "play_tape", Description: "Replay a previously captured terminal tape through the live terminal renderer. Recorded terminal input and native host events are preserved for audit but are not sent to a shell.", Schema: json.RawMessage(`{"type":"object","properties":{"id":{"type":"string","minLength":1}},"required":["id"],"additionalProperties":false}`)},
	}
}

func (h *terminalAutomation) Invoke(ctx context.Context, method string, args json.RawMessage) (automation.Reply, error) {
	switch method {
	case "start_tape", "stop_tape", "play_tape":
	default:
		return h.base.Invoke(ctx, method, args)
	}
	request := &terminalAutomationRequest{
		ctx: ctx, method: method, args: append(json.RawMessage(nil), args...),
		result: make(chan terminalAutomationResult, 1),
	}
	select {
	case <-ctx.Done():
		return automation.Reply{}, ctx.Err()
	case h.queue <- request:
	}
	select {
	case <-ctx.Done():
		return automation.Reply{}, ctx.Err()
	case result := <-request.result:
		return result.reply, result.err
	}
}

// invokeOnUI runs terminal tape operations on the same goroutine as terminal
// rendering and native input recording.
func (h *terminalAutomation) invokeOnUI(method string, args json.RawMessage) (automation.Reply, error) {
	switch method {
	case "start_tape":
		if err := decodeTapeArgs(args, nil); err != nil {
			return automation.Reply{}, err
		}
		if h.app.tape != nil {
			return automation.Reply{}, fmt.Errorf("a terminal tape is already recording")
		}
		if h.app.playback != nil {
			return automation.Reply{}, fmt.Errorf("cannot record while a terminal tape is playing")
		}
		h.app.tape = newTerminalTape(h.app.columns, h.app.rows)
		return automation.Reply{Data: map[string]any{"recording": true, "columns": h.app.columns, "rows": h.app.rows}}, nil
	case "stop_tape":
		if err := decodeTapeArgs(args, nil); err != nil {
			return automation.Reply{}, err
		}
		data, err := h.app.tape.finish()
		if err != nil {
			return automation.Reply{}, err
		}
		h.app.tape = nil
		h.mu.Lock()
		h.serial++
		id := fmt.Sprintf("terminal-tape-%d", h.serial)
		h.tapes[id] = data
		if len(h.tapes) > 8 {
			for old := range h.tapes {
				if old != id {
					delete(h.tapes, old)
					break
				}
			}
		}
		h.mu.Unlock()
		resource := &automation.Resource{URI: "fluidui://captures/" + id, Name: id + ".jsonl", MIMEType: "application/x-ndjson", Data: data}
		return automation.Reply{Data: map[string]any{"recording": false, "id": id, "bytes": len(data), "format": "fluidui-terminal-tape/v1"}, Resource: resource}, nil
	case "play_tape":
		var request struct {
			ID string `json:"id"`
		}
		if err := decodeTapeArgs(args, &request); err != nil {
			return automation.Reply{}, err
		}
		if request.ID == "" || strings.ContainsAny(request.ID, "/\\") {
			return automation.Reply{}, fmt.Errorf("invalid terminal tape id")
		}
		if h.app.tape != nil || h.app.playback != nil {
			return automation.Reply{}, fmt.Errorf("terminal tape recording or playback is already active")
		}
		h.mu.Lock()
		data, ok := h.tapes[request.ID]
		h.mu.Unlock()
		if !ok {
			return automation.Reply{}, fmt.Errorf("terminal tape %q was not found in this session", request.ID)
		}
		playback, err := parseTerminalTape(data)
		if err != nil {
			return automation.Reply{}, err
		}
		_, _ = h.app.terminal.Write([]byte("\x1bc"))
		if err := h.app.terminal.Resize(playback.columns, playback.rows); err != nil {
			return automation.Reply{}, err
		}
		h.app.columns, h.app.rows = playback.columns, playback.rows
		playback.started = time.Now()
		h.app.playback = playback
		if h.app.game != nil {
			h.app.game.OnDemand = false
		}
		return automation.Reply{Data: map[string]any{"playing": true, "id": request.ID, "events": len(playback.records)}}, nil
	default:
		return automation.Reply{}, fmt.Errorf("unknown terminal automation operation %q", method)
	}
}

func (h *terminalAutomation) ReadResource(ctx context.Context, uri string) (automation.Resource, error) {
	if strings.HasPrefix(uri, "fluidui://captures/terminal-tape-") {
		h.mu.Lock()
		data, ok := h.tapes[strings.TrimPrefix(uri, "fluidui://captures/")]
		h.mu.Unlock()
		if !ok {
			return automation.Resource{}, fmt.Errorf("terminal tape not found")
		}
		id := strings.TrimPrefix(uri, "fluidui://captures/")
		return automation.Resource{URI: uri, Name: id + ".jsonl", MIMEType: "application/x-ndjson", Data: data}, nil
	}
	return h.base.ReadResource(ctx, uri)
}

func decodeTapeArgs(raw json.RawMessage, target any) error {
	decoder := json.NewDecoder(strings.NewReader(string(raw)))
	decoder.DisallowUnknownFields()
	if target == nil {
		var empty struct{}
		target = &empty
	}
	return decoder.Decode(target)
}
