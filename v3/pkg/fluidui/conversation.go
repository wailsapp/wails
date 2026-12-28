package fluidui

import (
	"fmt"
	"image/color"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/paintcolor"
)

type BubbleVariant string

const (
	BubblePrimary     BubbleVariant = ""
	BubbleSecondary   BubbleVariant = "secondary"
	BubbleMuted       BubbleVariant = "muted"
	BubbleTinted      BubbleVariant = "tinted"
	BubbleOutline     BubbleVariant = "outline"
	BubbleGhost       BubbleVariant = "ghost"
	BubbleDestructive BubbleVariant = "destructive"
)

type BubbleReaction struct {
	Label    string
	Count    int
	Selected bool
	OnChange func(bool)
}
type BubbleProps struct {
	Variant   BubbleVariant
	End       bool
	Reactions []BubbleReaction
}

func bubbleColors(theme Theme, variant BubbleVariant) (color.Color, color.NRGBA) {
	switch variant {
	case BubbleSecondary:
		return theme.Secondary, theme.SecondaryForeground
	case BubbleMuted:
		return alpha(theme.Muted, .6), theme.MutedForeground
	case BubbleTinted:
		return alpha(theme.Primary, .12), theme.Foreground
	case BubbleOutline, BubbleGhost:
		return color.NRGBA{}, theme.Foreground
	case BubbleDestructive:
		return theme.Destructive, theme.DestructiveForeground
	default:
		return theme.Primary, theme.PrimaryForeground
	}
}

func NewBubble(text string, props BubbleProps, children ...Element) Element {
	return idNewBubble(placeholderID(), text, props, children...)
}

// idNewBubble is NewBubble with the ID it is given.
func idNewBubble(id, text string, props BubbleProps, children ...Element) Element {
	var validation error
	switch props.Variant {
	case BubblePrimary, BubbleSecondary, BubbleMuted, BubbleTinted, BubbleOutline, BubbleGhost, BubbleDestructive:
	default:
		validation = fmt.Errorf("invalid bubble variant %q", props.Variant)
	}
	style := FlexStyle{Direction: Column, Gap: 8, Padding: AllEdges(12), NoShrink: true, MaxWidth: Percent(80), AlignSelf: AlignStart}
	if props.End {
		style.AlignSelf = AlignEnd
	}
	if props.Variant == BubbleGhost {
		style.Width, style.MaxWidth = Percent(100), Length{}
		style.Padding = Edges{}
	}
	root := &Widget{ID: id, Kind: FlexKind, Flex: &style}
	root.component = &componentHooks{paint: func(r *Renderer, _ *Widget, b Rect) {
		bg, _ := bubbleColors(r.Theme, props.Variant)
		if paintcolor.Alpha(bg) > 0 {
			r.Fill(b, r.Theme.Corner(RadiusXL), bg)
		}
		if props.Variant == BubbleOutline {
			r.Border(b, r.Theme.Corner(RadiusXL), 1, r.Theme.Border)
		}
	}}
	parts := []Element{}
	if text != "" {
		body := newTypography(id+"::text", text, TypographyProps{}, markdownBodySize, markdownBodyLine, 400)
		paint := body.Widget.component.paint
		body.Widget.component.paint = func(r *Renderer, w *Widget, b Rect) {
			_, fg := bubbleColors(r.Theme, props.Variant)
			theme := r.Theme
			r.Theme.Foreground = fg
			defer func() { r.Theme = theme }()
			paint(r, w, b)
		}
		parts = append(parts, body)
	}
	parts = append(parts, children...)
	if len(props.Reactions) > 0 {
		reactions := Element{Widget: &Widget{ID: id + "::reactions", Kind: FlexKind, Flex: &FlexStyle{Direction: Row, Wrap: Wrap, Gap: 4, NoShrink: true}}}
		for i, reaction := range props.Reactions {
			if strings.TrimSpace(reaction.Label) == "" || reaction.Count < 0 {
				validation = fmt.Errorf("reactions require a label and nonnegative count")
			}
			count := reaction.Count
			label := reactionText(reaction.Label, count)
			w := &Widget{ID: fmt.Sprintf("%s::reaction:%d", id, i), Kind: ToggleKind, Text: label, Checked: reaction.Selected, Variant: Outline, Flex: &FlexStyle{Height: Px(28), NoShrink: true}}
			w.OnEvent = func(e Event) {
				if e.Type == Change {
					checked := e.Value.(bool)
					if checked {
						count++
					} else {
						count = max(0, count-1)
					}
					w.Text = reactionText(reaction.Label, count)
					if reaction.OnChange != nil {
						reaction.OnChange(checked)
					}
				}
			}
			// A reaction has its own neutral surface, because the primary bubble
			// can invert the surrounding foreground/background relationship.
			surface := idFlexRow(w.ID+"::surface", Element{Widget: w}).Height(Px(28)).NoShrink()
			surface.Widget.Paint = func(r *Renderer, b Rect) { r.Fill(b, r.Theme.Corner(RadiusMD), r.Theme.Background) }
			reactions.Children = append(reactions.Children, surface)
		}
		parts = append(parts, reactions)
	}
	return Element{Widget: root, Children: parts, err: validation}
}

func reactionText(label string, count int) string {
	if count > 0 {
		return fmt.Sprintf("%s %d", label, count)
	}
	return label
}

type MessageRole string

const (
	MessageAssistant MessageRole = "assistant"
	MessageUser      MessageRole = "user"
	MessageSystem    MessageRole = "system"
)

type MessageProps struct {
	Role                     MessageRole
	Author, Status, Initials string
	Avatar                   *Bitmap
	Bubble                   BubbleProps
	Actions                  []MessageAction
}
type MessageAction struct {
	Label   string
	OnClick func()
}

func NewMessage(text string, props MessageProps, children ...Element) Element {
	return idNewMessage(placeholderID(), text, props, children...)
}

// idNewMessage is NewMessage with the ID it is given.
func idNewMessage(id, text string, props MessageProps, children ...Element) Element {
	var validation error
	switch props.Role {
	case "", MessageAssistant, MessageUser, MessageSystem:
	default:
		validation = fmt.Errorf("invalid message role %q", props.Role)
	}
	for _, action := range props.Actions {
		if strings.TrimSpace(action.Label) == "" {
			validation = fmt.Errorf("message actions require a label")
		}
	}
	end := props.Role == MessageUser
	row := FlexStyle{Direction: Row, Gap: 12, AlignItems: AlignEnd, NoShrink: true}
	if end {
		row.Direction = RowReverse
	}
	parts := []Element{}
	if props.Initials != "" || props.Avatar != nil {
		parts = append(parts, Element{Widget: &Widget{ID: id + "::avatar", Kind: AvatarKind, Text: props.Initials, Image: props.Avatar, Flex: &FlexStyle{Width: Px(32), Height: Px(32), NoShrink: true}}})
	}
	content := Element{Widget: &Widget{ID: id + "::content", Kind: FlexKind, Flex: &FlexStyle{Direction: Column, Gap: 6, Grow: 1, MinWidth: Px(0)}}}
	if props.Author != "" {
		content.Children = append(content.Children, idNewTypography(id+"::author", props.Author, TypographyProps{Style: SmallText}))
	}
	bubble := props.Bubble
	bubble.End = end
	if bubble.Variant == BubblePrimary && !end {
		bubble.Variant = BubbleSecondary
	}
	content.Children = append(content.Children, idNewBubble(id+"::bubble", text, bubble, children...))
	if props.Status != "" {
		content.Children = append(content.Children, idNewTypography(id+"::status", props.Status, TypographyProps{Style: MutedText}))
	}
	if len(props.Actions) > 0 {
		actions := Element{Widget: &Widget{ID: id + "::actions", Kind: FlexKind, Flex: &FlexStyle{Direction: Row, Wrap: Wrap, Gap: 4, NoShrink: true}}}
		for i, action := range props.Actions {
			w := &Widget{ID: fmt.Sprintf("%s::action:%d", id, i), Kind: ButtonKind, Text: action.Label, Variant: Ghost, Flex: &FlexStyle{Height: Px(28), NoShrink: true}}
			w.OnEvent = func(e Event) {
				if e.Type == Click && action.OnClick != nil {
					action.OnClick()
				}
			}
			actions.Children = append(actions.Children, Element{Widget: w})
		}
		content.Children = append(content.Children, actions)
	}
	parts = append(parts, content)
	return Element{Widget: &Widget{ID: id, Kind: FlexKind, Flex: &row}, Children: parts, err: validation}
}

type MarkerProps struct {
	Description string
	Unread      bool
}

func NewMarker(text string, props MarkerProps) Element {
	return idNewMarker(placeholderID(), text, props)
}

// idNewMarker is NewMarker with the ID it is given.
func idNewMarker(id, text string, props MarkerProps) Element {
	root := &Widget{ID: id, Kind: FlexKind, Flex: &FlexStyle{Direction: Column, Gap: 4, Padding: Edges{Top: 12, Bottom: 12}, NoShrink: true, AlignItems: AlignCenter}}
	root.component = &componentHooks{paint: func(r *Renderer, _ *Widget, b Rect) {
		c := r.Theme.Border
		if props.Unread {
			c = r.Theme.Primary
		}
		width, _ := r.Measure(text, 12, 500)
		gap := width/2 + 16
		r.Fill(Rect{b.X, b.Y + 20, max(0, b.W/2-gap), 1}, 0, c)
		r.Fill(Rect{b.X + b.W/2 + gap, b.Y + 20, max(0, b.W/2-gap), 1}, 0, c)
	}}
	// A marker is quiet unless it marks where unread messages start.
	tone := ToneMuted
	if props.Unread {
		tone = ""
	}
	parts := []Element{{Widget: &Widget{ID: id + "::label", Kind: TextKind, Text: text, Size: 12, Weight: 500, Tone: tone, Flex: &FlexStyle{NoShrink: true}}}}
	if props.Description != "" {
		parts = append(parts, idNewTypography(id+"::description", props.Description, TypographyProps{Style: MutedText}))
	}
	return Element{Widget: root, Children: parts}
}

type AttachmentStatus string

const (
	AttachmentReady      AttachmentStatus = "idle"
	AttachmentUploading  AttachmentStatus = "uploading"
	AttachmentProcessing AttachmentStatus = "processing"
	AttachmentError      AttachmentStatus = "error"
	AttachmentDone       AttachmentStatus = "done"
)

type AttachmentProps struct {
	Description      string
	Image            *Bitmap
	Status           AttachmentStatus
	Progress         float64
	Vertical         bool
	OnOpen, OnRemove func()
}
type attachmentState struct {
	status   AttachmentStatus
	progress float64
}

func NewAttachment(name string, props AttachmentProps) Element {
	return idNewAttachment(placeholderID(), name, props)
}

// idNewAttachment is NewAttachment with the ID it is given.
func idNewAttachment(id, name string, props AttachmentProps) Element {
	status, validation := validateAttachmentState(props.Status, props.Progress)
	if strings.TrimSpace(name) == "" {
		validation = fmt.Errorf("attachment requires a name")
	}
	state := &attachmentState{status: status, progress: props.Progress}
	row := FlexStyle{Direction: Row, Gap: 12, Padding: AllEdges(12), AlignItems: AlignCenter, NoShrink: true}
	if props.Vertical {
		row.Direction = Column
		row.AlignItems = AlignStretch
	}
	root := &Widget{ID: id, Kind: FlexKind, Flex: &row, surface: cardSurface}
	root.component = &componentHooks{state: state, paint: func(r *Renderer, _ *Widget, b Rect) {
		r.Fill(b, r.Theme.Corner(RadiusLG), r.Theme.Card)
		border := r.Theme.Border
		if state.status == AttachmentError {
			border = r.Theme.Destructive
		}
		r.Border(b, r.Theme.Corner(RadiusLG), 1, border)
		if state.status == AttachmentUploading {
			r.Progress(Rect{b.X + 12, b.Y + b.H - 5, max(0, b.W-24), 2}, state.progress)
		}
	}}
	media := &Widget{ID: id + "::media", Kind: AvatarKind, Text: "FILE", Image: props.Image, ImageFit: ImageContain, Flex: &FlexStyle{Width: Px(40), Height: Px(40), NoShrink: true}}
	if props.Vertical && props.Image != nil {
		media.Kind = ImageKind
		media.Flex.Width = Percent(100)
		media.Flex.Height = Px(140)
	}
	content := Element{Widget: &Widget{ID: id + "::content", Kind: FlexKind, Flex: &FlexStyle{Direction: Column, Gap: 4, Grow: 1, MinWidth: Px(0)}}, Children: []Element{
		idNewTypography(id+"::name", name, TypographyProps{Style: SmallText}), idNewTypography(id+"::description", props.Description, TypographyProps{Style: MutedText}),
		idNewTypography(id+"::status", attachmentStatusText(status, props.Progress), TypographyProps{Style: MutedText}),
	}}
	parts := []Element{{Widget: media}, content}
	for i, action := range []struct {
		label string
		click func()
	}{{"Open", props.OnOpen}, {"Remove", props.OnRemove}} {
		if action.click == nil {
			continue
		}
		w := &Widget{ID: fmt.Sprintf("%s::action:%d", id, i), Kind: ButtonKind, Text: action.label, Variant: Ghost, Flex: &FlexStyle{Height: Px(32), NoShrink: true}}
		w.OnEvent = func(e Event) {
			if e.Type == Click {
				action.click()
			}
		}
		parts = append(parts, Element{Widget: w})
	}
	return Element{Widget: root, Children: parts, err: validation}
}

func (ui *UI) SetAttachmentState(id string, status AttachmentStatus, progress float64, description string) error {
	w := ui.byID[id]
	if w == nil || w.component == nil {
		return fmt.Errorf("unknown attachment %q", id)
	}
	s, ok := w.component.state.(*attachmentState)
	if !ok {
		return fmt.Errorf("widget %q is not an attachment", id)
	}
	status, err := validateAttachmentState(status, progress)
	if err != nil {
		return err
	}
	s.status, s.progress = status, progress
	if label := ui.byID[id+"::description"]; label != nil {
		label.Text = description
	}
	if label := ui.byID[id+"::status"]; label != nil {
		label.Text = attachmentStatusText(status, progress)
	}
	return nil
}

func validateAttachmentState(status AttachmentStatus, progress float64) (AttachmentStatus, error) {
	if status == "" {
		status = AttachmentReady
	}
	switch status {
	case AttachmentReady, AttachmentUploading, AttachmentProcessing, AttachmentError, AttachmentDone:
	default:
		return status, fmt.Errorf("invalid attachment status %q", status)
	}
	if !finite(progress) || progress < 0 || progress > 1 {
		return status, fmt.Errorf("attachment progress must be between zero and one")
	}
	return status, nil
}

func attachmentStatusText(status AttachmentStatus, progress float64) string {
	switch status {
	case AttachmentUploading:
		return fmt.Sprintf("Uploading %.0f%%", progress*100)
	case AttachmentProcessing:
		return "Processing"
	case AttachmentError:
		return "Failed"
	case AttachmentDone:
		return "Complete"
	default:
		return "Ready"
	}
}
