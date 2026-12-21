package fluidui

import (
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui/syntax"
)

func addApprovalRequest(t *testing.T, props ApprovalRequestProps) (*UI, *ApprovalRequest) {
	t.Helper()
	ui := NewUI()
	r, _ := newFillRecorder(t, NeutralLight())
	ui.MeasureWidget = r.MeasureWidget
	var request *ApprovalRequest
	if err := ui.AddTree(idFlexColumn("timeline", idNewApprovalRequest("approval", props).Into(&request)).Size(560, 600)); err != nil {
		t.Fatal(err)
	}
	layoutAt(t, ui, 560, 600)
	return ui, request
}

func TestApprovalRequestValidation(t *testing.T) {
	for name, element := range map[string]Element{
		"empty ID":       idNewApprovalRequest("", ApprovalRequestProps{}),
		"unknown kind":   idNewApprovalRequest("a", ApprovalRequestProps{Kind: "network"}),
		"language":       idNewApprovalRequest("a", ApprovalRequestProps{DetailLanguage: "cobol"}),
		"no options":     idNewApprovalRequest("a", ApprovalRequestProps{Options: []ApprovalOption{}}),
		"empty value":    idNewApprovalRequest("a", ApprovalRequestProps{Options: []ApprovalOption{{Value: " ", Label: "Yes"}}}),
		"empty label":    idNewApprovalRequest("a", ApprovalRequestProps{Options: []ApprovalOption{{Value: "yes"}}}),
		"repeated value": idNewApprovalRequest("a", ApprovalRequestProps{Options: []ApprovalOption{{Value: "yes", Label: "Yes"}, {Value: "yes", Label: "Sure"}}}),
		"two primary": idNewApprovalRequest("a", ApprovalRequestProps{Options: []ApprovalOption{
			{Value: "yes", Label: "Yes", Primary: true}, {Value: "ok", Label: "OK", Primary: true}}}),
	} {
		if element.Err() == nil {
			t.Errorf("%s was accepted", name)
		}
	}
	if err := NewUI().AddTree(idNewApprovalRequest("a", ApprovalRequestProps{Kind: "network"})); err == nil {
		t.Fatal("AddTree took a request whose constructor failed")
	}
	var request *ApprovalRequest
	if element := idNewApprovalRequest("a", ApprovalRequestProps{}).Into(&request); element.Err() != nil || request.Kind() != ApprovalPermission {
		t.Fatalf("the empty kind should be a permission request: %v", element.Err())
	}
}

func TestApprovalRequestDefaultOptions(t *testing.T) {
	ui, _ := addApprovalRequest(t, ApprovalRequestProps{Kind: ApprovalCommand, Detail: "go test ./..."})
	decline, _ := ui.Lookup("approval::option:0")
	approve, _ := ui.Lookup("approval::option:2")
	more, _ := ui.Lookup("approval::more")
	if decline == nil || decline.Text != "Decline" || decline.Variant != Outline {
		t.Fatalf("decline %+v", decline)
	}
	if approve == nil || approve.Text != "Approve" || approve.Variant != Default {
		t.Fatalf("approve %+v: the primary option is the default button", approve)
	}
	if _, ok := ui.Lookup("approval::option:1"); ok {
		t.Fatal("Always allow this session should be listed under More, not a button")
	}
	if more == nil || more.Kind != DropdownKind || len(more.Options) != 1 || more.Options[0].Value != ApprovalOptionAlwaysAllow || more.Options[0].Label != "Always allow this session" {
		t.Fatalf("more %+v", more)
	}
	d, _ := ui.Bounds("approval::option:0")
	a, _ := ui.Bounds("approval::option:2")
	m, _ := ui.Bounds("approval::more")
	if !(d.X < a.X && a.X < m.X) || d.H != 24 || a.H != 24 || d.Y != a.Y || a.Y != m.Y {
		t.Fatalf("decline %+v approve %+v more %+v: compact buttons in a row, More last", d, a, m)
	}
}

func TestApprovalRequestPlacesOptions(t *testing.T) {
	for _, c := range []struct {
		name         string
		options      []ApprovalOption
		inline, more []int
	}{
		{"two", []ApprovalOption{{Value: "a", Label: "A"}, {Value: "b", Label: "B"}}, []int{0, 1}, nil},
		{"refusals and primary", []ApprovalOption{{Value: "cancel", Label: "Cancel"}, {Value: "x", Label: "X"}, {Value: "Deny", Label: "Deny"}, {Value: "go", Label: "Go", Primary: true}}, []int{0, 2, 3}, []int{1}},
		{"neither", []ApprovalOption{{Value: "a", Label: "A"}, {Value: "b", Label: "B"}, {Value: "c", Label: "C"}}, []int{0}, []int{1, 2}},
	} {
		inline, more := approvalPlacement(c.options)
		if !slices.Equal(inline, c.inline) || !slices.Equal(more, c.more) {
			t.Errorf("%s: inline %v more %v, want %v and %v", c.name, inline, more, c.inline, c.more)
		}
	}
	ui, _ := addApprovalRequest(t, ApprovalRequestProps{Options: []ApprovalOption{{Value: "no", Label: "No"}, {Value: "yes", Label: "Yes", Primary: true}}})
	if _, ok := ui.Lookup("approval::more"); ok || !ui.Visible("approval::option:0") || !ui.Visible("approval::option:1") {
		t.Fatal("two options are both buttons, with no More menu")
	}
}

func TestApprovalRequestLayout(t *testing.T) {
	ui, _ := addApprovalRequest(t, ApprovalRequestProps{Kind: ApprovalFileRead, Detail: "~/.ssh/config", App: "Claude Code", Reason: "Find the deploy host"})
	root, _ := ui.Bounds("approval")
	icon, _ := ui.Bounds("approval::icon")
	detail, _ := ui.Bounds("approval::detail")
	app, _ := ui.Bounds("approval::app")
	reason, _ := ui.Bounds("approval::reason")
	status, _ := ui.Bounds("approval::status")
	if root.W != 560 || icon.X != root.X+10 || icon.W != 14 || icon.H != 14 {
		t.Fatalf("root %+v icon %+v: the icon sits 10px in, as a tool call's does", root, icon)
	}
	if detail.X != icon.X+22 || detail.X+detail.W != root.X+root.W-10 {
		t.Fatalf("detail %+v: it fills the row beside the icon", detail)
	}
	if detail.H != 20 || icon.Y != detail.Y+approvalDetailInsets.Top+2 {
		t.Fatalf("detail %+v icon %+v: a one-line detail is one 18px line, the icon centred on it", detail, icon)
	}
	for name, b := range map[string]Rect{"app": app, "reason": reason, "status": status} {
		if b.X != detail.X {
			t.Errorf("%s at %v: lines up with the detail's text at %v", name, b.X, detail.X)
		}
	}
	if !(detail.Y < app.Y && app.Y < reason.Y && reason.Y < status.Y) || status.Y+status.H > root.Y+root.H {
		t.Fatalf("app %+v reason %+v status %+v: they follow the detail, inside the card", app, reason, status)
	}
	if ui.HasPendingTimers() {
		t.Fatal("a waiting request asks for frames")
	}
	if text, _ := ui.Lookup("approval::status-text"); text.Text != "Waiting for approval" || text.Tone != ToneWarning {
		t.Fatalf("status %q %v", text.Text, text.Tone)
	}
	ui2, _ := addApprovalRequest(t, ApprovalRequestProps{Kind: ApprovalCommand})
	if _, ok := ui2.Lookup("approval::app"); ok {
		t.Fatal("an empty App shows")
	}
	if detail, _ := ui2.Lookup("approval::detail"); detail.Text != "Command approval" {
		t.Fatalf("an empty detail reads %q, want the kind's name", detail.Text)
	}
}

func TestApprovalRequestDetailWrapsThenScrolls(t *testing.T) {
	long := strings.Repeat("go test ./pkg/... -count=1 -race && ", 8)
	ui, _ := addApprovalRequest(t, ApprovalRequestProps{Kind: ApprovalCommand, Detail: long, DetailLanguage: syntax.Shell})
	detail, _ := ui.Bounds("approval::detail")
	w, _ := ui.Lookup("approval::detail")
	if detail.H <= 20 || detail.H >= approvalDetailHeight || w.ReadOnly != true || w.FontFamily != MonospaceFont || w.Syntax != syntax.Shell {
		t.Fatalf("detail %+v: a long line wraps onto more lines, read-only, in highlighted monospace", detail)
	}
	script := strings.TrimSuffix(strings.Repeat("echo step\n", 30), "\n")
	ui, _ = addApprovalRequest(t, ApprovalRequestProps{Kind: ApprovalCommand, Detail: script})
	if detail, _ := ui.Bounds("approval::detail"); detail.H != approvalDetailHeight {
		t.Fatalf("a 30-line script is %v tall, want capped at %v", detail.H, approvalDetailHeight)
	}
	node := accessibleNode(t, ui, "approval::detail")
	if node.Scroll == nil || node.Scroll.MaxY <= 0 {
		t.Fatalf("the capped detail does not scroll: %+v", node.Scroll)
	}
	if node.Text == nil || !node.Text.ReadOnly || node.Name != "Command" {
		t.Fatalf("detail node %+v: a read-only text named for what it holds", node)
	}
}

func TestApprovalRequestDetailSelectsButDoesNotEdit(t *testing.T) {
	ui, _ := addApprovalRequest(t, ApprovalRequestProps{Kind: ApprovalCommand, Detail: "rm -rf ./build"})
	if err := ui.Focus("approval::detail"); err != nil {
		t.Fatal(err)
	}
	if err := ui.SetSelection("approval::detail", 0, len("rm -rf ./build")); err != nil {
		t.Fatal(err)
	}
	if text := ui.SelectedText("approval::detail"); text != "rm -rf ./build" {
		t.Fatalf("selected %q", text)
	}
	ui.TextInput("x")
	ui.KeyDown(KeyBackspace, false)
	w, _ := ui.Lookup("approval::detail")
	if w.Text != "rm -rf ./build" {
		t.Fatalf("the detail was edited to %q", w.Text)
	}
}

func TestApprovalRequestPointerChoice(t *testing.T) {
	var decided []string
	ui, request := addApprovalRequest(t, ApprovalRequestProps{Kind: ApprovalCommand, Detail: "make", OnDecide: func(v string) { decided = append(decided, v) }})
	clickWidget(t, ui, "approval::option:2")
	if len(decided) != 1 || decided[0] != ApprovalOptionApprove {
		t.Fatalf("OnDecide heard %v", decided)
	}
	if !request.Busy() || ui.Enabled("approval::option:0") || ui.Enabled("approval::more") || request.Decision() != "" {
		t.Fatal("a choice makes the request busy, its answers disabled, and leaves it waiting")
	}
	if !ui.Visible("approval::spinner") || ui.Visible("approval::status-icon") {
		t.Fatal("busy, a spinner replaces the shield")
	}
	if !accessibleNode(t, ui, "approval").Busy {
		t.Fatal("the busy request is not busy to assistive tools")
	}
	clickWidget(t, ui, "approval::option:0")
	if len(decided) != 1 {
		t.Fatal("a busy request was answered twice")
	}
	request.SetBusy(false)
	clickWidget(t, ui, "approval::option:0")
	if len(decided) != 2 || decided[1] != ApprovalOptionDecline {
		t.Fatalf("after SetBusy(false) the user can choose again: %v", decided)
	}
}

func TestApprovalRequestKeyboardChoice(t *testing.T) {
	var decided []string
	ui, request := addApprovalRequest(t, ApprovalRequestProps{Kind: ApprovalCommand, Detail: "make", OnDecide: func(v string) { decided = append(decided, v) }})
	order := []string{}
	for _, w := range ui.focusOrder() {
		if ui.tabStop(w) {
			order = append(order, w.ID)
		}
	}
	if strings.Join(order, " ") != "approval::detail approval::option:0 approval::option:2 approval::more" {
		t.Fatalf("keyboard order %v", order)
	}
	if err := ui.Focus("approval::option:2"); err != nil {
		t.Fatal(err)
	}
	ui.KeyDown(KeyEnter, false)
	if len(decided) != 1 || decided[0] != ApprovalOptionApprove {
		t.Fatalf("Enter on Approve: %v", decided)
	}
	// Busy, the keyboard still moves through the card, and answers nothing.
	ui.KeyDown(KeyTab, true)
	if ui.focused != "approval::option:0" && ui.focused != "approval::detail" {
		t.Fatalf("Shift+Tab from a busy Approve went to %q", ui.focused)
	}
	ui.KeyDown(KeyEnter, false)
	if len(decided) != 1 {
		t.Fatal("a busy request was answered from the keyboard")
	}
	request.SetBusy(false)
	if err := ui.Focus("approval::option:0"); err != nil {
		t.Fatal(err)
	}
	ui.KeyDown(KeySpace, false)
	if len(decided) != 2 || decided[1] != ApprovalOptionDecline {
		t.Fatalf("Space on Decline: %v", decided)
	}
	// The answer settles the card from inside the focused button's own turn.
	request.SetDecision(ApprovalOptionDecline, "")
	layoutAt(t, ui, 560, 600)
	if ui.focused != "approval::detail" {
		t.Fatalf("focus is on %q, want the detail once the buttons go", ui.focused)
	}
	ui.KeyDown(KeyTab, true)
	ui.KeyDown(KeyTab, false)
	if ui.focused != "approval::detail" {
		t.Fatalf("Tab lost its way after settling: %q", ui.focused)
	}
	if ui.HasPendingTimers() {
		t.Fatal("a settled request asks for frames")
	}
}

func TestApprovalRequestMoreMenu(t *testing.T) {
	var decided []string
	ui, request := addApprovalRequest(t, ApprovalRequestProps{Kind: ApprovalCommand, Detail: "make", OnDecide: func(v string) { decided = append(decided, v) }})
	more, _ := ui.Lookup("approval::more")
	ui.openSelect(more)
	ui.chooseSelect(0)
	if len(decided) != 1 || decided[0] != ApprovalOptionAlwaysAllow || !request.Busy() {
		t.Fatalf("choosing from More: %v", decided)
	}
	node := accessibleNode(t, ui, "approval::more")
	if node.Name != "More approval options" {
		t.Fatalf("More is named %q", node.Name)
	}
}

func TestApprovalRequestWarningOption(t *testing.T) {
	ui, _ := addApprovalRequest(t, ApprovalRequestProps{Options: []ApprovalOption{
		{Value: "decline", Label: "Decline"},
		{Value: "all", Label: "Allow all", Warning: "Allows every tool until you quit"},
	}})
	w, _ := ui.Lookup("approval::option:1")
	if w.Tooltip != "Allows every tool until you quit" || !w.Icons.any() {
		t.Fatalf("a warned option shows a sign and a tooltip: %+v", w)
	}
	if node := accessibleNode(t, ui, "approval::option:1"); node.Name != "Allow all" || node.Description != "Allows every tool until you quit" {
		t.Fatalf("node %+v", node)
	}
}

func TestApprovalRequestSettles(t *testing.T) {
	ui, request := addApprovalRequest(t, ApprovalRequestProps{Kind: ApprovalFileChange, Detail: "go.mod"})
	status, _ := ui.Lookup("approval::status-text")
	request.SetDecision(ApprovalOptionApprove, "")
	layoutAt(t, ui, 560, 600)
	if ui.Visible("approval::option:0") || ui.Visible("approval::more") || ui.Visible("approval::dot") || !ui.Visible("approval::status-icon") {
		t.Fatal("a settled request still shows its answers")
	}
	if status.Text != "Approved" || status.Tone != ToneMuted || request.Decision() != ApprovalOptionApprove || request.Busy() {
		t.Fatalf("status %q %v", status.Text, status.Tone)
	}
	if node := accessibleNode(t, ui, "approval"); node.Description != "Approved" || node.Busy {
		t.Fatalf("node %+v", node)
	}
	request.SetDecision(ApprovalOptionDecline, "")
	if status.Text != "Declined" || status.Tone != ToneDestructive {
		t.Fatalf("status %q %v", status.Text, status.Tone)
	}
	request.SetDecision(ApprovalOptionAlwaysAllow, "")
	if status.Text != "Always allowed this session" {
		t.Fatalf("status %q", status.Text)
	}
	request.SetDecision("deny", "Denied by policy")
	if status.Text != "Denied by policy" || status.Tone != ToneDestructive {
		t.Fatalf("status %q %v", status.Text, status.Tone)
	}
	request.SetDecision("", "")
	layoutAt(t, ui, 560, 600)
	if status.Text != "Waiting for approval" || !ui.Visible("approval::option:0") || request.Decision() != "" {
		t.Fatal("SetDecision(\"\", \"\") did not return the request to waiting")
	}
}

func TestApprovalRequestSettledFromAnOptionLabel(t *testing.T) {
	ui, request := addApprovalRequest(t, ApprovalRequestProps{Options: []ApprovalOption{{Value: "no", Label: "No"}, {Value: "once", Label: "Allow once", Primary: true}}})
	request.SetDecision("once", "")
	if status, _ := ui.Lookup("approval::status-text"); status.Text != "Allow once" {
		t.Fatalf("status %q, want the option's label", status.Text)
	}
}

func TestApprovalRequestControllerBeforeMount(t *testing.T) {
	var request *ApprovalRequest
	element := idNewApprovalRequest("approval", ApprovalRequestProps{Kind: ApprovalCommand, Detail: "make"}).Into(&request)
	request.SetBusy(true)
	request.SetDecision(ApprovalOptionApprove, "Approved in the composer")
	ui := NewUI()
	if err := ui.AddTree(idFlexColumn("timeline", element).Size(400, 300)); err != nil {
		t.Fatal(err)
	}
	layoutAt(t, ui, 400, 300)
	if status, _ := ui.Lookup("approval::status-text"); status.Text != "Approved in the composer" || ui.Visible("approval::option:2") || request.Busy() {
		t.Fatal("a decision set before mounting was lost")
	}
	added, err := ui.AddApprovalRequest("second", ApprovalRequestProps{Kind: ApprovalFileRead, Detail: "README.md"})
	if err != nil || added == nil || added.Root().ID != "second" {
		t.Fatalf("AddApprovalRequest: %v", err)
	}
}

func TestApprovalRequestIsAGroupNamedByKind(t *testing.T) {
	for kind, name := range map[ApprovalKind]string{
		ApprovalCommand:    "Command approval",
		ApprovalFileChange: "File change approval",
		ApprovalFileRead:   "File read approval",
		ApprovalPermission: "Permission request",
	} {
		ui, _ := addApprovalRequest(t, ApprovalRequestProps{Kind: kind, Detail: "x"})
		node := accessibleNode(t, ui, "approval")
		if node.Role != AccessibilityGroup || node.Name != name || node.Description != "Waiting for approval" {
			t.Errorf("%s: node %+v", kind, node)
		}
	}
}
