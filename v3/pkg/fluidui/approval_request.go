package fluidui

import (
	"fmt"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
	"github.com/wailsapp/wails/v3/pkg/fluidui/syntax"
)

// ApprovalKind is what an agent asks permission for. It picks the request's
// icon and the name assistive tools give it.
type ApprovalKind string

// The empty kind is ApprovalPermission, a general request.
const (
	// ApprovalCommand asks to run a command. Its Detail is the command line.
	ApprovalCommand ApprovalKind = "command"
	// ApprovalFileChange asks to write a file. Its Detail is the path or a patch.
	ApprovalFileChange ApprovalKind = "file-change"
	// ApprovalFileRead asks to read a file. Its Detail is the path.
	ApprovalFileRead ApprovalKind = "file-read"
	// ApprovalPermission asks for anything else, such as access to a tool.
	ApprovalPermission ApprovalKind = "permission"
)

// The values of the options an ApprovalRequest offers when it is given none.
// ApprovalOptionDecline is also how a request recognises a refusal among options of
// its own: see ApprovalOption.
const (
	ApprovalOptionApprove     = "approve"
	ApprovalOptionDecline     = "decline"
	ApprovalOptionAlwaysAllow = "always-allow"
)

// ApprovalOption is one answer to an ApprovalRequest. Value is what OnDecide
// receives and Label is what the user reads; both are required, and each Value
// is used once. Primary marks the answer most people give, usually Approve: it
// is drawn as the default button, and at most one option may be primary.
// Warning explains a risk, such as "Allows every command until you quit": the
// option shows a warning sign and the text as its tooltip and accessible
// description.
//
// An option whose Value is "decline", "deny", "reject" or "cancel" is a
// refusal. Refusals and the primary option are buttons on the request's status
// line; when there are more than two options the others are listed under More.
// A refused request settles with a cross.
type ApprovalOption struct {
	Value, Label string
	Primary      bool
	Warning      string
}

// ApprovalRequestProps configures an ApprovalRequest. Detail is what the agent
// wants to do: the command, the path or the request, shown in full in
// monospace, highlighted in DetailLanguage, such as syntax.Shell for a command.
// App names the program or tool asking and Reason is the agent's explanation;
// each shows only when set. Options are the answers, Decline, "Always allow
// this session" and Approve when nil. OnDecide receives the Value of the
// answer the user chooses.
type ApprovalRequestProps struct {
	Kind           ApprovalKind
	Detail         string
	DetailLanguage syntax.Language
	App, Reason    string
	Options        []ApprovalOption
	OnDecide       func(value string)
}

// ApprovalRequest is an agent asking permission inline in its timeline: what
// it wants to do, and the answers the user can give.
type ApprovalRequest struct {
	ui                  *UI
	root, detail        *Widget
	statusIcon, spinner *Widget
	statusText, dot     *Widget
	more                *Widget
	buttons             []*Widget
	options             []ApprovalOption
	kind                ApprovalKind
	label               string
	busy                bool
	decision, outcome   string
	onDecide            func(string)
	detailRows          approvalRows
}

// approvalRows remembers how many lines the detail wrapped to at one width.
type approvalRows struct {
	text        string
	width, size float64
	rows        int
}

// approvalDetailHeight is the most the detail grows before it scrolls, in
// logical pixels.
const approvalDetailHeight = 160

// approvalDetailInsets is the space around the detail's text. The right inset
// keeps the text clear of a scroll bar.
var approvalDetailInsets = Edges{Top: 1, Right: 8, Bottom: 1}

// approvalPresentation is a kind's icon, the request's accessible name and the
// detail's.
var approvalPresentation = map[ApprovalKind]struct {
	icon          lucide.Icon
	label, detail string
}{
	ApprovalCommand:    {lucide.Terminal, "Command approval", "Command"},
	ApprovalFileChange: {lucide.SquarePen, "File change approval", "File change"},
	ApprovalFileRead:   {lucide.Eye, "File read approval", "File to read"},
	ApprovalPermission: {lucide.Wrench, "Permission request", "Request"},
}

// defaultApprovalOptions are the answers a request offers when given none.
var defaultApprovalOptions = []ApprovalOption{
	{Value: ApprovalOptionDecline, Label: "Decline"},
	{Value: ApprovalOptionAlwaysAllow, Label: "Always allow this session"},
	{Value: ApprovalOptionApprove, Label: "Approve", Primary: true},
}

// AddApprovalRequest is NewApprovalRequest followed by AddTree.
func (ui *UI) AddApprovalRequest(id string, props ApprovalRequestProps) (*ApprovalRequest, error) {
	return addMounted[*ApprovalRequest](ui, idNewApprovalRequest(id, props))
}

// NewApprovalRequest is a card in an agent's timeline asking the user to allow
// something: the kind's icon beside the Detail, which wraps and scrolls beyond
// a bounded height and can be selected and copied, then the App and the
// Reason, and a status line reading "Waiting for approval" with the answers
// as compact buttons. A faint warning tint sets it apart from the tool calls
// around it.
//
// Choosing an answer, with the pointer, Enter or Space, makes the request busy,
// so it cannot be answered twice, and calls OnDecide. Once the agent has the
// answer, SetDecision settles the card: the buttons go and the status line
// reads the outcome, such as "Approved". If sending the answer fails,
// SetBusy(false) lets the user choose again. Use Into to reach its
// *ApprovalRequest:
//
//	var request *fluidui.ApprovalRequest
//	fluidui.NewApprovalRequest(fluidui.ApprovalRequestProps{
//		Kind: fluidui.ApprovalCommand, Detail: "rm -rf ./build", DetailLanguage: syntax.Shell,
//		Reason: "Clean the build folder before rebuilding",
//		OnDecide: func(value string) {
//			go func() {
//				err := agent.Respond(id, value)
//				view.Post(func() { // back on the UI thread
//					if err != nil {
//						request.SetBusy(false)
//						return
//					}
//					request.SetDecision(value, "")
//				})
//			}()
//		},
//	}).Into(&request)
func NewApprovalRequest(props ApprovalRequestProps) Element {
	return idNewApprovalRequest(placeholderID(), props)
}

// idNewApprovalRequest is NewApprovalRequest with the ID it is given.
func idNewApprovalRequest(id string, props ApprovalRequestProps) Element {
	kind := props.Kind
	if kind == "" {
		kind = ApprovalPermission
	}
	options := props.Options
	if options == nil {
		options = defaultApprovalOptions
	}
	presentation, known := approvalPresentation[kind]
	var err error
	switch {
	case id == "":
		err = fmt.Errorf("approval request requires an ID")
	case !known:
		err = fmt.Errorf("approval request %q: unknown kind %q", id, props.Kind)
	case !props.DetailLanguage.Valid():
		err = fmt.Errorf("unknown syntax language %q", props.DetailLanguage)
	case len(options) == 0:
		err = fmt.Errorf("approval request %q has no options", id)
	default:
		err = validApprovalOptions(id, options)
	}
	if err != nil {
		return failedElement(id, err)
	}
	a := &ApprovalRequest{ui: unmounted, kind: kind, label: presentation.label, onDecide: props.OnDecide,
		options: append([]ApprovalOption(nil), options...)}

	a.root = &Widget{ID: id, Kind: FlexKind,
		Flex: &FlexStyle{Direction: Column, Gap: 6, Width: Percent(100), NoShrink: true,
			Padding: Edges{Top: 7, Right: 10, Bottom: 8, Left: 10}},
		Accessibility: &AccessibilityOptions{Role: AccessibilityGroup, Label: &a.label}}
	a.root.component = &componentHooks{name: "approval request", paint: func(r *Renderer, _ *Widget, b Rect) { a.paint(r, b) }}

	icon := &Widget{ID: id + "::icon", Kind: CustomKind,
		Flex:          &FlexStyle{Width: Px(14), Height: Px(14), NoShrink: true, Margin: Edges{Top: approvalDetailInsets.Top + 2}},
		Accessibility: &AccessibilityOptions{Role: AccessibilityPresentation}}
	icon.Paint = func(r *Renderer, b Rect) {
		_ = r.DrawIcon(b, presentation.icon, IconOptions{Color: r.Theme.MutedForeground})
	}
	detailText := props.Detail
	if strings.TrimSpace(detailText) == "" {
		detailText = presentation.label
	}
	detailLabel := presentation.detail
	a.detail = &Widget{ID: id + "::detail", Kind: TextareaKind, Text: detailText, ReadOnly: true,
		Size: 12, FontFamily: MonospaceFont, Syntax: props.DetailLanguage,
		Flex: &FlexStyle{Grow: 1, Shrink: 1, Basis: Px(0), MinWidth: Px(0), Padding: approvalDetailInsets},
		// The card is the detail's frame; only keyboard focus is drawn around it.
		PaintFrame:    a.paintDetailFrame,
		Accessibility: &AccessibilityOptions{Label: &detailLabel}}
	a.detail.component = &componentHooks{measure: a.measureDetail}
	head := Element{Widget: &Widget{ID: id + "::head", Kind: FlexKind,
		Flex: &FlexStyle{Direction: Row, AlignItems: AlignStart, Gap: 8, Width: Percent(100), NoShrink: true}},
		Children: []Element{{Widget: icon}, {Widget: a.detail}}}

	// What follows the head lines up with the detail's text.
	meta := Element{Widget: &Widget{ID: id + "::meta", Kind: FlexKind,
		Flex: &FlexStyle{Direction: Column, Gap: 4, Width: Percent(100), NoShrink: true, Padding: Edges{Left: 22}}}}
	for _, line := range []struct{ name, text string }{{"app", props.App}, {"reason", props.Reason}} {
		if strings.TrimSpace(line.text) == "" {
			continue
		}
		meta.Children = append(meta.Children, Element{Widget: &Widget{ID: id + "::" + line.name, Kind: TextKind,
			Text: line.text, Size: 12, Tone: ToneMuted, Flex: &FlexStyle{Width: Percent(100), NoShrink: true}}})
	}

	a.statusIcon = &Widget{ID: id + "::status-icon", Kind: CustomKind,
		Flex: &FlexStyle{Width: Px(13), Height: Px(13), NoShrink: true}, Accessibility: &AccessibilityOptions{Role: AccessibilityPresentation}}
	a.statusIcon.Paint = func(r *Renderer, b Rect) { a.paintStatusIcon(r, b) }
	a.spinner = &Widget{ID: id + "::spinner", Kind: SpinnerKind,
		Flex: &FlexStyle{Width: Px(13), Height: Px(13), NoShrink: true}, Accessibility: &AccessibilityOptions{Role: AccessibilityPresentation}}
	a.statusText = &Widget{ID: id + "::status-text", Kind: TextKind, Size: 12, Weight: 500, Truncate: true,
		Flex: &FlexStyle{Shrink: 1, MinWidth: Px(0)}}
	a.dot = &Widget{ID: id + "::dot", Kind: TextKind, Text: "·", Size: 12, Tone: ToneMuted,
		Flex: &FlexStyle{NoShrink: true, Margin: Edges{Left: 2, Right: 2}}, Accessibility: &AccessibilityOptions{Role: AccessibilityPresentation}}
	status := Element{Widget: &Widget{ID: id + "::status", Kind: FlexKind,
		Flex: &FlexStyle{Direction: Row, Wrap: Wrap, AlignItems: AlignCenter, Gap: 6, RowGap: 4, Width: Percent(100), NoShrink: true,
			MinHeight: Px(24)}},
		Children: []Element{{Widget: a.statusIcon}, {Widget: a.spinner}, {Widget: a.statusText}, {Widget: a.dot}}}

	inline, more := approvalPlacement(a.options)
	for _, i := range inline {
		option := a.options[i]
		variant := Outline
		if option.Primary {
			variant = Default
		}
		button := compactButton(fmt.Sprintf("%s::option:%d", id, i), option.Label, variant)
		if option.Warning != "" {
			button.Icons = IconSlots{Leading: lucide.TriangleAlert}
			button.Tooltip = option.Warning
			button.Accessibility = &AccessibilityOptions{Description: option.Warning}
		}
		value := option.Value
		button.OnEvent = func(e Event) {
			if e.Type == Click {
				a.choose(value)
			}
		}
		a.buttons = append(a.buttons, button)
		status.Children = append(status.Children, Element{Widget: button})
	}
	if len(more) > 0 {
		menu := make([]SelectOption, 0, len(more))
		for _, i := range more {
			option := SelectOption{Value: a.options[i].Value, Label: a.options[i].Label}
			if a.options[i].Warning != "" {
				option.Icons = IconSlots{Leading: lucide.TriangleAlert}
			}
			menu = append(menu, option)
		}
		moreLabel := "More approval options"
		a.more = compactButton(id+"::more", "More", Ghost)
		a.more.Kind, a.more.Options = DropdownKind, menu
		a.more.Icons = IconSlots{Trailing: lucide.ChevronDown}
		a.more.Accessibility = &AccessibilityOptions{Label: &moreLabel}
		a.more.OnEvent = func(e Event) {
			if value, ok := e.Value.(string); ok && e.Type == Click {
				a.choose(value)
			}
		}
		status.Children = append(status.Children, Element{Widget: a.more})
	}
	meta.Children = append(meta.Children, status)
	a.refresh()
	tree := Element{Widget: a.root, Children: []Element{head, meta}}
	return mounted(tree, a, func(ui *UI) { a.ui = ui }, nil)
}

// compactButton is a 24px button with a 12px label, for actions inside a row.
// It is measured for a 13px label, the smallest a skin may draw it at.
func compactButton(id, label string, variant Variant) *Widget {
	w := &Widget{ID: id, Kind: ButtonKind, Text: label, Variant: variant, Size: 12, Weight: 500,
		Flex: &FlexStyle{Height: Px(24), NoShrink: true}}
	w.component = &componentHooks{measure: func(ui *UI, current *Widget, _, _ float64) (float64, float64) {
		width := componentTextMeasurer(ui, current, 13, 500)(current.Text)
		if current.Icons.any() {
			width += current.Icons.extraWidth(current.Text, 16, 8)
		}
		return width + 18, 24
	}}
	return w
}

func validApprovalOptions(id string, options []ApprovalOption) error {
	seen := map[string]bool{}
	primary := 0
	for i, option := range options {
		switch {
		case strings.TrimSpace(option.Value) == "":
			return fmt.Errorf("approval request %q: option %d has no value", id, i)
		case strings.TrimSpace(option.Label) == "":
			return fmt.Errorf("approval request %q: option %q has no label", id, option.Value)
		case seen[option.Value]:
			return fmt.Errorf("approval request %q: option %q is listed twice", id, option.Value)
		}
		seen[option.Value] = true
		if option.Primary {
			primary++
		}
	}
	if primary > 1 {
		return fmt.Errorf("approval request %q has %d primary options; at most one may be", id, primary)
	}
	return nil
}

// approvalRefusal reports whether an answer refuses the request.
func approvalRefusal(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case ApprovalOptionDecline, "deny", "reject", "cancel":
		return true
	}
	return false
}

// approvalPlacement splits options into buttons and the More menu, each in the
// order given. Two options are both buttons. Of more, the primary option and
// the refusals are buttons, or the first option if there are none of those.
func approvalPlacement(options []ApprovalOption) (inline, more []int) {
	for i, option := range options {
		if len(options) <= 2 || option.Primary || approvalRefusal(option.Value) {
			inline = append(inline, i)
		} else {
			more = append(more, i)
		}
	}
	if len(inline) == 0 {
		return []int{0}, more[1:]
	}
	return inline, more
}

// Root returns the request's card.
func (a *ApprovalRequest) Root() *Widget { return a.root }

// Kind returns what the request asks permission for.
func (a *ApprovalRequest) Kind() ApprovalKind { return a.kind }

// Busy reports whether an answer is on its way, so the buttons are disabled.
func (a *ApprovalRequest) Busy() bool { return a.busy }

// SetBusy disables the answers while one is on its way, and shows a spinner in
// place of the shield. A choice makes the request busy itself; SetBusy(false)
// lets the user choose again, after sending an answer failed.
func (a *ApprovalRequest) SetBusy(busy bool) {
	a.busy = busy
	a.refresh()
}

// Decision returns the value the request settled with, or "" while it waits.
func (a *ApprovalRequest) Decision() string { return a.decision }

// SetDecision settles the request with an answer: the buttons go, and the
// status line reads label beside a check, or beside a cross for a refusal (see
// ApprovalOption). An empty label reads "Approved", "Declined" or "Always
// allowed this session" for the default answers, and otherwise the chosen
// option's label. The request need not have been answered here: an answer
// given in a composer, or restored from history, settles it the same way.
// SetDecision("", "") returns it to waiting. Keyboard focus on a button that
// goes moves to the detail.
func (a *ApprovalRequest) SetDecision(value, label string) {
	value = strings.TrimSpace(value)
	focused := a.hasFocusedButton()
	a.decision, a.busy = value, false
	a.outcome = strings.TrimSpace(label)
	if value != "" && a.outcome == "" {
		a.outcome = a.defaultOutcome(value)
	}
	a.refresh()
	if !a.mounted() {
		return
	}
	if focused && value != "" {
		_ = a.ui.Focus(a.detail.ID)
	}
	if value != "" {
		a.ui.Announce(a.label + ": " + a.outcome)
	}
}

func (a *ApprovalRequest) defaultOutcome(value string) string {
	switch value {
	case ApprovalOptionApprove:
		return "Approved"
	case ApprovalOptionDecline:
		return "Declined"
	case ApprovalOptionAlwaysAllow:
		return "Always allowed this session"
	}
	for _, option := range a.options {
		if option.Value == value {
			return option.Label
		}
	}
	return value
}

func (a *ApprovalRequest) mounted() bool {
	return a.ui != unmounted && a.ui.byID[a.root.ID] == a.root
}

func (a *ApprovalRequest) hasFocusedButton() bool {
	if !a.mounted() {
		return false
	}
	for _, button := range a.buttons {
		if a.ui.focused == button.ID {
			return true
		}
	}
	return a.more != nil && a.ui.focused == a.more.ID
}

// choose answers the request once: it is busy until settled or released.
func (a *ApprovalRequest) choose(value string) {
	if a.busy || a.decision != "" {
		return
	}
	a.SetBusy(true)
	if a.onDecide != nil {
		a.onDecide(value)
	}
}

func (a *ApprovalRequest) refresh() {
	settled := a.decision != ""
	for _, button := range a.buttons {
		button.Hidden, button.Disabled = settled, a.busy
	}
	if a.more != nil {
		a.more.Hidden, a.more.Disabled = settled, a.busy
	}
	a.dot.Hidden = settled
	a.spinner.Hidden = settled || !a.busy
	a.statusIcon.Hidden = !a.spinner.Hidden
	switch {
	case !settled:
		a.statusText.Text, a.statusText.Tone = "Waiting for approval", ToneWarning
	case approvalRefusal(a.decision):
		a.statusText.Text, a.statusText.Tone = a.outcome, ToneDestructive
	default:
		a.statusText.Text, a.statusText.Tone = a.outcome, ToneMuted
	}
	a.root.Accessibility.Busy = a.busy
	a.root.Accessibility.Description = a.statusText.Text
}

// measureDetail makes the detail as tall as the lines it wraps to, up to
// approvalDetailHeight; beyond that it scrolls.
func (a *ApprovalRequest) measureDetail(ui *UI, w *Widget, width, _ float64) (float64, float64) {
	if !finite(width) || width <= 0 {
		width = 320
	}
	size, lineHeight := ui.editorTypography(w, ui.Viewport.W)
	lineHeight *= ui.TextScale()
	across := approvalDetailInsets.Left + approvalDetailInsets.Right
	r := &a.detailRows
	if r.text != w.Text || r.width != width || r.size != size || r.rows == 0 {
		lines := wrapMeasuredText(w.Text, max(1, width-across), componentTextMeasurer(ui, w, size, 400))
		*r = approvalRows{text: w.Text, width: width, size: size, rows: max(1, len(lines))}
	}
	height := float64(r.rows)*lineHeight + approvalDetailInsets.Top + approvalDetailInsets.Bottom
	return width, min(height, approvalDetailHeight)
}

// paint draws the card: a faint warning tint while it waits, settling to the
// plain card of the tool calls around it once answered.
func (a *ApprovalRequest) paint(r *Renderer, b Rect) {
	radius := r.Theme.Corner(RadiusMD)
	r.Fill(b, radius, r.Theme.Card)
	if a.decision != "" {
		r.Border(b, radius, 1, r.Theme.Border)
		return
	}
	warning := toneInk(ToneWarning, r.Theme)
	tint, edge := .05, .4
	if r.Theme.Dark {
		tint, edge = .07, .35
	}
	r.Fill(b, radius, alpha(warning, tint))
	r.Border(b, radius, 1, alpha(warning, edge))
}

func (a *ApprovalRequest) paintStatusIcon(r *Renderer, b Rect) {
	switch {
	case a.decision == "":
		_ = r.DrawIcon(b, lucide.Shield, IconOptions{Color: toneInk(ToneWarning, r.Theme)})
	case approvalRefusal(a.decision):
		_ = r.DrawIcon(b, lucide.X, IconOptions{Color: r.Theme.Destructive, StrokeWidth: 2.5})
	default:
		_ = r.DrawIcon(b, lucide.Check, IconOptions{Color: r.Theme.MutedForeground, StrokeWidth: 2.5})
	}
}

// paintDetailFrame draws no frame, only the keyboard focus ring.
func (a *ApprovalRequest) paintDetailFrame(r *Renderer, w *Widget, s ControlState) bool {
	if s.Focused && a.ui.focusVisible {
		r.Border(w.Bounds.Inset(-3), r.Theme.Corner(RadiusSM)+1, 2, alpha(r.Theme.Ring, .7))
	}
	return true
}
