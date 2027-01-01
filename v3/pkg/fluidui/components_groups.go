package fluidui

import (
	"fmt"
	"slices"
	"strconv"
)

// Choice describes one value in a retained selection group.
type Choice struct {
	Value, Text string
	Disabled    bool
	// Icons place Lucide icons beside the label where the component draws them
	// (toggle groups); other components ignore it.
	Icons IconSlots
}

type RadioGroupProps struct {
	Options  []Choice
	Value    string
	Disabled bool
	OnChange func(string)
}

// NewRadioGroup gives every option a radio control and a readable label. Group
// state and keyboard navigation use the existing radio interaction model.
func NewRadioGroup(props RadioGroupProps) Element {
	return idNewRadioGroup(placeholderID(), props)
}

// idNewRadioGroup is NewRadioGroup with the ID it is given.
func idNewRadioGroup(id string, props RadioGroupProps) Element {
	group := idFlexColumn(id).Gap(12)
	group.err = validateChoices(props.Options, nonemptyChoice(props.Value), false)
	group.Widget.Disabled = props.Disabled
	group.Widget.Accessibility = &AccessibilityOptions{Role: AccessibilityRadioGroup}
	for _, option := range props.Options {
		choiceID := id + "::" + option.Value
		radio := &Widget{ID: choiceID, Kind: RadioKind, Group: id, Choice: option.Value, Checked: option.Value == props.Value,
			Accessibility: &AccessibilityOptions{LabelledBy: []string{choiceID + "::label"}}, Disabled: option.Disabled, Bounds: Rect{W: 16, H: 16}, OnEvent: elementValue(Change, props.OnChange)}
		label := idNewLabel(choiceID+"::label", option.Text).Grow(1).Height(Px(22))
		label.Widget.component = &componentHooks{pointer: func(ui *UI, label *Widget, phase pointerPhase, x, y float64) bool {
			if !ui.worldBounds(label).Contains(x, y) || !ui.pointVisible(label, x, y) {
				return false
			}
			if phase == pointerDown && ui.available(radio) {
				ui.setFocus(radio, false)
				ui.pick(radio)
			}
			return true
		}}
		row := idFlexRow(choiceID+"::row", Element{Widget: radio}, label).Align(AlignCenter).Gap(8)
		row.Widget.Disabled = option.Disabled
		group = group.WithChildren(row)
	}
	return group
}

type TabItem struct {
	Value, Text string
	Disabled    bool
	// Icons place Lucide icons beside the tab label.
	Icons    IconSlots
	Children []Element
}

type TabsProps struct {
	Items          []TabItem
	Value          string
	Variant        Variant
	OnChange       func(string)
	Orientation    TabsOrientation
	ActivationMode TabsActivationMode
	// Toolbar sits in the tab strip after the tabs, as an IDE's tool windows have
	// theirs: buttons for what the tabs show.
	Toolbar []Element
}

// NewTabs retains every panel, so edits survive switching tabs. Empty Value
// selects the first enabled tab. Hidden panels leave layout and hit testing.
func NewTabs(props TabsProps) Element {
	return idNewTabs(placeholderID(), props)
}

// idNewTabs is NewTabs with the ID it is given.
func idNewTabs(id string, props TabsProps) Element {
	selected := props.Value
	if selected == "" {
		for _, item := range props.Items {
			if !item.Disabled {
				selected = item.Value
				break
			}
		}
	}
	root := idFlexColumn(id).Gap(8)
	root.Widget.Kind = TabsKind
	root.Widget.Tabs = &TabsOptions{Value: selected, Orientation: props.Orientation, ActivationMode: props.ActivationMode}
	root.Widget.OnEvent = elementValue(Change, props.OnChange)
	choices := make([]Choice, len(props.Items))
	for i, item := range props.Items {
		choices[i] = Choice{Value: item.Value, Text: item.Text, Disabled: item.Disabled}
	}
	root.err = validateChoices(choices, nonemptyChoice(props.Value), false)
	list := idFlexRow(id + "::list").Padding(3).Align(AlignCenter).AlignSelf(AlignStretch)
	list.Widget.Kind, list.Widget.Variant = TabsListKind, props.Variant
	if props.Orientation == TabsVertical {
		list.Widget.Flex.AlignItems = AlignStretch
		list.Widget.Flex.AlignSelf = AlignStart
	}
	for _, item := range props.Items {
		trigger := &Widget{ID: id + "::tab:" + item.Value, Kind: TabKind, Group: id, Choice: item.Value, Text: item.Text,
			Checked: item.Value == selected, Disabled: item.Disabled, Variant: props.Variant, Icons: item.Icons, Flex: &FlexStyle{Grow: 1}}
		panel := idFlexColumn(id+"::panel:"+item.Value, item.Children...).Gap(8)
		panel.Widget.Kind, panel.Widget.Choice = TabsContentKind, item.Value
		list = list.WithChildren(Element{Widget: trigger})
		root = root.WithChildren(panel)
	}
	if len(props.Toolbar) > 0 {
		toolbar := idFlexRow(id+"::toolbar", props.Toolbar...).Gap(2).Align(AlignCenter)
		toolbar.Widget.Flex.NoShrink = true
		toolbar.Widget.Flex.Margin.Left = 8
		list = list.WithChildren(toolbar)
	}
	root.Children = append([]Element{list}, root.Children...)
	return root
}

type AccordionItem struct {
	Value, Title, Description string
	Disabled                  bool
	// Icons place Lucide icons beside the title; the disclosure chevron keeps its own slot.
	Icons    IconSlots
	Children []Element
}

type AccordionProps struct {
	Items                 []AccordionItem
	Values                []string
	Multiple, Collapsible bool
	OnChange              func([]string)
}

// NewAccordion composes real content children below each trigger. Closed
// content stays retained but consumes no layout space.
func NewAccordion(props AccordionProps) Element {
	return idNewAccordion(placeholderID(), props)
}

// idNewAccordion is NewAccordion with the ID it is given.
func idNewAccordion(id string, props AccordionProps) Element {
	root := idFlexColumn(id)
	choices := make([]Choice, len(props.Items))
	for i, item := range props.Items {
		choices[i] = Choice{Value: item.Value, Text: item.Title, Disabled: item.Disabled}
	}
	root.err = validateChoices(choices, props.Values, props.Multiple)
	var triggers, contents []*Widget
	sync := func() []string {
		var values []string
		for i, trigger := range triggers {
			contents[i].Hidden = !trigger.Checked
			if trigger.Checked {
				values = append(values, trigger.Choice)
			}
		}
		return values
	}
	for _, item := range props.Items {
		itemID := id + "::" + item.Value
		trigger := &Widget{ID: itemID + "::trigger", Kind: AccordionKind, Text: item.Title, Group: id, Choice: item.Value,
			Checked: slices.Contains(props.Values, item.Value), Multiple: props.Multiple, Collapsible: props.Collapsible,
			Disabled: item.Disabled, Icons: item.Icons, Flex: &FlexStyle{Height: Px(52), NoShrink: true}}
		trigger.OnEvent = func(event Event) {
			if event.Type == Change {
				values := sync()
				if props.OnChange != nil {
					props.OnChange(values)
				}
			}
		}
		content := idNewFlex(itemID+"::content", FlexStyle{Direction: Column, Gap: 8, Padding: Edges{Bottom: 16}})
		if item.Description != "" {
			content = content.WithChildren(idText(itemID+"::description", item.Description))
		}
		content = content.WithChildren(item.Children...)
		content.Widget.Hidden = !trigger.Checked
		triggers, contents = append(triggers, trigger), append(contents, content.Widget)
		root = root.WithChildren(idFlexColumn(itemID, Element{Widget: trigger}, content,
			idNewSeparator(itemID+"::separator").Height(Px(1))))
	}
	root.Widget.component = &componentHooks{beforeLayout: func(_ *UI, w *Widget) {
		// Items stack top to bottom. A caller's WithFlex replaces the style
		// wholesale, so restore the axis rather than lay items out in a row.
		if w.Flex != nil {
			w.Flex.Direction = Column
		}
		sync()
	}}
	return root
}

type ToggleGroupProps struct {
	Options            []Choice
	Values             []string
	Multiple, Disabled bool
	Variant            Variant
	// Spaced separates the segments with a gap, each fully rounded. By default
	// segments are attached and only the outer ends of the group are rounded.
	Spaced   bool
	OnChange func([]string)
}

func NewToggleGroup(props ToggleGroupProps) Element {
	return idNewToggleGroup(placeholderID(), props)
}

// idNewToggleGroup is NewToggleGroup with the ID it is given.
func idNewToggleGroup(id string, props ToggleGroupProps) Element {
	group := idFlexRow(id)
	if props.Spaced {
		group = group.Gap(4)
	}
	group.err = validateChoices(props.Options, props.Values, props.Multiple)
	group.Widget.Disabled = props.Disabled
	var members []*Widget
	for _, option := range props.Options {
		w := &Widget{ID: id + "::" + option.Value, Kind: ToggleGroupKind, Group: id, Choice: option.Value, Text: option.Text,
			Checked: slices.Contains(props.Values, option.Value), Multiple: props.Multiple, Disabled: option.Disabled, Variant: props.Variant, Icons: option.Icons}
		w.OnEvent = func(event Event) {
			if event.Type == Change && props.OnChange != nil {
				var values []string
				for _, member := range members {
					if member.Checked {
						values = append(values, member.Choice)
					}
				}
				props.OnChange(values)
			}
		}
		members = append(members, w)
		group = group.WithChildren(Element{Widget: w})
	}
	return group
}

// PaginationProps uses one-based page numbers; zero Page selects page one.
type PaginationProps struct {
	Pages, Page int
	OnChange    func(int)
}

func NewPagination(props PaginationProps) Element {
	return idNewPagination(placeholderID(), props)
}

// idNewPagination is NewPagination with the ID it is given.
func idNewPagination(id string, props PaginationProps) Element {
	root := idFlexRow(id).Gap(4)
	page := props.Page
	if page == 0 {
		page = 1
	}
	if props.Pages < 0 || page < 1 || props.Pages > 0 && page > props.Pages {
		root.err = fmt.Errorf("pagination requires nonnegative Pages and a Page within the range")
		return root
	}
	root.Widget.pages = props.Pages
	long := props.Pages > paginationSlots
	children := make([]Element, 0, max(props.Pages, 0)+2)
	for index := 1; index <= props.Pages; index++ {
		if long && index == props.Pages {
			children = append(children, paginationGap(id+"::gap-end"))
		}
		value := strconv.Itoa(index)
		w := &Widget{ID: id + "::" + value, Kind: PaginationKind, Group: id, Choice: value, Text: value, Checked: page == index,
			Flex: &FlexStyle{Width: Px(36), Height: Px(36)}}
		w.OnEvent = elementValue(Change, func(value string) {
			if props.OnChange != nil {
				selected, _ := strconv.Atoi(value)
				props.OnChange(selected)
			}
		})
		children = append(children, Element{Widget: w})
		if long && index == 1 {
			children = append(children, paginationGap(id+"::gap-start"))
		}
	}
	return root.WithChildren(children...)
}

type BreadcrumbItem struct {
	Value, Text string
	Current     bool
}

type BreadcrumbProps struct {
	Items      []BreadcrumbItem
	OnNavigate func(string)
}

func NewBreadcrumb(props BreadcrumbProps) Element {
	return idNewBreadcrumb(placeholderID(), props)
}

// idNewBreadcrumb is NewBreadcrumb with the ID it is given.
func idNewBreadcrumb(id string, props BreadcrumbProps) Element {
	root := idFlexRow(id).Gap(10).Align(AlignCenter)
	choices := make([]Choice, len(props.Items))
	var selected []string
	for i, item := range props.Items {
		choices[i] = Choice{Value: item.Value, Text: item.Text}
		if item.Current {
			selected = append(selected, item.Value)
		}
	}
	root.err = validateChoices(choices, selected, false)
	for i, item := range props.Items {
		if i > 0 {
			root = root.WithChildren(idText(id+"::separator:"+strconv.Itoa(i), "›"))
		}
		w := &Widget{ID: id + "::" + item.Value, Kind: BreadcrumbKind, Text: item.Text, Choice: item.Value, Checked: item.Current}
		w.OnEvent = elementAction(Click, func() {
			if props.OnNavigate != nil {
				props.OnNavigate(item.Value)
			}
		})
		root = root.WithChildren(Element{Widget: w})
	}
	return root
}

func nonemptyChoice(value string) []string {
	if value == "" {
		return nil
	}
	return []string{value}
}

func validateChoices(options []Choice, selected []string, multiple bool) error {
	seen := make(map[string]bool, len(options))
	for _, option := range options {
		if option.Value == "" || seen[option.Value] {
			return fmt.Errorf("choice values must be nonempty and unique: %q", option.Value)
		}
		seen[option.Value] = true
	}
	if !multiple && len(selected) > 1 {
		return fmt.Errorf("single selection accepts at most one value")
	}
	chosen := make(map[string]bool, len(selected))
	for _, value := range selected {
		if !seen[value] || chosen[value] {
			return fmt.Errorf("selected value %q is unknown or repeated", value)
		}
		chosen[value] = true
	}
	return nil
}
