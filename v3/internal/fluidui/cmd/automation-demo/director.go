package main

import (
	"context"
	"encoding/json"
	"fmt"
	"image/color"
	"os"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// The director is an ordinary MCP client. Every interaction and live component
// edit crosses the HTTP endpoint, exactly as it would from an external agent.
func runRehearsal(ctx context.Context, endpoint string) error {
	client, err := mcp.NewClient(&mcp.Implementation{Name: "fluidui-demo-director", Version: "1"}, nil).
		Connect(ctx, &mcp.StreamableClientTransport{Endpoint: endpoint}, nil)
	if err != nil {
		return err
	}
	defer client.Close()
	for first := true; ; first = false {
		d := &rehearsal{ctx: ctx, client: client, capture: first}
		if err := d.run(); err != nil {
			return err
		}
		d.pause(3 * time.Second)
		if d.err != nil {
			return d.err
		}
	}
}

type rehearsal struct {
	ctx     context.Context
	client  *mcp.ClientSession
	capture bool
	err     error
	widgets map[string]fluidui.WidgetInfo
}

func (d *rehearsal) run() error {
	d.inspect()
	d.input(map[string]any{"type": "reset"})
	d.move(850, 100, 0)
	d.caption("A little intention. A calmer workspace.")
	if d.capture {
		d.call("start_video", map[string]any{"fps": 30, "max_seconds": 30})
	}
	d.pause(1200 * time.Millisecond)
	d.typeName()
	d.adjustControls()
	d.buildPreview()
	d.pause(1800 * time.Millisecond)
	if d.capture {
		d.snapshot("finished")
		d.logCapture("video", d.call("stop_video", nil))
	}
	return d.err
}

func (d *rehearsal) typeName() {
	d.caption("The cursor glides. Every keystroke has a place.")
	d.clickWidget("demo-name", 500)
	d.pause(250 * time.Millisecond)
	d.input(map[string]any{"type": "key", "key": "a", "meta": true})
	d.pause(150 * time.Millisecond)
	d.snapshot("keyboard")
	d.pause(450 * time.Millisecond)
	pauses := [...]time.Duration{80, 110, 170, 90, 140}
	for i, ch := range "Quiet mornings" {
		d.input(map[string]any{"type": "text", "text": string(ch)})
		d.pause(pauses[i%len(pauses)] * time.Millisecond)
		if i == 4 {
			d.snapshot("keyboard-row")
			d.pause(350 * time.Millisecond)
		}
	}
	d.pause(300 * time.Millisecond)
	d.input(map[string]any{"type": "key", "key": "tab"})
	lastKey := time.Now()
	d.pause(150 * time.Millisecond)
	d.snapshot("keyboard-full-row")
	// Account for capture time so this frame lands midway through the fall,
	// which begins after 1.2 seconds of keyboard inactivity.
	d.pause(max(0, 1450*time.Millisecond-time.Since(lastKey)))
	d.snapshot("fallout")
	d.pause(550 * time.Millisecond)
}

func (d *rehearsal) adjustControls() {
	d.caption("Clicks ripple. A held pointer makes the drag visible.")
	d.clickWidget("demo-notify", 550)
	d.pause(60 * time.Millisecond)
	d.snapshot("click")
	d.pause(700 * time.Millisecond)
	d.inspect()
	w := d.widget("demo-intensity")
	// The slider reserves an eight-pixel thumb radius at either end.
	x, y := w.Bounds.X+8+(w.Bounds.W-16)*w.Value/100, w.Bounds.Y+w.Bounds.H/2
	target := w.Bounds.X + 8 + (w.Bounds.W-16)*.76
	if w.Value > 65 {
		target = w.Bounds.X + 8 + (w.Bounds.W-16)*.34
	}
	d.move(x, y, 500)
	d.pause(250 * time.Millisecond)
	d.input(map[string]any{"type": "down", "x": x, "y": y})
	d.move(target, y, 1100)
	d.input(map[string]any{"type": "up", "x": target, "y": y})
	d.pause(900 * time.Millisecond)
	d.clickWidget("demo-action", 550)
	d.pause(650 * time.Millisecond)
}

func (d *rehearsal) buildPreview() {
	d.caption("An agent can compose the interface while it is running.")
	d.inspect()
	method, args := "add_components", map[string]any{"widgets": liveNote(false)}
	if _, exists := d.widgets["demo-live-note"]; exists {
		method, args["id"] = "replace_components", "demo-live-note"
	}
	d.call(method, args)
	d.pause(1700 * time.Millisecond)
	d.caption("Add a component. Replace it. Keep the moment flowing.")
	d.call("replace_components", map[string]any{"id": "demo-live-note", "widgets": liveNote(true)})
	d.move(875, 590, 650)
	d.pause(1600 * time.Millisecond)
	d.caption("A complete rehearsal, ready to replay.")
}

func liveNote(ready bool) []map[string]any {
	title, detail, status := "Making room for focus", "A new component, added live.", "Composing"
	fill := color.NRGBA{R: 246, G: 248, B: 250, A: 255}
	if ready {
		title, detail, status = "Ready for a slower morning", "Replaced live by an agent.", "Your space is ready"
		fill = color.NRGBA{R: 218, G: 239, B: 231, A: 255}
	}
	rootBounds := fluidui.Rect{X: 20, Y: 235, W: 284, H: 140}
	statusBounds := fluidui.Rect{X: 18, Y: 16, W: 248, H: 18}
	titleBounds := fluidui.Rect{X: 18, Y: 46, W: 248, H: 30}
	detailBounds := fluidui.Rect{X: 18, Y: 88, W: 248, H: 24}
	return []map[string]any{
		{"id": "demo-live-note", "kind": "flex", "parent": "demo-preview", "bounds": boundsArgs(rootBounds), "flex": absoluteBounds(rootBounds),
			"surface": fluidui.SurfaceStyle{Radius: 16, Fill: fluidui.Paint{Color: fill}}},
		{"id": "demo-live-status", "kind": "text", "parent": "demo-live-note", "bounds": boundsArgs(statusBounds), "flex": absoluteBounds(statusBounds), "text": status, "size": 10, "weight": 600},
		{"id": "demo-live-title", "kind": "text", "parent": "demo-live-note", "bounds": boundsArgs(titleBounds), "flex": absoluteBounds(titleBounds), "text": title, "size": 16, "weight": 600},
		{"id": "demo-live-detail", "kind": "text", "parent": "demo-live-note", "bounds": boundsArgs(detailBounds), "flex": absoluteBounds(detailBounds), "text": detail, "size": 13, "weight": 400},
	}
}

func (d *rehearsal) caption(text string) {
	w := d.widget("demo-caption")
	d.call("replace_components", map[string]any{"id": w.ID, "widgets": []map[string]any{{
		"id": w.ID, "kind": "text", "parent": w.Parent, "bounds": boundsArgs(w.Bounds), "text": text, "size": 19, "weight": 500,
	}}})
}

func boundsArgs(b fluidui.Rect) map[string]float64 {
	return map[string]float64{"x": b.X, "y": b.Y, "w": b.W, "h": b.H}
}

func (d *rehearsal) clickWidget(id string, duration int) {
	w := d.widget(id)
	x, y := w.Bounds.X+w.Bounds.W/2, w.Bounds.Y+w.Bounds.H/2
	d.move(x, y, duration)
	d.input(map[string]any{"type": "click", "x": x, "y": y})
}

func (d *rehearsal) move(x, y float64, duration int) {
	d.input(map[string]any{"type": "move", "x": x, "y": y, "duration_ms": duration})
}

func (d *rehearsal) input(event map[string]any) {
	d.call("input", map[string]any{"events": []map[string]any{event}})
}

func (d *rehearsal) inspect() {
	result := d.call("inspect", nil)
	if result == nil {
		return
	}
	var state struct {
		Widgets []fluidui.WidgetInfo `json:"widgets"`
	}
	data, err := json.Marshal(result.StructuredContent)
	if err == nil {
		err = json.Unmarshal(data, &state)
	}
	if err != nil {
		d.err = fmt.Errorf("decode component tree: %w", err)
		return
	}
	d.widgets = make(map[string]fluidui.WidgetInfo, len(state.Widgets))
	for _, w := range state.Widgets {
		d.widgets[w.ID] = w
	}
}

func (d *rehearsal) widget(id string) fluidui.WidgetInfo {
	w, ok := d.widgets[id]
	if !ok && d.err == nil {
		d.err = fmt.Errorf("demo component %q is missing", id)
	}
	return w
}

func (d *rehearsal) call(name string, args any) *mcp.CallToolResult {
	if d.err != nil {
		return nil
	}
	if args == nil {
		args = map[string]any{}
	}
	result, err := d.client.CallTool(d.ctx, &mcp.CallToolParams{Name: name, Arguments: args})
	if err == nil && result.IsError {
		data, _ := json.Marshal(result.Content)
		err = fmt.Errorf("tool rejected the request: %s", data)
	}
	if err != nil {
		d.err = fmt.Errorf("%s: %w", name, err)
		return nil
	}
	return result
}

func (d *rehearsal) pause(duration time.Duration) {
	if d.err != nil {
		return
	}
	timer := time.NewTimer(duration)
	defer timer.Stop()
	select {
	case <-d.ctx.Done():
		d.err = d.ctx.Err()
	case <-timer.C:
	}
}

func (d *rehearsal) snapshot(stage string) {
	if d.capture {
		d.logCapture(stage, d.call("screenshot", nil))
	}
}

func (d *rehearsal) logCapture(stage string, result *mcp.CallToolResult) {
	if result != nil {
		data, _ := json.Marshal(result.StructuredContent)
		fmt.Fprintf(os.Stderr, "automation demo %s: %s\n", stage, data)
	}
}
