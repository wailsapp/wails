package constructor

import (
	"fmt"
	"runtime"

	"github.com/wailsapp/wails/v3/internal/deploytargets"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

const toolCommandTall = 30.

// checkTools looks at this computer in the background, and keeps what it finds until
// asked to look again. Each answer comes back through a channel for the next Tick.
func (e *Editor) checkTools() {
	t := &e.targets
	t.started, t.report = true, deploytargets.Report{}
	host := deploytargets.CurrentHost()
	if e.ToolHost != nil {
		host = *e.ToolHost
	}
	checks := make(chan deploytargets.Status, 64)
	t.checks, t.checking = checks, 1
	go func() {
		deploytargets.Check(host, func(status deploytargets.Status) { checks <- status })
		close(checks)
	}()
	t.dirty, e.deployDirty = true, true
}

// takeToolChecks puts in what has been found out since the last Tick.
func (e *Editor) takeToolChecks() bool {
	t := &e.targets
	if t.checks == nil {
		return false
	}
	changed := false
	for {
		select {
		case status, more := <-t.checks:
			if !more {
				t.checks, t.checking, t.pending = nil, 0, true
				return true
			}
			t.report[status.ID] = status
			t.pending = true
			changed = true
		default:
			return changed
		}
	}
}

// systemName is this computer's system as a person says it.
func systemName(system string) string {
	switch system {
	case "darwin":
		return "this Mac"
	case "windows":
		return "this PC"
	}
	return "this computer"
}

// toolsPageWidgets says what is here and how to get what is not: Go, which everything
// needs, first, and then what only some builds use, so that a tool not installed reads
// as something to add when it is wanted, not as something wrong.
func (e *Editor) toolsPageWidgets() []*fluidui.Widget {
	t := &e.targets
	system := e.toolSystem()
	head := "Tools on " + systemName(system)
	if t.checking > 0 {
		head = "Checking tools…"
	}
	again := &fluidui.Widget{ID: "target:tools:again", Kind: fluidui.ButtonKind, Text: "Check again", Icons: fluidui.IconSlots{Leading: lucide.RefreshCw}, Variant: fluidui.Outline, Disabled: t.checking > 0, Flex: &fluidui.FlexStyle{Height: fluidui.Px(26), NoShrink: true}, OnEvent: clicked(e.checkTools)}
	defs := sectionHead("target:tools", targetsForm, head, again)
	defs[0].Flex.Height = fluidui.Px(26)
	var required, optional []deploytargets.Tool
	for _, tool := range deploytargets.Tools() {
		if !tool.Applies(system) {
			continue
		}
		if tool.ID == "go" {
			required = append(required, tool)
		} else {
			optional = append(optional, tool)
		}
	}
	group := func(id, title, note string, tools []deploytargets.Tool, needed bool) {
		if len(tools) == 0 {
			return
		}
		defs = append(defs, &fluidui.Widget{ID: id + ":title", Parent: targetsForm, Kind: fluidui.TextKind, Text: title, Size: 11, Weight: 600, Tone: fluidui.ToneMuted, Flex: &fluidui.FlexStyle{Height: fluidui.Px(16), Margin: fluidui.Edges{Top: 10}, NoShrink: true}})
		if note != "" {
			defs = append(defs, deployNote(id+":note", targetsForm, note, deployMuted))
		}
		list := deployBox(id, targetsForm, fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Percent(100), NoShrink: true})
		list.Variant = fluidui.Outline
		defs = append(defs, list)
		for i, tool := range tools {
			defs = append(defs, e.toolWidgets(tool, system, list.ID, needed, i == len(tools)-1)...)
		}
	}
	group("target:tools:required", "REQUIRED", "", required, true)
	group("target:tools:optional", "OPTIONAL", "Each is needed only for the builds it names. Constructor's own builds and packages need Go alone.", optional, false)
	return defs
}

func (e *Editor) toolSystem() string {
	if e.ToolHost != nil {
		return e.ToolHost.OS
	}
	return runtime.GOOS
}

func (e *Editor) toolWidgets(tool deploytargets.Tool, system, parent string, needed, last bool) []*fluidui.Widget {
	t := &e.targets
	id := "target:tool:" + tool.ID
	status, known := t.report[tool.ID]
	missing := known && !status.Found
	box := deployBox(id, parent, fluidui.FlexStyle{Direction: fluidui.Column, Gap: 4, Width: fluidui.Percent(100), Padding: fluidui.Edges{Left: 12, Right: 12, Top: 10, Bottom: 10}})
	top := deployBox(id+":top", box.ID, fluidui.FlexStyle{AlignItems: fluidui.AlignCenter, Gap: 8, Width: fluidui.Percent(100), Height: fluidui.Px(22), NoShrink: true})
	glyph, tone, state := lucide.Circle, fluidui.ToneMuted, "Checking…"
	switch {
	case known && status.Found:
		glyph, tone, state = lucide.CircleCheck, fluidui.ToneSuccess, cmpOr(status.Detail, "Installed")
	case missing && needed:
		glyph, tone, state = lucide.CircleAlert, fluidui.ToneWarning, "Not installed: nothing builds without it"
	case missing:
		glyph, tone, state = lucide.CircleDashed, fluidui.ToneMuted, "Not installed"
	}
	defs := []*fluidui.Widget{box, top,
		{ID: id + ":icon", Parent: top.ID, Kind: fluidui.IconKind, Glyph: glyph, Tone: tone, Flex: &fluidui.FlexStyle{Width: fluidui.Px(14), Height: fluidui.Px(14), NoShrink: true}},
		{ID: id + ":name", Parent: top.ID, Kind: fluidui.TextKind, Text: tool.Name, Size: 13, Weight: 500, Flex: &fluidui.FlexStyle{NoShrink: true}},
		{ID: id + ":state", Parent: top.ID, Kind: fluidui.TextKind, Text: state, Size: 11, Tone: fluidui.ToneMuted, Truncate: true, Flex: &fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(0)}},
	}
	steps := tool.Install[system]
	open := t.install[tool.ID] || missing && needed || t.focus == tool.ID
	if missing && len(steps) > 0 && !(missing && needed) {
		label := "How to install"
		if open {
			label = "Hide"
		}
		defs = append(defs, &fluidui.Widget{ID: id + ":install", Parent: top.ID, Kind: fluidui.ButtonKind, Text: label, Size: 12, Variant: fluidui.Ghost, Flex: &fluidui.FlexStyle{Height: fluidui.Px(22), NoShrink: true}, OnEvent: clicked(func() {
			if t.install == nil {
				t.install = map[string]bool{}
			}
			t.install[tool.ID] = !open
			t.dirty = true
		})})
	}
	why := deployNote(id+":why", box.ID, tool.Why, deployMuted)
	why.Flex.Margin.Left = 22
	defs = append(defs, why)
	if missing && open {
		steps := e.stepWidgets(id+":step", box.ID, steps)
		for _, w := range steps {
			if w.Parent == box.ID {
				w.Flex.Margin.Left = 22
			}
		}
		defs = append(defs, steps...)
	}
	if !last {
		defs = append(defs, &fluidui.Widget{ID: id + ":rule", Parent: parent, Kind: fluidui.SeparatorKind, Flex: &fluidui.FlexStyle{Height: fluidui.Px(1), Width: fluidui.Percent(100), NoShrink: true}})
	}
	return defs
}

// stepWidgets is things for a person to do, in order.
func (e *Editor) stepWidgets(id, parent string, steps []deploytargets.Step) []*fluidui.Widget {
	var defs []*fluidui.Widget
	for i, step := range steps {
		stepID := fmt.Sprintf("%s:%d", id, i)
		if step.Label != "" {
			defs = append(defs, deployNote(stepID+":label", parent, step.Label, deployMuted))
		}
		if step.Command != "" {
			defs = append(defs, e.commandWidgets(stepID, parent, step.Command)...)
		}
	}
	return defs
}

// commandWidgets is a command to copy, as it would be typed.
func (e *Editor) commandWidgets(id, parent, command string) []*fluidui.Widget {
	row := deployBox(id, parent, fluidui.FlexStyle{AlignItems: fluidui.AlignCenter, Gap: 6, Width: fluidui.Percent(100), Height: fluidui.Px(toolCommandTall), NoShrink: true})
	text := &fluidui.Widget{ID: id + ":command", Parent: row.ID, Kind: fluidui.InputKind, Text: command, ReadOnly: true, FontFamily: fluidui.MonospaceFont, Size: 12, Flex: &fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(0), Height: fluidui.Px(toolCommandTall)}}
	copied := &fluidui.Widget{ID: id + ":copy", Parent: row.ID, Kind: fluidui.ButtonKind, Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.Copy}, Tooltip: "Copy", Flex: &fluidui.FlexStyle{Width: fluidui.Px(toolCommandTall), Height: fluidui.Px(toolCommandTall), NoShrink: true}, OnEvent: clicked(func() {
		if err := e.UI.Clipboard.WriteText(command); err != nil {
			e.report(err)
			return
		}
		e.Status = "Copied: " + command
	})}
	return []*fluidui.Widget{row, text, copied}
}

// scrollToTool brings the tool a link went to into view, once the page has its height.
func (e *Editor) scrollToTool() {
	t := &e.targets
	if t.focus == "" || t.page != pageTools {
		return
	}
	bounds, found := e.UI.Bounds("target:tool:" + t.focus)
	form, ok := e.UI.Bounds(targetsForm)
	if !found || !ok || bounds.H <= 0 {
		return
	}
	t.focus = ""
	e.reportBuild(e.UI.ScrollTo(targetsScroll, 0, bounds.Y-form.Y))
}

// toolsForRows is the report as the Deploy panel's rows read it.
func (e *Editor) needsOf(format string, project deploytargets.Project) []deploytargets.Missing {
	return deploytargets.Needs(e.targets.report, e.toolSystem(), format, project)
}
