package constructor

import (
	"cmp"
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/wailsapp/wails/v3/internal/fluidui/workspaces"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// goroutinePlace is where a goroutine is: its top frame, and the first frame in the
// project's code, which is what a person asks about it.
type goroutinePlace struct {
	top, own DebugFrame
	hasOwn   bool
}

// syncTrees gives the trees what the debugger knows now.
func (d *debugState) syncTrees() {
	e := d.e
	if d.frameTree == nil {
		return
	}
	var frames []fluidui.TreeNode
	for i, frame := range d.frames {
		node := fluidui.TreeNode{ID: fmt.Sprintf("f:%d", i), Text: shortFunction(frame.Name), Icon: lucide.Layers}
		if frame.File != "" {
			node.Detail = fmt.Sprintf("%s:%d", filepath.Base(frame.File), frame.Line)
		}
		project, _ := ProjectDirectory(e.Path)
		node.Muted = frame.Subtle || !within(project, frame.File)
		frames = append(frames, node)
	}
	if len(frames) == 0 {
		frames = []fluidui.TreeNode{{ID: "f:none", Text: e.debug.stateLine(), Disabled: true}}
	}
	e.reportBuild(d.frameTree.SetNodes(frames))
	if len(d.frames) > 0 {
		_ = d.frameTree.Select(fmt.Sprintf("f:%d", d.frame))
	}

	nodes, expanded := e.debug.variableNodes()
	e.reportBuild(d.varTree.SetTree(nodes, expanded))
	e.reportBuild(d.goTree.SetTree(e.debug.goroutineNodes()))
	e.debug.syncInlineValues()
}

// variableNodes is the Variables tree: watches first, as in GoLand, then the frame's
// arguments and locals, each opening to its members.
func (d *debugState) variableNodes() ([]fluidui.TreeNode, []string) {
	d.nodeRefs = map[string]int{}
	d.nodeValues = map[string]DebugVariable{}
	d.pages = map[string]variablePage{}
	var nodes []fluidui.TreeNode
	var expanded []string
	var add func(parent, id string, v DebugVariable, icon lucide.Icon)
	add = func(parent, id string, v DebugVariable, icon lucide.Icon) {
		branch := v.Reference > 0
		if isProperty(v) {
			inner, _ := fieldValue(v.Value, "value")
			branch = composite(inner)
		}
		node := fluidui.TreeNode{ID: id, Parent: parent, Text: v.Name, Detail: "= " + variableDetail(v), Icon: icon, Branch: branch, Muted: isUnreadable(v)}
		nodes = append(nodes, node)
		d.nodeValues[id] = v
		if v.Reference <= 0 {
			return
		}
		d.nodeRefs[id] = v.Reference
		members, loaded := d.values[v.Reference]
		if d.expanded[id] {
			expanded = append(expanded, id)
		}
		if !loaded || !d.expanded[id] {
			return
		}
		for _, member := range members {
			add(id, id+"/"+member.Name, member, memberIcon(member))
		}
		// A long slice or map comes a page at a time, as GoLand pages it.
		if shown := len(members) - v.Named; v.Indexed > shown && shown >= 0 {
			more := id + "/…more"
			nodes = append(nodes, fluidui.TreeNode{ID: more, Parent: id, Text: fmt.Sprintf("… %d more", v.Indexed-shown), Detail: "click to show the next " + strconv.Itoa(min(debugPage, v.Indexed-shown)), Icon: lucide.Ellipsis})
			d.pages[more] = variablePage{reference: v.Reference, start: shown}
		}
	}
	for i, watch := range d.watches {
		v := DebugVariable{Name: watch}
		if value, ok := d.watched[watch]; ok && d.paused {
			v = value.value
			v.Name = watch
			if value.err != "" {
				v.Value, v.Type, v.Reference = value.err, "", 0
			}
		} else if d.paused {
			v.Value = "…"
		} else {
			v.Value = "shown when paused"
		}
		add("", fmt.Sprintf("w:%d", i), v, lucide.Eye)
	}
	if d.paused {
		for _, scope := range d.scopes {
			list, loaded := d.values[scope.Reference]
			if !loaded {
				continue
			}
			for _, v := range list {
				// A result not yet set has nothing to say until the function returns.
				if strings.HasPrefix(v.Name, "~r") && isUnreadable(v) {
					continue
				}
				add("", "v:"+scope.Name+"/"+v.Name, v, memberIcon(v))
			}
		}
	}
	if len(nodes) == 0 {
		text := "Paused nowhere: variables show at a breakpoint"
		if d.paused {
			text = "Loading…"
		}
		nodes = []fluidui.TreeNode{{ID: "v:none", Text: text, Disabled: true}}
	}
	return nodes, expanded
}

func memberIcon(v DebugVariable) lucide.Icon {
	if isProperty(v) {
		inner, _ := fieldValue(v.Value, "value")
		v = DebugVariable{Value: inner}
		if composite(inner) {
			v.Reference = 1
		}
	}
	switch {
	case v.Reference > 0:
		return lucide.Braces
	case strings.HasPrefix(v.Value, "\""):
		return lucide.Quote
	}
	return lucide.Variable
}

func isUnreadable(v DebugVariable) bool {
	return strings.Contains(v.Value, "(unreadable") || strings.Contains(v.Value, "could not find symbol")
}

// debugPage is how many more of a long slice's or map's items a click shows.
const debugPage = 100

type variablePage struct{ reference, start int }

// showMoreVariables loads the next page of a long collection, chosen by its row.
func (d *debugState) showMoreVariables(id string) {
	page, ok := d.pages[id]
	debugger := d.debugger
	if !ok || debugger == nil {
		return
	}
	delete(d.pages, id) // one click, one page
	go func() {
		items, err := debugger.MoreVariables(page.reference, page.start, debugPage)
		d.post(func(e *Editor) {
			if e.debug.debugger != debugger {
				return
			}
			if err != nil {
				e.debug.problem = err.Error()
			} else {
				e.debug.values[page.reference] = append(e.debug.values[page.reference], items...)
			}
			e.debug.dirty = true
		})
	}()
}

// expandVariable opens a value's members, asking Delve for them the first time.
func (d *debugState) expandVariable(change fluidui.TreeExpansion) {
	d.expanded[change.ID] = change.Expanded
	reference := d.nodeRefs[change.ID]
	if !change.Expanded || reference <= 0 {
		return
	}
	if _, loaded := d.values[reference]; loaded {
		d.dirty = true
		return
	}
	debugger := d.debugger
	if debugger == nil {
		return
	}
	unbox := isProperty(d.nodeValues[change.ID])
	go func() {
		members, err := membersOf(debugger, reference)
		if unbox && err == nil {
			members, err = propertyMembers(debugger, members)
		}
		d.post(func(e *Editor) {
			if e.debug.debugger != debugger {
				return
			}
			if err != nil {
				e.debug.problem = err.Error()
			}
			e.debug.values[reference] = members
			e.debug.dirty = true
		})
	}()
}

func isProperty(v DebugVariable) bool {
	return strings.Contains(v.Type, "fluidui.Property[") || strings.Contains(v.Type, "/fluidui.Property[")
}

// composite is whether a value has members to open: a struct, a slice or a map.
func composite(value string) bool {
	value = strings.TrimSpace(value)
	return strings.Contains(value, "{") || strings.HasPrefix(value, "[") || strings.Contains(value, "len: ")
}

// propertyMembers is what a fluidui.Property holds, opened: the members of its value.
func propertyMembers(debugger Debugger, members []DebugVariable) ([]DebugVariable, error) {
	for _, member := range members {
		if member.Name == "value" {
			if member.Reference <= 0 {
				return nil, nil
			}
			return membersOf(debugger, member.Reference)
		}
	}
	return members, nil
}

// fieldValue is one field's value in a value as Delve writes it, such as value in
// fluidui.Property[string] {mu: …, value: "Ada", nextID: 1}, whole: its braces, brackets
// and quotes are kept together.
func fieldValue(text, field string) (string, bool) {
	at := strings.Index(text, field+": ")
	for at > 0 && text[at-1] != ' ' && text[at-1] != '{' {
		next := strings.Index(text[at+1:], field+": ")
		if next < 0 {
			return "", false
		}
		at += 1 + next
	}
	if at < 0 {
		return "", false
	}
	rest := text[at+len(field)+2:]
	depth, quoted := 0, false
	for i, r := range rest {
		switch {
		case quoted && r == '\\':
			continue
		case r == '"' && (i == 0 || rest[i-1] != '\\'):
			quoted = !quoted
		case quoted:
		case r == '{' || r == '[' || r == '(':
			depth++
		case r == '}' || r == ']' || r == ')':
			if depth == 0 {
				return strings.TrimSpace(rest[:i]), true
			}
			depth--
		case r == ',' && depth == 0:
			return strings.TrimSpace(rest[:i]), true
		}
	}
	return strings.TrimSpace(rest), true
}

// membersOf is what a value is made of. A pointer's one member is what it points at,
// without a name, and GoLand shows that value's members in its place: a *Preferences
// opens to the fields of the Preferences.
func membersOf(debugger Debugger, reference int) ([]DebugVariable, error) {
	members, err := debugger.Variables(reference)
	for hops := 0; err == nil && hops < 4 && len(members) == 1 && members[0].Name == "" && members[0].Reference > 0; hops++ {
		members, err = debugger.Variables(members[0].Reference)
	}
	return members, err
}

func (d *debugState) variableTooltip(id string) string {
	e := d.e
	v, ok := e.debug.nodeValues[id]
	if !ok {
		return ""
	}
	text := v.Name
	if v.Type != "" {
		text += " " + shortTypes(v.Type)
	}
	return text + "\n" + shortTypes(v.Value)
}

var (
	// packagePath is the import path before a package's name, as in
	// github.com/wailsapp/wails/v3/pkg/fluidui.Property: what is left reads as Go does.
	packagePath = regexp.MustCompile(`(?:[A-Za-z0-9_.\-]+/)+([A-Za-z_][A-Za-z0-9_]*\.)`)
	sliceLength = regexp.MustCompile(`^len: (\d+), cap: \d+, (.*)$`)
)

// shortTypes writes types as code does, with package names but not their paths.
func shortTypes(text string) string { return packagePath.ReplaceAllString(text, "$1") }

// variableDetail is a value as GoLand shows one: its type in braces, then what it is.
// A struct is its type; its fields are its members. A fluidui.Property is its value.
func variableDetail(v DebugVariable) string {
	typ, value := shortTypes(v.Type), shortTypes(v.Value)
	if typ != "" {
		value = strings.TrimSpace(strings.TrimPrefix(value, typ))
		value = strings.TrimSpace(strings.TrimPrefix(value, strings.TrimPrefix(typ, "*")))
	}
	// A fluidui.Property is a box the code reads through: what is in it is what it is.
	if isProperty(v) {
		if inner, ok := fieldValue(v.Value, "value"); ok {
			return clipValue(shortTypes(inner))
		}
	}
	switch {
	case typ == "":
	case strings.HasPrefix(value, "{") && v.Reference > 0 && !strings.Contains(typ, "Property["):
		value = "" // a struct: its fields are below
	case sliceLength.MatchString(value):
		found := sliceLength.FindStringSubmatch(value)
		value = "len " + found[1] + "  " + found[2]
	}
	value = clipValue(value)
	if typ == "" {
		return value
	}
	return strings.TrimSpace("{" + typ + "} " + value)
}

// goroutineNodes groups the goroutines by where they are in the project's code, with
// the runtime's own goroutines in a group of their own, as GoLand does.
func (d *debugState) goroutineNodes() ([]fluidui.TreeNode, []string) {
	e := d.e
	if !d.paused || len(d.threads) == 0 {
		return []fluidui.TreeNode{{ID: "g:none", Text: "Goroutines show when the app is paused", Disabled: true}}, nil
	}
	project, _ := ProjectDirectory(e.Path)
	groups := map[string][]DebugThread{}
	var order []string
	runtimeCount := 0
	for _, thread := range d.threads {
		place, known := d.places[thread.ID]
		key := "Somewhere else"
		switch {
		case !known:
			key = "Finding where…"
		case place.hasOwn && within(project, place.own.File):
			key = shortFunction(place.own.Name)
		case strings.HasPrefix(place.top.Name, "runtime.") || strings.Contains(place.top.Name, "/runtime/"):
			runtimeCount++
			if !d.showRuntime {
				continue
			}
			key = "The runtime"
		default:
			key = shortFunction(place.top.Name)
		}
		if _, seen := groups[key]; !seen {
			order = append(order, key)
		}
		groups[key] = append(groups[key], thread)
	}
	slices.SortStableFunc(order, func(a, b string) int {
		// The stopped goroutine's group first, then by how many are there.
		return cmp.Or(boolRank(!slices.ContainsFunc(groups[a], func(t DebugThread) bool { return t.ID == d.thread }))-boolRank(!slices.ContainsFunc(groups[b], func(t DebugThread) bool { return t.ID == d.thread })), len(groups[b])-len(groups[a]))
	})
	var nodes []fluidui.TreeNode
	var expanded []string
	for i, key := range order {
		group := fmt.Sprintf("g:%d", i)
		nodes = append(nodes, fluidui.TreeNode{ID: group, Text: key, Detail: fmt.Sprintf("%d", len(groups[key])), Icon: lucide.Workflow, Branch: true})
		if key != "The runtime" {
			expanded = append(expanded, group)
		}
		for _, thread := range groups[key] {
			node := fluidui.TreeNode{ID: fmt.Sprintf("t:%d", thread.ID), Parent: group, Text: fmt.Sprintf("Goroutine %d", thread.ID), Icon: lucide.Activity}
			if place, ok := d.places[thread.ID]; ok {
				where := place.top
				if place.hasOwn {
					where = place.own
				}
				node.Detail = shortFunction(where.Name)
				if where.File != "" {
					node.Detail += fmt.Sprintf("  %s:%d", filepath.Base(where.File), where.Line)
				}
			}
			if thread.ID == d.thread {
				node.Icon, node.Text = lucide.CirclePause, node.Text+" (stopped here)"
			}
			nodes = append(nodes, node)
		}
	}
	if !d.showRuntime && runtimeCount > 0 {
		nodes = append(nodes, fluidui.TreeNode{ID: "g:runtime-hidden", Text: fmt.Sprintf("%d of the runtime's own goroutines are hidden", runtimeCount), Disabled: true})
	}
	return nodes, expanded
}

func (d *debugState) goroutineTooltip(id string) string {
	e := d.e
	thread, err := strconv.Atoi(strings.TrimPrefix(id, "t:"))
	if err != nil {
		return ""
	}
	place, ok := e.debug.places[thread]
	if !ok {
		return ""
	}
	return fmt.Sprintf("%s\n%s:%d", place.top.Name, place.top.File, place.top.Line)
}

// chooseGoroutine shows a goroutine's stack and variables.
func (d *debugState) chooseGoroutine(id string) {
	e := d.e
	thread, err := strconv.Atoi(strings.TrimPrefix(id, "t:"))
	if err != nil || !strings.HasPrefix(id, "t:") {
		return
	}
	if thread != e.debug.thread {
		e.debug.selectThread(thread)
	}
	e.reportBuild(e.Workspace.Activate(debugPanelID))
}

// loadGoroutinePlaces asks where every goroutine is, a few at a time.
func (d *debugState) loadGoroutinePlaces() {
	e := d.e
	debugger := d.debugger
	if debugger == nil || !d.paused || d.placesLoading {
		return
	}
	threads := slices.Clone(d.threads)
	var missing []DebugThread
	for _, thread := range threads {
		if _, known := d.places[thread.ID]; !known {
			missing = append(missing, thread)
		}
	}
	if len(missing) == 0 {
		return
	}
	d.placesLoading = true
	project, _ := ProjectDirectory(e.Path)
	go func() {
		places := map[int]goroutinePlace{}
		var mu sync.Mutex
		var wg sync.WaitGroup
		limit := make(chan struct{}, 8)
		for _, thread := range missing {
			wg.Add(1)
			limit <- struct{}{}
			go func(thread DebugThread) {
				defer wg.Done()
				defer func() { <-limit }()
				frames, err := debugger.Stack(thread.ID)
				if err != nil || len(frames) == 0 {
					return
				}
				place := goroutinePlace{top: frames[0]}
				for _, frame := range frames {
					if within(project, frame.File) {
						place.own, place.hasOwn = frame, true
						break
					}
				}
				mu.Lock()
				places[thread.ID] = place
				mu.Unlock()
			}(thread)
		}
		wg.Wait()
		d.post(func(e *Editor) {
			e.debug.placesLoading = false
			if e.debug.debugger != debugger || !e.debug.paused {
				return
			}
			for id, place := range places {
				e.debug.places[id] = place
			}
			e.debug.dirty = true
		})
	}()
}

// syncInlineValues writes the stopped frame's values beside the lines that set them,
// as GoLand does, in the editor's file while it is that frame's.
func (d *debugState) syncInlineValues() {
	e := d.e
	source := e.widgets[codeSource]
	if source == nil || e.code.panel == nil {
		return
	}
	notes := map[int]string{}
	if d.paused && d.stopLine > 0 && e.settings.InlineValues && canonicalPath(d.stopFile) == e.debug.file() {
		first := e.code.panel.firstLine()
		lines := strings.Split(source.Text, "\n")
		stop := d.stopLine - first
		if stop >= 0 && stop < len(lines) {
			start := stop
			for start > 0 && !strings.HasPrefix(strings.TrimSpace(lines[start]), "func ") {
				start--
			}
			for _, scope := range d.scopes {
				for _, v := range d.values[scope.Reference] {
					if line, ok := settingLine(lines[start:stop+1], v.Name); ok {
						value := inlineValue(v)
						at := first + start + line
						if notes[at] != "" {
							notes[at] += ", "
						}
						notes[at] += v.Name + ": " + value
					}
				}
			}
		}
	}
	source.LineNotes = notes
}

// settingLine is the line in a function's lines, up to the stop, that gives a name its
// value: where it is declared or last assigned, or the func line for an argument.
func settingLine(lines []string, name string) (int, bool) {
	if !isIdentifier(name) {
		return 0, false
	}
	word := regexp.MustCompile(`(^|[^A-Za-z0-9_.])` + regexp.QuoteMeta(name) + `([^A-Za-z0-9_]|$)`)
	assign := regexp.MustCompile(`(^|[^A-Za-z0-9_.])` + regexp.QuoteMeta(name) + `\s*(,[^=]*)?(:=|=[^=]|\+\+|--|[-+*/]=)`)
	found := -1
	for i, line := range lines {
		code := line
		if at := strings.Index(code, "//"); at >= 0 {
			code = code[:at]
		}
		switch {
		case i == 0 && word.MatchString(code):
			found = i // a parameter, or the receiver
		case assign.MatchString(code), strings.Contains(code, "range") && word.MatchString(code) && strings.Contains(code, ":="):
			found = i
		}
	}
	return found, found >= 0
}

func isIdentifier(name string) bool {
	if name == "" || name == "_" {
		return false
	}
	for i, r := range name {
		if !(r == '_' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || i > 0 && r >= '0' && r <= '9') {
			return false
		}
	}
	return true
}

// inlineValue is a value short enough to sit after a line of code.
func inlineValue(v DebugVariable) string {
	detail := variableDetail(DebugVariable{Value: v.Value, Type: v.Type, Reference: v.Reference})
	if at := strings.Index(detail, "} "); strings.HasPrefix(detail, "{") && at > 0 {
		detail = detail[at+2:]
	}
	if runes := []rune(detail); len(runes) > 40 {
		detail = string(runes[:40]) + "…"
	}
	return detail
}

const (
	goroutinesPanelID  = "debug-goroutines"
	breakpointsPanelID = "debug-breakpoints"
)

// debugPanels are the debugger's tool windows, which share its toolbar.
var debugPanels = []string{debugPanelID, goroutinesPanelID, breakpointsPanelID}

// withPanelActions gives the debugger's tool windows their toolbar, as GoLand's
// debugger has in its tab strip: start, resume, pause and stop, the steps, and
// whether a panic stops the app.
func (e *Editor) withPanelActions(panels []workspaces.Panel) []workspaces.Panel {
	d := &e.debug
	notPaused := func() bool { return d.session == nil || !d.paused }
	actions := []fluidui.DockAction{
		{ID: "debug-start", Label: "Debug", Icon: lucide.Bug, Shortcut: "F5", Run: func() error { e.debug.click(); return nil },
			Disabled: func() bool { return d.session != nil || e.OnDebug == nil || e.console.job != nil || d.install }},
		{ID: "debug-resume", Label: "Resume", Icon: lucide.Play, Shortcut: "F5", Disabled: notPaused, Run: func() error { e.debug.step("continue"); return nil }},
		{ID: "debug-pause", Label: "Pause", Icon: lucide.Pause, Shortcut: "F6", Run: func() error { e.debug.step("pause"); return nil },
			Disabled: func() bool { return d.session == nil || d.paused || !d.connected }},
		{ID: "debug-stop", Label: "Stop", Icon: lucide.Square, Shortcut: "Shift+F5", Run: func() error { e.StopJob(); return nil },
			Disabled: func() bool { return d.session == nil }},
		{ID: "debug-over", Label: "Step over", Icon: lucide.RedoDot, Shortcut: "F10", Disabled: notPaused, Run: func() error { e.debug.step("next"); return nil }},
		{ID: "debug-into", Label: "Step into", Icon: lucide.ArrowDownToDot, Shortcut: "F11", Disabled: notPaused, Run: func() error { e.debug.step("stepIn"); return nil }},
		{ID: "debug-out", Label: "Step out", Icon: lucide.ArrowUpFromDot, Shortcut: "Shift+F11", Disabled: notPaused, Run: func() error { e.debug.step("stepOut"); return nil }},
		{ID: "debug-panics", Label: "Pause on panics", Icon: lucide.Zap, Checked: func() bool { return d.panics }, Run: func() error { e.debug.setPanicBreak(!d.panics); return nil }},
	}
	toolbar := []string{"debug-start", "debug-resume", "debug-pause", "debug-stop", "", "debug-over", "debug-into", "debug-out", "", "debug-panics"}
	for i := range panels {
		if slices.Contains(debugPanels, panels[i].ID) {
			panels[i].Actions, panels[i].Toolbar = actions, toolbar
		}
	}
	return panels
}
