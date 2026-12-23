package fluidui

import (
	"image"
	"reflect"
	"testing"
)

func TestComponentGroupCompositionRetainsState(t *testing.T) {
	ui := NewUI()
	selected := ""
	input := idInput("draft").Value("keep this draft")
	tabs := idNewTabs("tabs", TabsProps{Items: []TabItem{
		{Value: "account", Text: "Account", Children: []Element{input}},
		{Value: "security", Text: "Security", Children: []Element{idNewLabel("security-label", "Security")}},
	}, OnChange: func(value string) { selected = value }}).WithBounds(Rect{W: 400, H: 240})
	accordion := idNewAccordion("faq", AccordionProps{Collapsible: true, Items: []AccordionItem{
		{Value: "details", Title: "Details", Children: []Element{idInput("details-input").Value("also retained")}},
	}}).WithBounds(Rect{Y: 250, W: 400, H: 180})
	if err := ui.AddTree(tabs, accordion); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 500, H: 500}); err != nil {
		t.Fatal(err)
	}
	clickElement(t, ui, "tabs::tab:security")
	if selected != "security" || ui.visible(ui.byID["tabs::panel:account"]) || !ui.visible(ui.byID["tabs::panel:security"]) {
		t.Fatal("tab selection did not switch the retained panel")
	}
	clickElement(t, ui, "tabs::tab:account")
	if ui.byID["draft"] != input.Widget || input.Widget.Text != "keep this draft" {
		t.Fatal("switching tabs lost retained input state")
	}
	clickElement(t, ui, "faq::details::trigger")
	if ui.byID["faq::details::content"].Hidden {
		t.Fatal("accordion did not reveal real content children")
	}
	clickElement(t, ui, "faq::details::trigger")
	if !ui.byID["faq::details::content"].Hidden || ui.byID["details-input"].Text != "also retained" {
		t.Fatal("accordion collapse lost state or did not hide content")
	}
}

func TestRadioLabelsAndTypedSelection(t *testing.T) {
	ui := NewUI()
	selected := ""
	group := idNewRadioGroup("plan", RadioGroupProps{Options: []Choice{{Value: "free", Text: "Free"}, {Value: "pro", Text: "Pro"}},
		OnChange: func(value string) { selected = value }}).WithBounds(Rect{W: 240, H: 90})
	if err := ui.AddTree(group); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 500, H: 500}); err != nil {
		t.Fatal(err)
	}
	ui.PointerDown(490, 490)
	ui.PointerUp(490, 490)
	if selected != "" {
		t.Fatal("radio label intercepted an unrelated click")
	}
	clickElement(t, ui, "plan::pro::label")
	if value, ok := ui.GroupValue("plan"); !ok || value != "pro" || selected != "pro" {
		t.Fatalf("label did not select associated radio: %q %q", value, selected)
	}
}

func TestComponentPropsValidationAndOwnership(t *testing.T) {
	invalid := []Element{
		idNewRadioGroup("radio", RadioGroupProps{Options: []Choice{{Value: "a"}}, Value: "missing"}),
		idNewTabs("tabs", TabsProps{Items: []TabItem{{Value: "same"}, {Value: "same"}}}),
		idNewToggleGroup("toggle", ToggleGroupProps{Options: []Choice{{Value: "a"}, {Value: "b"}}, Values: []string{"a", "b"}}),
		idNewAccordion("accordion", AccordionProps{Items: []AccordionItem{{Title: "missing value"}}}),
		idNewPagination("pagination", PaginationProps{Pages: 2, Page: 3}),
		idSelect("select").Options([]SelectOption{{Value: "a", Label: "A"}}).Value("missing"),
	}
	for _, element := range invalid {
		ui := NewUI()
		if err := ui.AddTree(element); err == nil || len(ui.widgets) != 0 {
			t.Errorf("%q did not reject invalid props atomically: %v", element.Widget.ID, err)
		}
	}
	options := []SelectOption{{Value: "parent", Children: []SelectOption{{Value: "child", Label: "Child"}}}}
	menu := idNewDropdownMenu("menu", "Menu", DropdownMenuProps{Options: options})
	menu.Widget.Options[0].Children[0].Label = "Changed"
	if options[0].Children[0].Label != "Child" {
		t.Fatal("constructor retained caller-owned mutable menu data")
	}
	ui := NewUI()
	selectElement := idSelect("selection").Options([]SelectOption{{Value: "a", Label: "A"}}).Value("a")
	if err := ui.AddTree(selectElement); err != nil {
		t.Fatal(err)
	}
	if value, _ := ui.SelectValue("selection"); value != "a" {
		t.Fatalf("initial selected value was lost: %q", value)
	}
}

func TestElementTrialClonesChartData(t *testing.T) {
	selection := &ChartSelection{Index: 0, Series: 0, Label: "caller label"}
	options := &ChartOptions{Labels: []string{"Actual"}, Series: []ChartSeries{{Key: "one", Values: []float64{7}}}, Selection: selection}
	chart := Element{Widget: &Widget{ID: "chart", Kind: ChartKind, Chart: options}}
	ui := NewUI()
	if err := ui.AddTree(chart, idSlider("invalid").Range(2, 1)); err == nil {
		t.Fatal("invalid collection must fail")
	}
	if options.Selection != selection || selection.Label != "caller label" || len(ui.widgets) != 0 {
		t.Fatal("validation mutated caller chart selection")
	}
	clone := cloneElementWidget(chart.Widget)
	clone.Chart.Series[0].Values[0] = 99
	clone.Chart.Labels[0] = "changed"
	if options.Series[0].Values[0] != 7 || options.Labels[0] != "Actual" {
		t.Fatal("trial shares chart data slices")
	}
}

func TestComponentConstructorsUseRetainedGPUPath(t *testing.T) {
	bitmap, err := NewBitmap(image.NewNRGBA(image.Rect(0, 0, 4, 4)))
	if err != nil {
		t.Fatal(err)
	}
	elements := []Element{
		idButton("button", "Button"), idCheckbox("checkbox"), idSwitch("switch"),
		idToggle("toggle", "Toggle"), idInput("input"), idTextarea("textarea"),
		idSlider("slider"), idSelect("select").Options([]SelectOption{{Value: "a", Label: "A"}}),
		idNewDropdownMenu("menu", "Menu", DropdownMenuProps{Options: []SelectOption{{Value: "a", Label: "A"}}}),
		idNewContextMenu("context", ContextMenuProps{Options: []SelectOption{{Value: "a", Label: "A"}}}, idNewLabel("context-label", "Context")),
		idNewLabel("label", "Label"), idText("text", "Text"), idNewBadge("badge", "Badge", Secondary), idNewSeparator("separator"),
		idNewProgress("progress", .5), idNewSkeleton("skeleton"), idNewAlert("alert", "Alert", AlertProps{Description: "Description"}),
		idNewAvatar("avatar", AvatarProps{Fallback: "AA"}), idNewImage("image", ImageProps{Image: bitmap}), idNewKbd("kbd", "⌘K"), idNewSpinner("spinner"),
		idNewEmpty("empty", "Empty", EmptyProps{}), idNewItem("item", "Item", ItemProps{}), idNewCustom("custom", func(r *Renderer, b Rect) { r.Card(b) }),
		idCard("card", idNewLabel("card-label", "Retained")), idNewAspectRatio("ratio", 16.0/9), idScrollArea("scroll"),
		idDialog("dialog"), idPopover("popover"), idSheet("sheet"), idAlertDialog("alert-dialog"),
		idHoverCard("hover").Anchor("button"),
		idNewCalendar("calendar", CalendarProps{}), idNewDatePicker("date", DatePickerProps{}),
		idNewCarousel("carousel", CarouselProps{}, idFlexRow("slide")), idNewCommand("command", CommandProps{}),
		idNewCombobox("combobox", ComboboxProps{}), idNewInputOTP("otp", InputOTPProps{}), idNewResizable("resize", ResizableProps{}, idFlexRow("panel")),
		idNewCollapsible("collapsible", CollapsibleProps{}, idNewCollapsibleContent("collapsible-content", idNewLabel("collapsed-label", "Content"))),
		idNewButtonGroup("buttons", ButtonGroupOptions{}, idNewButtonGroupText("button-text", "Text"), idNewButtonGroupSeparator("button-separator", ButtonGroupSeparatorOptions{})),
		idNewInputGroup("inputs", idInput("group-input"), idNewInputGroupAddon("addon", InputGroupAddonOptions{},
			idNewInputGroupText("group-text", "Text"), idNewInputGroupButton("group-button", "Go", InputGroupButtonProps{}))),
		idNewRadioGroup("radios", RadioGroupProps{Options: []Choice{{Value: "one", Text: "One"}}}),
		idNewTabs("tabs", TabsProps{Items: []TabItem{{Value: "one", Text: "One", Children: []Element{idNewLabel("tab-content", "Panel")}}}}),
		idNewAccordion("accordion", AccordionProps{Items: []AccordionItem{{Value: "one", Title: "One"}}}),
		idNewToggleGroup("toggles", ToggleGroupProps{Options: []Choice{{Value: "one", Text: "One"}}}),
		idNewPagination("pagination", PaginationProps{Pages: 3}), idNewBreadcrumb("breadcrumb", BreadcrumbProps{Items: []BreadcrumbItem{{Value: "home", Text: "Home"}}}),
	}
	for _, theme := range []Theme{NeutralLight(), NeutralDark()} {
		ui := NewUI()
		// Constructors retain ownership, so build a fresh copied tree per UI.
		for i, element := range elements {
			element = cloneTestElement(element)
			element.WithBounds(Rect{X: float64(i%5) * 250, Y: float64(i/5) * 230, W: 240, H: 200})
			if err := ui.AddTree(element); err != nil {
				t.Fatalf("%s: %v", element.Widget.ID, err)
			}
		}
		gpu := &recordingGPU{width: 1280, height: 2600, scale: 1, opacity: 1}
		r, err := newGPURenderer(1280, 2600, 1, theme, gpu)
		if err != nil {
			t.Fatal(err)
		}
		ui.MeasureWidget = r.MeasureWidget
		if err := ui.Layout(Rect{W: 1280, H: 2600}); err != nil {
			t.Fatal(err)
		}
		ui.Draw(r)
		r.Close()
		if gpu.texts < 30 || gpu.fills < 20 || gpu.bitmaps == 0 {
			t.Fatalf("constructor gallery did not reach real retained GPU dispatch: texts=%d fills=%d bitmaps=%d", gpu.texts, gpu.fills, gpu.bitmaps)
		}
	}
}

func cloneTestElement(element Element) Element {
	element.Widget = cloneElementWidget(element.Widget)
	element.Children = append([]Element(nil), element.Children...)
	for i := range element.Children {
		element.Children[i] = cloneTestElement(element.Children[i])
	}
	return element
}

func TestToggleGroupCallbackAlwaysReturnsValues(t *testing.T) {
	for _, multiple := range []bool{false, true} {
		ui := NewUI()
		var selected []string
		group := idNewToggleGroup("group", ToggleGroupProps{Options: []Choice{{Value: "one", Text: "One"}, {Value: "two", Text: "Two"}},
			Multiple: multiple, OnChange: func(values []string) { selected = values }}).WithBounds(Rect{W: 200, H: 40})
		if err := ui.AddTree(group); err != nil {
			t.Fatal(err)
		}
		ui.activate(ui.byID["group::one"])
		ui.activate(ui.byID["group::two"])
		want := []string{"two"}
		if multiple {
			want = []string{"one", "two"}
		}
		if !reflect.DeepEqual(selected, want) {
			t.Fatalf("multiple=%v values=%v want=%v", multiple, selected, want)
		}
	}
}
