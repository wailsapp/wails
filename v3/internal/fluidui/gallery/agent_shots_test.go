package gallery

import (
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/testrender"
	. "github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/skins"
	"github.com/wailsapp/wails/v3/pkg/fluidui/syntax"
)

// agentShot is one picture of the agent chat components: a tree, and what to
// do to it once it is laid out and drawn once.
type agentShot struct {
	name          string
	width, height int
	build         func() Element
	after         func(t *testing.T, app *UI)
}

// drawAgentShots lays out and draws each shot in both skins, light and dark, with the
// text measurer a window uses. Set AGENT_SHOTS to a folder, and build with the
// reference tag, to keep the pictures; without it the shots are still drawn and checked.
func drawAgentShots(t *testing.T, shots []agentShot) {
	t.Helper()
	folder := os.Getenv("AGENT_SHOTS")
	for _, name := range []string{skins.Borealis, skins.Australis} {
		family, ok := skins.Lookup(name)
		if !ok {
			t.Fatal(name)
		}
		for _, dark := range []bool{false, true} {
			theme, mode := family.Light, "light"
			if dark {
				theme, mode = family.Dark, "dark"
			}
			for _, shot := range shots {
				t.Run(name+"/"+mode+"/"+shot.name, func(t *testing.T) {
					renderer, err := testRenderer(shot.width, shot.height, 1, theme)
					if err != nil {
						t.Skip("no CPU renderer here: ", err)
					}
					defer renderer.Close()
					app := NewUI()
					app.SetSkin(family.Skin)
					app.MeasureWidget = renderer.MeasureWidget
					view := Rect{W: float64(shot.width), H: float64(shot.height)}
					root := FlexColumn(shot.build()).ID("root").Size(view.W, view.H).Padding(16).Gap(12)
					// The window paints its background; here the root does.
					root.Widget.Paint = func(r *Renderer, b Rect) { r.Fill(b, 0, r.Theme.Background) }
					if err := app.AddTree(root); err != nil {
						t.Fatal(err)
					}
					if err := app.Layout(view); err != nil {
						t.Fatal(err)
					}
					app.Draw(renderer)
					if shot.after != nil {
						shot.after(t, app)
						if err := app.Layout(view); err != nil {
							t.Fatal(err)
						}
					}
					// A second pass draws with the measurements the first one made.
					app.Draw(renderer)
					if err := app.Layout(view); err != nil {
						t.Fatal(err)
					}
					app.Draw(renderer)
					if folder == "" {
						return
					}
					if renderer.GPU() {
						t.Fatal("AGENT_SHOTS needs the CPU renderer: go test -tags reference")
					}
					file, err := os.Create(filepath.Join(folder, name+"-"+mode+"-"+shot.name+".png"))
					if err != nil {
						t.Fatal(err)
					}
					defer file.Close()
					if err := png.Encode(file, renderer.Image()); err != nil {
						t.Fatal(err)
					}
				})
			}
		}
	}
}

func TestAgentComponentShots(t *testing.T) {
	long := strings.TrimSuffix(strings.Repeat("=== RUN   TestParseConfig\n--- PASS: TestParseConfig (0.00s)\n", 60), "\n")
	footer := func(id string) []Element {
		return []Element{
			Select().ID(id + "-model").Options([]SelectOption{{Value: "opus", Label: "Opus 4.1"}, {Value: "sonnet", Label: "Sonnet 4.5"}}).Value("opus").Width(Px(140)),
			NewText("Enter to send · Shift+Enter for a new line", TextProps{Size: 12, Truncate: true}).ID(id + "-hint").Muted(),
		}
	}
	drawAgentShots(t, []agentShot{
		{name: "prompt-input", width: 640, height: 960, build: func() Element {
			return FlexColumn(
				NewPromptInput(PromptInputProps{Placeholder: "Ask Claude to change something…", Footer: footer("empty")}).ID("empty"),
				NewPromptInput(PromptInputProps{Value: "Fix the failing config test.\nKeep the defaults in one place,\nand add a test for an empty path.", Footer: footer("draft")}).ID("draft"),
				NewPromptInput(PromptInputProps{MinRows: 1, Value: strings.Repeat("A long instruction that wraps across the width of the composer. ", 3)}).ID("wrap"),
				NewPromptInput(PromptInputProps{Placeholder: "Claude is working…", Busy: true}).ID("busy"),
				NewPromptInput(PromptInputProps{Value: "Offline: this agent is not running", Disabled: true}).ID("off"),
				NewPromptInput(PromptInputProps{MaxRows: 4, Value: strings.TrimSuffix(strings.Repeat("a line of a pasted log\n", 12), "\n")}).ID("max"),
			).ID("prompts").Gap(12).Grow(1)
		}, after: func(t *testing.T, app *UI) {
			if err := app.Focus("draft::input"); err != nil {
				t.Fatal(err)
			}
		}},
		{name: "tool-call", width: 640, height: 720, build: func() Element {
			return FlexColumn(
				NewToolCall(ToolCallProps{Name: "Read", Summary: "pkg/config/config.go", Status: ToolCallSucceeded}).ID("read"),
				NewToolCall(ToolCallProps{Name: "Bash", Summary: "go test ./pkg/config/... -run TestParseConfig -count=1 -v -race -timeout 10m"}).ID("bash"),
				NewToolCall(ToolCallProps{Name: "Edit", Summary: "config.go · +2 -1", Status: ToolCallSucceeded, Open: true,
					Input: `{"file_path": "pkg/config/config.go", "replace_all": false}`, InputLanguage: syntax.JSON,
					Output: demoPatch, OutputLanguage: syntax.Diff}).ID("edit"),
				NewToolCall(ToolCallProps{Name: "Bash", Summary: "go vet ./...", Status: ToolCallFailed, Open: true,
					Output: "# example.com/config\n./config.go:14:2: declared and not used: err\nexit status 1"}).ID("fail"),
			).ID("calls").Gap(8).Grow(1)
		}, after: func(t *testing.T, app *UI) {
			app.KeyDown(KeyTab, false) // keyboard focus on the first row
		}},
		{name: "tool-call-wide", width: 420, height: 220, build: func() Element {
			return NewToolCall(ToolCallProps{Name: "Bash", Summary: "go test", Status: ToolCallSucceeded, Open: true, InputLanguage: syntax.JSON,
				Input: `{"command": "go test ./pkg/config/... -run TestParseConfig -count=1 -v -race", "timeout": 600000}`, Output: "ok  \texample.com/config\t0.012s"}).ID("wide")
		}},
		{name: "work-group", width: 640, height: 520, build: func() Element {
			call := func(id, name, summary string, status ToolCallStatus) Element {
				return NewToolCall(ToolCallProps{Name: name, Summary: summary, Status: status, Quiet: true}).ID(id)
			}
			return FlexColumn(
				NewWorkGroup(WorkGroupProps{Summary: "Ran 2 commands and read 2 files"},
					call("d1", "Read", "pkg/config/config.go", ToolCallSucceeded), call("d2", "Read", "pkg/config/config_test.go", ToolCallSucceeded),
					call("d3", "Bash", "go test ./pkg/config/...", ToolCallSucceeded), call("d4", "Bash", "go vet ./...", ToolCallSucceeded)).ID("done"),
				NewWorkGroup(WorkGroupProps{Summary: "Changed 2 files", Open: true},
					call("o1", "Edit", "config.go · +2 -1", ToolCallSucceeded), call("o2", "Edit", "config_test.go · +14", ToolCallSucceeded)).ID("open"),
				NewWorkGroup(WorkGroupProps{Summary: "Read 1 file"}, call("s1", "Read", "README.md", ToolCallSucceeded)).ID("one"),
				NewWorkGroup(WorkGroupProps{Summary: "Running go test ./...", Active: true},
					call("l1", "Read", "main.go", ToolCallSucceeded), call("l2", "Bash", "go test ./...", ToolCallRunning)).ID("live"),
				NewWorkGroup(WorkGroupProps{Summary: "Ran 2 commands · go vet failed", Failed: true},
					call("f1", "Bash", "go build ./...", ToolCallSucceeded), call("f2", "Bash", "go vet ./...", ToolCallFailed)).ID("failed"),
			).ID("groups").Gap(4).Grow(1)
		}},
		{name: "tool-call-long", width: 560, height: 420, build: func() Element {
			return NewToolCall(ToolCallProps{Name: "Bash", Summary: "go test -v ./...", Status: ToolCallSucceeded, Open: true, Output: long}).ID("tests")
		}},
		{name: "status-dot", width: 420, height: 200, build: func() Element {
			row := func(id string, dot StatusDotProps, name, state string) Element {
				return FlexRow(NewStatusDot(dot).ID(id+"-dot"), Text(name).ID(id+"-name").Weight(500), NewText(state, TextProps{Truncate: true}).ID(id+"-state").Muted()).ID(id).Gap(8).Align(AlignCenter).NoShrink()
			}
			return FlexColumn(
				row("claude", StatusDotProps{Tone: ToneWarning, Pulse: true, Label: "Running"}, "Claude Code", "Running · editing config.go"),
				row("codex", StatusDotProps{Tone: ToneSuccess, Label: "Idle"}, "Codex", "Idle"),
				row("review", StatusDotProps{Tone: ToneDestructive, Label: "Error"}, "Review", "Failed · exit status 1"),
				row("deploy", StatusDotProps{Tone: ToneMuted, Label: "Offline"}, "Deploy", "Offline")).ID("agents").Gap(12)
		}},
		{name: "diff", width: 640, height: 300, build: func() Element {
			return NewTextView(TextViewOptions{Text: demoPatch, Language: syntax.Diff, LineNumbers: true}).ID("patch").Grow(1)
		}},
		{name: "markdown-reply", width: 640, height: 560, build: func() Element {
			return NewMessageScroller(MessageScrollerOptions{Messages: []Element{
				NewMessage("Why does the config ignore my defaults?", MessageProps{Role: MessageUser, Initials: "ME"}).ID("ask"),
				NewMarkdownView(MarkdownViewOptions{Text: demoMarkdownReply, AutoHeight: true}).ID("reply"),
				NewMessage("Thanks, that fixed it.", MessageProps{Role: MessageUser, Initials: "ME"}).ID("thanks"),
			}}).ID("chat").Grow(1)
		}},
	})
}

// TestPromptInputHeightMatchesItsDrawnLines checks, on the CPU renderer in both
// skins and at several widths, that the composer's field is exactly as tall as
// the lines the textarea draws: it does not scroll below MaxRows, and its last
// line ends at the field's bottom.
func TestPromptInputHeightMatchesItsDrawnLines(t *testing.T) {
	text := strings.Repeat("Refactor the config loader so defaults apply first. ", 4)
	for _, name := range []string{skins.Borealis, skins.Australis} {
		family, _ := skins.Lookup(name)
		for _, width := range []int{300, 420, 640, 900} {
			renderer, err := testrender.New(width, 600, 1, family.Light)
			if err != nil {
				t.Skip("no CPU renderer here: ", err)
			}
			app := NewUI()
			app.SetSkin(family.Skin)
			app.MeasureWidget = renderer.MeasureWidget
			var prompt *PromptInput
			if err := app.AddTree(FlexColumn(NewPromptInput(PromptInputProps{MinRows: 1, MaxRows: 20, Value: text}).ID("p").Into(&prompt)).ID("root").Size(float64(width), 600).Padding(16)); err != nil {
				t.Fatal(err)
			}
			for range 2 {
				if err := app.Layout(Rect{W: float64(width), H: 600}); err != nil {
					t.Fatal(err)
				}
				app.Draw(renderer)
			}
			renderer.Close()
			field, _ := app.Bounds("p::input")
			caret, _ := app.CaretBounds("p::input")
			var scroll *AccessibilityScroll
			for _, node := range app.AccessibilityTree() {
				if node.WidgetID == "p::input" {
					scroll = node.Scroll
				}
			}
			if scroll == nil || scroll.MaxY > 0.5 {
				t.Errorf("%s at %d: the field scrolls (%+v) though it is under MaxRows", name, width, scroll)
			}
			if gap := field.Y + field.H - (caret.Y + caret.H); gap < 0 || gap > 10 {
				t.Errorf("%s at %d: the last line ends %v above the field's bottom (field %+v, caret %+v)", name, width, gap, field, caret)
			}
		}
	}
}
