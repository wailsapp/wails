package fluidui

import (
	"fmt"
	"math"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// ConversationActivityStatus describes the state of an activity or tool row. An empty
// status is treated as ActivityComplete.
type ConversationActivityStatus string

const (
	ConversationActivityRunning  ConversationActivityStatus = "running"
	ConversationActivityComplete ConversationActivityStatus = "complete"
	ConversationActivityFailed   ConversationActivityStatus = "failed"
)

// ConversationActivity is one optional activity or tool row attached to a
// message. Label is the primary line, Detail is secondary text. ID is optional;
// generated rows use "<message-id>::activity:<index>".
type ConversationActivity struct {
	ID, Label, Detail string
	Status            ConversationActivityStatus
}

// ConversationMessage is application-owned turn data. It is converted into
// retained NewMessage widgets when the conversation mounts or appends;
// the component never owns a transport, history, or execution model.
//
// Generated widget IDs are:
//   - the turn: Message.ID
//   - the native message: Message.ID + "::message"
//   - each activity row: ConversationActivity.ID, or
//     Message.ID + "::activity:<index>"
type ConversationMessage struct {
	ID                   string
	Role                 MessageRole
	Text, Author, Status string
	Initials             string
	Avatar               *Bitmap
	Bubble               BubbleProps
	Actions              []MessageAction
	Activities           []ConversationActivity
}

// ConversationOptions configure a vertical conversation history. It reuses the
// native MessageScroller for retained scrolling, follow behaviour, and anchoring.
// An empty Label uses "Conversation".
type ConversationOptions struct {
	ID, Parent    string
	Bounds        Rect
	Flex          *FlexStyle
	Gap           float64
	Padding       Edges
	Follow        bool
	TailThreshold float64
	Label         string
	Messages      []ConversationMessage
	OnChange      func(MessageScrollerState)
}

// Conversation is a mounted conversation. Its data remains application-owned;
// callers pass ConversationMessage values to Append and Prepend.
type Conversation struct {
	root     *Widget
	scroller *MessageScroller
}

// AddConversation adds a conversation to the UI, as NewConversation and AddTree do.
func (ui *UI) AddConversation(options ConversationOptions) (*Conversation, error) {
	return addMounted[*Conversation](ui, idNewConversation(options.ID, options))
}

// NewConversation is a message history: turns with their author, avatar, status and
// activity, which follows new messages unless the reader has scrolled away. All message
// data is checked before anything is built. Options.ID is replaced by id. Use Into to
// reach its *Conversation.
func NewConversation(options ConversationOptions) Element {
	return idNewConversation(placeholderID(), options)
}

// idNewConversation is NewConversation with the ID it is given.
func idNewConversation(id string, options ConversationOptions) Element {
	options.ID = id
	if strings.TrimSpace(id) == "" {
		return failedElement(id, fmt.Errorf("conversation requires an ID"))
	}
	if !finiteNumber(options.Gap) || options.Gap < 0 || !finiteNumber(options.TailThreshold) || options.TailThreshold < 0 {
		return failedElement(id, fmt.Errorf("conversation gap and tail threshold must be finite and nonnegative"))
	}
	messages := make([]Element, 0, len(options.Messages))
	for _, message := range options.Messages {
		element, err := conversationElement(cloneConversationMessage(message))
		if err != nil {
			return failedElement(id, err)
		}
		messages = append(messages, element)
	}
	label := strings.TrimSpace(options.Label)
	if label == "" {
		label = "Conversation"
	}
	c := &Conversation{}
	scroller := idNewMessageScroller(id, MessageScrollerOptions{
		Parent: options.Parent, Bounds: options.Bounds, Flex: options.Flex,
		Gap: options.Gap, Padding: options.Padding, Follow: options.Follow,
		TailThreshold: options.TailThreshold, Messages: messages, OnChange: options.OnChange,
	})
	if scroller.err != nil {
		return scroller
	}
	scroller.Into(&c.scroller)
	c.root = scroller.Widget
	c.root.Accessibility = &AccessibilityOptions{Role: AccessibilityGroup, Label: &label}
	return builtOn(scroller, c, nil, nil)
}

// Root returns the retained scroller root.
func (c *Conversation) Root() *Widget { return c.root }

func finiteNumber(value float64) bool { return !math.IsNaN(value) && !math.IsInf(value, 0) }

// State reports the native scroller's current history and follow state.
func (c *Conversation) State() MessageScrollerState { return c.scroller.State() }

// Append adds application messages at the end of the history.
func (c *Conversation) Append(messages ...ConversationMessage) error {
	elements, err := conversationElements(messages)
	if err != nil {
		return err
	}
	return c.scroller.Append(elements...)
}

// Prepend adds application messages at the start of the history.
func (c *Conversation) Prepend(messages ...ConversationMessage) error {
	elements, err := conversationElements(messages)
	if err != nil {
		return err
	}
	return c.scroller.Prepend(elements...)
}

// JumpToLatest enables following and moves to the newest message.
func (c *Conversation) JumpToLatest() { c.scroller.JumpToLatest() }

// SetFollow enables or disables automatic following of new messages.
func (c *Conversation) SetFollow(enabled bool) { c.scroller.SetFollow(enabled) }

// ScrollToMessage aligns a message turn with the top of the viewport.
func (c *Conversation) ScrollToMessage(messageID string) error {
	return c.scroller.ScrollToMessage(messageID)
}

func conversationElements(messages []ConversationMessage) ([]Element, error) {
	elements := make([]Element, 0, len(messages))
	for _, message := range messages {
		element, err := conversationElement(cloneConversationMessage(message))
		if err != nil {
			return nil, err
		}
		elements = append(elements, element)
	}
	return elements, nil
}

func cloneConversationMessage(message ConversationMessage) ConversationMessage {
	message.Actions = append([]MessageAction(nil), message.Actions...)
	message.Activities = append([]ConversationActivity(nil), message.Activities...)
	return message
}

func conversationElement(message ConversationMessage) (Element, error) {
	if strings.TrimSpace(message.ID) == "" {
		return Element{}, fmt.Errorf("conversation messages require an ID")
	}
	switch message.Role {
	case "", MessageAssistant, MessageUser, MessageSystem:
	default:
		return Element{}, fmt.Errorf("invalid message role %q", message.Role)
	}
	for _, action := range message.Actions {
		if strings.TrimSpace(action.Label) == "" {
			return Element{}, fmt.Errorf("message actions require a label")
		}
	}
	children := []Element{idNewMessage(message.ID+"::message", message.Text, MessageProps{
		Role: message.Role, Author: message.Author, Status: message.Status, Initials: message.Initials,
		Avatar: message.Avatar, Bubble: message.Bubble, Actions: message.Actions,
	})}
	for i, activity := range message.Activities {
		row, err := conversationActivityElement(message.ID, i, activity)
		if err != nil {
			return Element{}, err
		}
		children = append(children, row)
	}
	return idNewFlex(message.ID, FlexStyle{Direction: Column, Gap: 4, Width: Percent(100), NoShrink: true}, children...), nil
}

func conversationActivityElement(messageID string, index int, activity ConversationActivity) (Element, error) {
	label, detail := strings.TrimSpace(activity.Label), strings.TrimSpace(activity.Detail)
	if label == "" {
		label, detail = detail, ""
	}
	if label == "" {
		return Element{}, fmt.Errorf("activity rows require a label or detail")
	}
	status := activity.Status
	if status == "" {
		status = ConversationActivityComplete
	}
	switch status {
	case ConversationActivityRunning, ConversationActivityComplete, ConversationActivityFailed:
	default:
		return Element{}, fmt.Errorf("invalid activity status %q", status)
	}
	id := strings.TrimSpace(activity.ID)
	if id == "" {
		id = fmt.Sprintf("%s::activity:%d", messageID, index)
	}
	indicator := idNewCustom(id+"::status", func(r *Renderer, b Rect) {
		switch status {
		case ConversationActivityRunning:
			r.Fill(b.Inset(3), b.W/2, r.Theme.Primary)
		case ConversationActivityFailed:
			_ = r.DrawIcon(b.Inset(1), lucide.X, IconOptions{Color: r.Theme.Destructive})
		default:
			_ = r.DrawIcon(b.Inset(1), lucide.Check, IconOptions{Color: r.Theme.Primary})
		}
	}).WithFlex(FlexStyle{Width: Px(16), Height: Px(16), NoShrink: true})
	lines := []Element{idNewTypography(id+"::label", label, TypographyProps{Style: SmallText})}
	if detail != "" {
		lines = append(lines, idNewTypography(id+"::detail", detail, TypographyProps{Style: MutedText}))
	}
	row := idNewFlex(id, FlexStyle{Direction: Row, Gap: 8, AlignItems: AlignCenter, Width: Percent(100), NoShrink: true},
		indicator, idNewFlex(id+"::text", FlexStyle{Direction: Column, Gap: 1, Grow: 1, MinWidth: Px(0)}, lines...))
	name := fmt.Sprintf("Activity: %s, %s", label, status)
	row.Widget.Accessibility = &AccessibilityOptions{Role: AccessibilityGroup, Label: &name}
	row.Widget.Paint = func(r *Renderer, b Rect) {
		r.Fill(b, 6, r.Theme.Muted)
	}
	return row, nil
}

// ComposerProps configure a multiline message composer. Value is the initial
// draft. Disabled disables editing and submission; Busy keeps the draft editable
// but disables submission and marks the submit action busy.
//
// Enter submits, Shift+Enter inserts a newline, and OnKey can claim other keys
// before those defaults. OnSubmit receives the draft with surrounding
// whitespace removed and is not called for empty or unavailable composers.
// The component does not clear the draft or start any transport.
type ComposerProps struct {
	Value, Placeholder string
	Disabled, Busy     bool
	Label, Hint        string
	SubmitLabel        string
	BusyLabel          string
	OnChange, OnSubmit func(string)
	OnKey              func(Key, Modifiers) bool
}

// Composer is a retained multiline editor with a native submit button.
type Composer struct {
	element Element

	root, input, submit, hint *Widget
	props                     ComposerProps
	submitLabel, busyLabel    string
}

// NewComposer builds a composer. Generated IDs are "<id>::input", "<id>::submit"
// and "<id>::hint".
// Use Into to reach its *Composer.
func NewComposer(props ComposerProps) Element {
	return idNewComposer(placeholderID(), props)
}

// idNewComposer is NewComposer with the ID it is given.
func idNewComposer(id string, props ComposerProps) Element {
	placeholder := props.Placeholder
	if placeholder == "" {
		placeholder = "Write a message…"
	}
	hint := props.Hint
	if hint == "" {
		hint = "Enter to send · Shift+Enter for a new line"
	}
	submitLabel := strings.TrimSpace(props.SubmitLabel)
	if submitLabel == "" {
		submitLabel = "Send"
	}
	busyLabel := strings.TrimSpace(props.BusyLabel)
	if busyLabel == "" {
		busyLabel = "Sending…"
	}
	label := strings.TrimSpace(props.Label)
	if label == "" {
		label = "Message composer"
	}
	c := &Composer{props: props, submitLabel: submitLabel, busyLabel: busyLabel}
	c.input = idTextarea(id + "::input").Value(props.Value).Placeholder(placeholder).Disabled(props.Disabled).OnChange(func(value string) {
		c.refresh()
		if c.props.OnChange != nil {
			c.props.OnChange(value)
		}
	}).WithFlex(FlexStyle{Grow: 1, Height: TextPx(64), MinWidth: Px(0), NoShrink: true}).Widget
	c.input.OnKey = func(key Key, modifiers Modifiers) bool {
		if c.props.OnKey != nil && c.props.OnKey(key, modifiers) {
			return true
		}
		if key == KeyNumpadEnter || key == KeyEnter && !modifiers.Shift && !modifiers.Control && !modifiers.Alt && !modifiers.Meta {
			c.Submit()
			return true
		}
		return false
	}
	submitAccessibilityLabel := submitLabel + " message"
	c.submit = idButton(id+"::submit", submitLabel).Variant(Default).OnClick(func() {
		c.Submit()
	}).WithFlex(FlexStyle{Width: TextPx(88), Height: TextPx(32), NoShrink: true}).Widget
	c.submit.Accessibility = &AccessibilityOptions{Label: &submitAccessibilityLabel, Description: hint}
	c.hint = caption(id+"::hint", hint).Widget
	row := idNewFlex(id+"::row", FlexStyle{Direction: Row, Gap: 8, AlignItems: AlignEnd, NoShrink: true}, Element{Widget: c.input}, Element{Widget: c.submit})
	element := idNewFlex(id, FlexStyle{Direction: Column, Gap: 6, Padding: AllEdges(6), NoShrink: true},
		row, Element{Widget: c.hint})
	c.root = element.Widget
	c.root.Accessibility = &AccessibilityOptions{Role: AccessibilityGroup, Label: &label}
	c.root.PaintsPanel = true
	c.root.Paint = func(r *Renderer, b Rect) {
		r.Fill(b, 8, r.Theme.Card)
		r.Border(b, 8, 1, r.Theme.Border)
	}
	c.element = element
	c.refresh()
	return mounted(element, c, nil, nil)
}

// Value returns the current draft, including surrounding whitespace.
func (c *Composer) Value() string { return c.input.Text }

// SetValue replaces the draft without invoking OnChange.
func (c *Composer) SetValue(value string) {
	c.input.Text = value
	c.refresh()
}

// Busy reports whether submission is blocked by an in-flight operation.
func (c *Composer) Busy() bool { return c.props.Busy }

// SetBusy updates the busy state. A busy composer remains editable.
func (c *Composer) SetBusy(busy bool) {
	c.props.Busy = busy
	c.refresh()
}

// Disabled reports whether the composer is disabled.
func (c *Composer) Disabled() bool { return c.props.Disabled }

// SetDisabled enables or disables editing and submission.
func (c *Composer) SetDisabled(disabled bool) {
	c.props.Disabled = disabled
	c.refresh()
}

// Submit invokes OnSubmit when the composer is enabled, not busy, and contains
// non-whitespace text. It reports whether the callback was invoked.
func (c *Composer) Submit() bool {
	if c.props.Disabled || c.props.Busy {
		return false
	}
	text := strings.TrimSpace(c.input.Text)
	if text == "" {
		return false
	}
	if c.props.OnSubmit != nil {
		c.props.OnSubmit(text)
	}
	return true
}

// InputID returns the multiline editor's widget ID.
func (c *Composer) InputID() string { return c.input.ID }

// SubmitID returns the submit button's widget ID.
func (c *Composer) SubmitID() string { return c.submit.ID }

func (c *Composer) refresh() {
	c.input.Disabled = c.props.Disabled
	c.submit.Disabled = c.props.Disabled || c.props.Busy || strings.TrimSpace(c.input.Text) == ""
	c.submit.Text = c.submitLabel
	if c.props.Busy {
		c.submit.Text = c.busyLabel
	}
	if c.submit.Accessibility != nil {
		c.submit.Accessibility.Busy = c.props.Busy
	}
}
