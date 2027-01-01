package fluidui

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// SearchFieldProps configure a search field: a query input with a status caption
// and previous/next actions. Enter moves to the next match, Shift+Enter to
// the previous one, Escape clears the query.
type SearchFieldProps struct {
	Placeholder        string
	OnChange           func(query string)
	OnNext, OnPrevious func()
}

// SearchField is a composed element; use Element to mount it and the methods
// to read and update it afterwards.
type SearchField struct {
	element       Element
	input, status *Widget
}

// NewSearchField returns the SearchField as an element. Use Into to reach its *SearchField.
func NewSearchField(p SearchFieldProps) Element {
	return idNewSearchField(placeholderID(), p)
}

// idNewSearchField is NewSearchField with the ID it is given.
func idNewSearchField(id string, p SearchFieldProps) Element {
	input := idInput(id + "::query").Placeholder(p.Placeholder).OnChange(p.OnChange).WithFlex(FlexStyle{Grow: 1, MinWidth: Px(60), Height: TextPx(28), NoShrink: false})
	input.Widget.OnKey = func(key Key, mods Modifiers) bool {
		switch key {
		case KeyEnter:
			if mods.Shift {
				if p.OnPrevious != nil {
					p.OnPrevious()
				}
			} else if p.OnNext != nil {
				p.OnNext()
			}
			return true
		}
		return false
	}
	status := caption(id+"::status", "").WithFlex(FlexStyle{Width: TextPx(64), Height: TextPx(18), NoShrink: true})
	previous := idNewButton(id+"::previous", "Previous match", ButtonProps{Variant: Ghost, OnClick: p.OnPrevious, Icons: IconSlots{Leading: lucide.ChevronUp}, IconOnly: true}).WithFlex(FlexStyle{Width: Px(26), Height: Px(26), NoShrink: true})
	next := idNewButton(id+"::next", "Next match", ButtonProps{Variant: Ghost, OnClick: p.OnNext, Icons: IconSlots{Leading: lucide.ChevronDown}, IconOnly: true}).WithFlex(FlexStyle{Width: Px(26), Height: Px(26), NoShrink: true})
	icon := idNewIcon(id+"::icon", lucide.Search, IconOptions{Color: ColorMutedForeground}).WithFlex(FlexStyle{Width: Px(18), Height: Px(18), NoShrink: true})
	e := idNewFlex(id, FlexStyle{AlignItems: AlignCenter, Gap: 6, Padding: Edges{Left: 8, Right: 4, Top: 4, Bottom: 4}, NoShrink: true}, icon, input, status, previous, next)
	f := &SearchField{element: e, input: input.Widget, status: status.Widget}
	return mounted(e, f, nil, nil)
}

// SetStatus shows a match count such as "3 of 12".
func (s *SearchField) SetStatus(text string) { s.status.Text = text }
func (s *SearchField) Query() string         { return s.input.Text }
func (s *SearchField) SetQuery(q string)     { s.input.Text = q }
func (s *SearchField) InputID() string       { return s.input.ID }
