package automation

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// TestLiveMCP exercises a GPU-rendered app through its public MCP endpoint.
// FLUIDUI_MCP_URL connects to a running app; FLUIDUI_MCP_COMMAND launches a gallery
// binary over stdio. It has no in-process Handler or synthetic renderer.
// An app connected by URL remains open with the replacement panel visible.
func TestLiveMCP(t *testing.T) {
	a := connectLiveApp(t)
	initial := a.inspect()
	if initial.Viewport.W < 400 || initial.Viewport.H < 400 {
		t.Fatalf("live test needs a viewport at least 400×400, got %+v", initial.Viewport)
	}
	a.viewport = initial.Viewport
	a.call("input", map[string]any{"events": []InputEvent{{Type: "key", Key: "escape"}, {Type: "reset"}}})
	a.call("add_components", map[string]any{"widgets": a.initialWidgets()})
	added := a.inspect()
	root := a.widget(added, "root")
	if root.Bounds.W < 300 || root.Bounds.H < 300 || a.widget(added, "checkbox").Parent != root.ID {
		t.Fatalf("added tree has incorrect bounds or topology: %+v", root)
	}
	a.call("start_video", map[string]any{"fps": 10, "max_seconds": 5})
	before := a.screenshot("before.png")
	a.assertSurface(before, root.Bounds, liveBeforeColor)
	a.exerciseInput(added)
	a.exerciseAtomicReplacement()
	a.dwell(350 * time.Millisecond)
	a.call("replace_components", map[string]any{"id": a.id("root"), "widgets": a.replacementWidgets()})
	a.verifyReplacement()
	a.dwell(350 * time.Millisecond)
	after := a.screenshot("after.png")
	a.assertSurface(after, root.Bounds, liveAfterColor)
	if before.Bounds() != after.Bounds() || equalLivePixels(before, after, a.samplePoint(after, root.Bounds)) {
		t.Fatal("component replacement did not change the actual GPU-rendered pixels")
	}
	a.verifyVideo(root.Bounds)
	t.Logf("Verified screenshot, video, virtual input and live component add/replace at %.0f×%.0f logical pixels (%dx%d PNG)", initial.Viewport.W, initial.Viewport.H, after.Bounds().Dx(), after.Bounds().Dy())
}

var (
	liveBeforeColor = color.NRGBA{R: 220, G: 232, B: 255, A: 255}
	liveAfterColor  = color.NRGBA{R: 213, G: 243, B: 225, A: 255}
)

type liveInspection struct {
	Widgets  []fluidui.WidgetInfo `json:"widgets"`
	Viewport fluidui.Rect         `json:"viewport"`
}

type liveApp struct {
	t        *testing.T
	ctx      context.Context
	client   *mcp.ClientSession
	prefix   string
	output   string
	viewport fluidui.Rect
}

func connectLiveApp(t *testing.T) *liveApp {
	t.Helper()
	endpoint := os.Getenv("FLUIDUI_MCP_URL")
	command := os.Getenv("FLUIDUI_MCP_COMMAND")
	if endpoint == "" && command == "" {
		t.Skip("set FLUIDUI_MCP_URL to a running app, or FLUIDUI_MCP_COMMAND to a gallery binary")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 45*time.Second)
	t.Cleanup(cancel)
	transport := liveTransport(t, ctx, endpoint, command)
	client, err := mcp.NewClient(&mcp.Implementation{Name: "fluidui-live-test", Version: "1"}, nil).Connect(ctx, transport, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cancel(); client.Close() })
	a := &liveApp{t: t, ctx: ctx, client: client, prefix: fmt.Sprintf("mcp-live-%d-", time.Now().UnixNano()), output: os.Getenv("FLUIDUI_MCP_ARTIFACTS")}
	if a.output != "" {
		if err := os.MkdirAll(a.output, 0700); err != nil {
			t.Fatal(err)
		}
	}
	return a
}

func liveTransport(t *testing.T, ctx context.Context, endpoint, command string) mcp.Transport {
	t.Helper()
	if endpoint != "" {
		return &mcp.StreamableClientTransport{Endpoint: endpoint}
	}
	if !filepath.IsAbs(command) {
		t.Fatal("FLUIDUI_MCP_COMMAND must be the absolute path to a gallery binary")
	}
	cmd := exec.CommandContext(ctx, command, "--mcp=stdio", "--capture-dir="+t.TempDir())
	cmd.Stderr = os.Stderr
	return &mcp.CommandTransport{Command: cmd, TerminateDuration: time.Second}
}

func (a *liveApp) id(suffix string) string { return a.prefix + suffix }

func (a *liveApp) call(name string, args any) *mcp.CallToolResult {
	a.t.Helper()
	if args == nil {
		args = map[string]any{}
	}
	result, err := a.client.CallTool(a.ctx, &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		a.t.Fatalf("%s: %v", name, err)
	}
	if result.IsError {
		data, _ := json.Marshal(result.Content)
		a.t.Fatalf("%s returned a tool error: %s", name, data)
	}
	return result
}

func (a *liveApp) inspect() liveInspection {
	a.t.Helper()
	var state liveInspection
	data, err := json.Marshal(a.call("inspect", nil).StructuredContent)
	if err != nil || json.Unmarshal(data, &state) != nil {
		a.t.Fatalf("cannot decode live component state: %s, %v", data, err)
	}
	return state
}

func (a *liveApp) widget(state liveInspection, suffix string) fluidui.WidgetInfo {
	a.t.Helper()
	for _, w := range state.Widgets {
		if w.ID == a.id(suffix) {
			return w
		}
	}
	a.t.Fatalf("live component %q is missing", a.id(suffix))
	return fluidui.WidgetInfo{}
}

func (a *liveApp) root(fill color.NRGBA) map[string]any {
	return map[string]any{
		"id": a.id("root"), "kind": "flex", "bounds": map[string]any{"x": 24, "y": 64, "w": 352, "h": 320},
		"flex":    fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(352), Height: fluidui.Px(320), Padding: fluidui.AllEdges(18), Gap: 10},
		"surface": fluidui.SurfaceStyle{Radius: 14, Fill: fluidui.Paint{Color: fill}},
	}
}

func (a *liveApp) initialWidgets() []map[string]any {
	return []map[string]any{
		a.root(liveBeforeColor),
		{"id": a.id("heading"), "kind": "label", "parent": a.id("root"), "text": "Live MCP controls", "flex": fluidui.FlexStyle{Height: fluidui.Px(26), NoShrink: true}},
		{"id": a.id("checkbox"), "kind": "checkbox", "parent": a.id("root"), "text": "Agent clicked this checkbox", "flex": fluidui.FlexStyle{Width: fluidui.Px(24), Height: fluidui.Px(24), AlignSelf: fluidui.AlignStart, NoShrink: true}},
		{"id": a.id("input"), "kind": "input", "parent": a.id("root"), "placeholder": "Agent types Unicode here", "flex": fluidui.FlexStyle{Height: fluidui.Px(40), NoShrink: true}},
		{"id": a.id("scroll"), "kind": "scroll-area", "parent": a.id("root"), "bounds": map[string]any{"x": 0, "y": 0, "w": 316, "h": 120}, "content_height": 500, "flex": fluidui.FlexStyle{Height: fluidui.Px(120), NoShrink: true}, "scroll_area": fluidui.ScrollAreaOptions{Behavior: fluidui.ScrollInstant}},
		{"id": a.id("marker"), "kind": "label", "parent": a.id("scroll"), "text": "Scroll marker: virtual wheel input", "bounds": map[string]any{"x": 8, "y": 10, "w": 296, "h": 30}},
		{"id": a.id("lower"), "kind": "label", "parent": a.id("scroll"), "text": "Scrolled content", "bounds": map[string]any{"x": 8, "y": 150, "w": 296, "h": 30}},
	}
}

func (a *liveApp) replacementWidgets() []map[string]any {
	return []map[string]any{
		a.root(liveAfterColor),
		{"id": a.id("heading"), "kind": "label", "parent": a.id("root"), "text": "Agent replaced this container", "flex": fluidui.FlexStyle{Height: fluidui.Px(32), NoShrink: true}},
		{"id": a.id("switch"), "kind": "switch", "parent": a.id("root"), "text": "Replacement is live", "checked": true, "flex": fluidui.FlexStyle{Width: fluidui.Px(44), Height: fluidui.Px(24), AlignSelf: fluidui.AlignStart, NoShrink: true}},
		{"id": a.id("message"), "kind": "label", "parent": a.id("root"), "text": "Screenshot + video + input + live editing", "flex": fluidui.FlexStyle{Height: fluidui.Px(48), NoShrink: true}},
	}
}

func liveClick(w fluidui.WidgetInfo) InputEvent {
	return InputEvent{Type: "click", X: w.Bounds.X + 8, Y: w.Bounds.Y + w.Bounds.H/2}
}

func (a *liveApp) exerciseInput(added liveInspection) {
	a.t.Helper()
	checkbox, input := a.widget(added, "checkbox"), a.widget(added, "input")
	a.call("input", map[string]any{"events": []InputEvent{liveClick(checkbox), liveClick(input), {Type: "text", Text: "Café 👋 日本語"}}})
	state := a.inspect()
	if !a.widget(state, "checkbox").Checked || a.widget(state, "input").Text != "Café 👋 日本語" || !a.widget(state, "input").Focused {
		a.t.Fatalf("virtual click or Unicode input failed: checkbox=%+v input=%+v", a.widget(state, "checkbox"), a.widget(state, "input"))
	}
	a.call("input", map[string]any{"events": []InputEvent{{Type: "key", Key: "a", Control: true}, {Type: "key", Key: "backspace"}}})
	if value := a.widget(a.inspect(), "input").Text; value != "" {
		a.t.Fatalf("Ctrl+A then Backspace left text %q", value)
	}
	a.call("input", map[string]any{"events": []InputEvent{{Type: "text", Text: "Agent typed: Café ✓"}}})
	state = a.inspect()
	if value := a.widget(state, "input").Text; value != "Agent typed: Café ✓" {
		a.t.Fatalf("text after keyboard editing = %q", value)
	}
	marker, scroll := a.widget(state, "marker"), a.widget(state, "scroll")
	a.call("input", map[string]any{"events": []InputEvent{{Type: "scroll", X: scroll.Bounds.X + 40, Y: scroll.Bounds.Y + 40, DeltaY: 72}}})
	if after := a.widget(a.inspect(), "marker"); math.Abs(marker.Bounds.Y-after.Bounds.Y-72) > 1 {
		a.t.Fatalf("virtual wheel did not move content by72: before=%+v after=%+v", marker.Bounds, after.Bounds)
	}
}

func (a *liveApp) exerciseAtomicReplacement() {
	a.t.Helper()
	before := a.inspect()
	widgets := a.replacementWidgets()
	widgets = append(widgets, map[string]any{"id": a.id("switch"), "kind": "button", "parent": a.id("root")})
	result, err := a.client.CallTool(a.ctx, &mcp.CallToolParams{Name: "replace_components", Arguments: map[string]any{"id": a.id("root"), "widgets": widgets}})
	if err != nil || !result.IsError {
		a.t.Fatalf("duplicate-ID replacement should fail atomically: result=%+v err=%v", result, err)
	}
	after := a.inspect()
	if len(before.Widgets) != len(after.Widgets) {
		a.t.Fatal("rejected replacement changed the live component count")
	}
	for _, id := range []string{"root", "checkbox", "input", "scroll", "marker"} {
		old, current := a.widget(before, id), a.widget(after, id)
		if !reflect.DeepEqual(old, current) {
			a.t.Fatalf("rejected replacement changed %s: before=%+v after=%+v", id, old, current)
		}
	}
}

func (a *liveApp) verifyReplacement() {
	a.t.Helper()
	state := a.inspect()
	if a.widget(state, "root").Parent != "" || a.widget(state, "switch").Kind != fluidui.SwitchKind || !a.widget(state, "switch").Checked {
		a.t.Fatal("replacement root or switch has incorrect state")
	}
	for _, w := range state.Widgets {
		if w.ID == a.id("checkbox") || w.ID == a.id("input") || w.ID == a.id("scroll") {
			a.t.Fatalf("replaced child %s is still live", w.ID)
		}
	}
}

func (a *liveApp) screenshot(name string) image.Image {
	a.t.Helper()
	result := a.call("screenshot", nil)
	var data []byte
	for _, content := range result.Content {
		if img, ok := content.(*mcp.ImageContent); ok && img.MIMEType == "image/png" {
			data = img.Data
		}
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		a.t.Fatalf("screenshot must contain a decodable PNG: %v", err)
	}
	if img.Bounds().Dx() < int(a.viewport.W) || img.Bounds().Dy() < int(a.viewport.H) {
		a.t.Fatalf("screenshot is smaller than the logical viewport: %v", img.Bounds())
	}
	if captured := a.readCapture(result, "image/png"); !bytes.Equal(captured, data) {
		a.t.Fatal("screenshot resource differs from the inline PNG")
	}
	a.save(name, data)
	return img
}

func (a *liveApp) readCapture(result *mcp.CallToolResult, mime string) []byte {
	a.t.Helper()
	for _, content := range result.Content {
		if link, ok := content.(*mcp.ResourceLink); ok && link.MIMEType == mime {
			r, err := a.client.ReadResource(a.ctx, &mcp.ReadResourceParams{URI: link.URI})
			if err != nil || len(r.Contents) != 1 || r.Contents[0].MIMEType != mime {
				a.t.Fatalf("read capture %s: %+v, %v", link.URI, r, err)
			}
			return r.Contents[0].Blob
		}
	}
	a.t.Fatalf("capture reply has no %s resource", mime)
	return nil
}

func (a *liveApp) samplePoint(img image.Image, root fluidui.Rect) image.Point {
	return image.Pt(int((root.X+root.W/2)*float64(img.Bounds().Dx())/a.viewport.W), int((root.Y+root.H-16)*float64(img.Bounds().Dy())/a.viewport.H))
}

func (a *liveApp) assertSurface(img image.Image, root fluidui.Rect, want color.NRGBA) {
	a.t.Helper()
	p := a.samplePoint(img, root)
	got := color.NRGBAModel.Convert(img.At(p.X, p.Y)).(color.NRGBA)
	if !closeLiveColor(got, want, 3) {
		a.t.Fatalf("rendered surface at %v = %v, want %v", p, got, want)
	}
}

func closeLiveColor(a, b color.NRGBA, tolerance int) bool {
	return math.Abs(float64(int(a.R)-int(b.R))) <= float64(tolerance) && math.Abs(float64(int(a.G)-int(b.G))) <= float64(tolerance) && math.Abs(float64(int(a.B)-int(b.B))) <= float64(tolerance)
}

func equalLivePixels(a, b image.Image, p image.Point) bool {
	return color.NRGBAModel.Convert(a.At(p.X, p.Y)) == color.NRGBAModel.Convert(b.At(p.X, p.Y))
}

func (a *liveApp) verifyVideo(root fluidui.Rect) {
	a.t.Helper()
	video := a.readCapture(a.call("stop_video", nil), "video/x-msvideo")
	a.save("capture.avi", video)
	if len(video) < 224 || string(video[:4]) != "RIFF" || string(video[8:12]) != "AVI " || int(binary.LittleEndian.Uint32(video[4:8]))+8 != len(video) {
		a.t.Fatal("video resource is not a finalized RIFF AVI file")
	}
	frames := liveVideoFrames(a.t, video)
	var blue, green bool
	for _, frame := range frames {
		point := a.samplePoint(frame, root)
		c := color.NRGBAModel.Convert(frame.At(point.X, point.Y)).(color.NRGBA)
		blue = blue || closeLiveColor(c, liveBeforeColor, 12)
		green = green || closeLiveColor(c, liveAfterColor, 12)
	}
	if len(frames) < 2 || !blue || !green {
		a.t.Fatalf("video must show both live rendered component states: frames=%d before=%v after=%v", len(frames), blue, green)
	}
	a.t.Logf("Decoded %d real MJPEG video frames, including both component states", len(frames))
}

func liveVideoFrames(t *testing.T, video []byte) []image.Image {
	t.Helper()
	pos := bytes.Index(video, []byte("movi"))
	if pos < 0 {
		t.Fatal("AVI has no movie list")
	}
	var frames []image.Image
	for pos += 4; pos+8 <= len(video) && string(video[pos:pos+4]) == "00dc"; {
		size := int(binary.LittleEndian.Uint32(video[pos+4 : pos+8]))
		if size > len(video)-pos-8 {
			t.Fatal("AVI contains an incomplete frame")
		}
		frame, err := jpeg.Decode(bytes.NewReader(video[pos+8 : pos+8+size]))
		if err != nil {
			t.Fatalf("AVI frame is not decodable JPEG: %v", err)
		}
		frames = append(frames, frame)
		pos += 8 + size + size%2
	}
	return frames
}

func (a *liveApp) save(name string, data []byte) {
	a.t.Helper()
	if a.output == "" {
		return
	}
	path := filepath.Join(a.output, name)
	if err := os.WriteFile(path, data, 0600); err != nil {
		a.t.Fatal(err)
	}
	a.t.Logf("Saved %s (%d bytes)", path, len(data))
}

func (a *liveApp) dwell(duration time.Duration) {
	a.t.Helper()
	select {
	case <-time.After(duration):
	case <-a.ctx.Done():
		a.t.Fatal(a.ctx.Err())
	}
}
