package fluidui

import (
	"testing"
	"time"
)

type recordingSkin struct {
	DefaultSkin
	kinds                   []Kind
	frames                  int
	chrome                  *DockChrome
	claim                   bool
	menuSurfaces, menuItems int
	surfaces                map[SurfaceKind]int
	parts                   map[PartKind]int
}

func (s *recordingSkin) PaintControl(_ *Renderer, w *Widget, _ ControlState) bool {
	s.kinds = append(s.kinds, w.Kind)
	return s.claim && w.Kind != InputKind // inputs keep native text; the skin paints their frame
}
func (s *recordingSkin) PaintFrame(*Renderer, *Widget, ControlState) bool { s.frames++; return true }
func (s *recordingSkin) DockChrome() *DockChrome                          { return s.chrome }

func drawSkinned(t *testing.T, ui *UI, root Element) {
	t.Helper()
	if err := ui.AddTree(root); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 300, H: 200}); err != nil {
		t.Fatal(err)
	}
	r, err := newTestRenderer(300, 200, 1, NeutralLight())
	if err != nil {
		t.Skip(err)
	}
	defer r.Close()
	ui.DrawPrepared(r)
}

func TestSkinPaintsControlsUnlessWidgetOverrides(t *testing.T) {
	skin := &recordingSkin{claim: true}
	ui := NewUI()
	ui.SetSkin(skin)
	own := idSwitch("own")
	ownCalls := 0
	own.Widget.PaintControl = func(*Renderer, *Widget, ControlState) bool { ownCalls++; return true }
	drawSkinned(t, ui, idFlexColumn("root",
		idButton("b", "Go"), idCheckbox("c"), own, idInput("i")))
	seen := map[Kind]bool{}
	for _, k := range skin.kinds {
		seen[k] = true
	}
	for _, k := range []Kind{ButtonKind, CheckboxKind, InputKind} {
		if !seen[k] {
			t.Errorf("skin did not paint kind %v", k)
		}
	}
	if ownCalls == 0 || seen[SwitchKind] {
		t.Fatalf("widget PaintControl must win over the skin: own=%d skinnedSwitch=%v", ownCalls, seen[SwitchKind])
	}
	if skin.frames == 0 {
		t.Fatal("skin did not paint the input frame")
	}
}

func TestSkinReturningFalseFallsBackToBuiltIn(t *testing.T) {
	skin := &recordingSkin{}
	ui := NewUI()
	ui.SetSkin(skin)
	drawSkinned(t, ui, idFlexRow("root", idButton("b", "Go")))
	if len(skin.kinds) == 0 {
		t.Fatal("skin was not consulted")
	}
	ui.SetSkin(nil)
	if ui.Skin() != nil {
		t.Fatal("nil skin must restore the built-in look")
	}
}

func TestCompositeFieldsUseSkinFrameAndRetainContent(t *testing.T) {
	t.Run("date picker", func(t *testing.T) {
		view, picker := datePickerFixture(t, nil)
		painter := &recordingSkin{}
		view.SetSkin(painter)
		r, gpu := componentRenderer(t, NeutralLight())
		view.drawDatePicker(r, picker, State{})
		if painter.frames != 1 || len(gpu.labels) != 1 || gpu.labels[0].text != datePickerLabel(picker) {
			t.Fatalf("date field did not preserve label through skin frame: frames=%d labels=%+v", painter.frames, gpu.labels)
		}
	})
	t.Run("tag input", func(t *testing.T) {
		view, tag, r := tagInputFixture(t, TagInputOptions{ID: "tags", Tags: []string{"native"}})
		painter := &recordingSkin{}
		view.SetSkin(painter)
		view.Draw(r)
		if painter.frames != 1 || len(tag.Tags()) != 1 {
			t.Fatalf("tag frame calls=%d tags=%v", painter.frames, tag.Tags())
		}
	})
}

func TestSkinSuppliesDockChromeUnlessMountOverrides(t *testing.T) {
	skinChrome := &DockChrome{ContentPadding: 7}
	w := dockFixture(t)
	ui := NewUI()
	ui.SetSkin(&recordingSkin{chrome: skinChrome})
	if err := w.Mount(ui, DockMountOptions{ID: "workspace"}); err != nil {
		t.Fatal(err)
	}
	if w.view.chrome.ContentPadding != skinChrome.ContentPadding {
		t.Fatal("mount ignored the skin's dock chrome")
	}
	explicit := &DockChrome{ContentPadding: 1}
	w2, ui2 := dockFixture(t), NewUI()
	ui2.SetSkin(&recordingSkin{chrome: skinChrome})
	if err := w2.Mount(ui2, DockMountOptions{ID: "workspace", Chrome: explicit}); err != nil {
		t.Fatal(err)
	}
	if w2.view.chrome.ContentPadding != explicit.ContentPadding {
		t.Fatal("explicit chrome must win over the skin")
	}
}

func (s *recordingSkin) PaintMenuSurface(*Renderer, Rect, bool) bool { s.menuSurfaces++; return true }
func (s *recordingSkin) PaintMenuItem(_ *Renderer, item MenuItemPaint) bool {
	s.menuItems++
	return item.Option.Kind != MenuSeparator // exercise fall-through for separators
}

func TestSkinPaintsMenuSurfaceAndItems(t *testing.T) {
	skin := &recordingSkin{}
	ui := NewUI()
	ui.SetSkin(skin)
	menu := idNewDropdownMenu("menu", "Open", DropdownMenuProps{Options: []SelectOption{
		{Value: "a", Label: "Alpha"}, {Kind: MenuSeparator}, {Value: "b", Label: "Beta"}}})
	if err := ui.AddTree(idFlexRow("root", menu.Width(Px(120)).Height(Px(32)))); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 300, H: 300}); err != nil {
		t.Fatal(err)
	}
	b := ui.worldBounds(ui.byID["menu"])
	ui.PointerMove(b.X+b.W/2, b.Y+b.H/2)
	ui.PointerDown(b.X+b.W/2, b.Y+b.H/2)
	ui.PointerUp(b.X+b.W/2, b.Y+b.H/2)
	if ui.selectMenu == nil {
		t.Fatal("dropdown did not open")
	}
	r, err := newTestRenderer(300, 300, 1, NeutralLight())
	if err != nil {
		t.Skip(err)
	}
	defer r.Close()
	ui.DrawPrepared(r)
	if skin.menuSurfaces == 0 || skin.menuItems != 3 {
		t.Fatalf("surfaces=%d items=%d", skin.menuSurfaces, skin.menuItems)
	}
}

func (s *recordingSkin) PaintSurface(_ *Renderer, surface *SurfacePaint) bool {
	if s.surfaces == nil {
		s.surfaces = map[SurfaceKind]int{}
	}
	s.surfaces[surface.Kind]++
	return surface.Kind != SurfacePopover // popover falls through to the built-in look
}

func TestSkinPaintsOverlaySurfaces(t *testing.T) {
	skin := &recordingSkin{}
	ui := NewUI()
	ui.SetSkin(skin)
	ui.Viewport = Rect{W: 400, H: 400}
	drawSkinned(t, ui, idFlexColumn("root",
		idNewTabs("tabs", TabsProps{Items: []TabItem{{Value: "a", Text: "A"}}, Value: "a"}),
		idPopover("pop").Title("T").Open(),
		idDialog("dlg").Title("D").Open(),
	))
	r, err := newTestRenderer(400, 400, 1, NeutralLight())
	if err != nil {
		t.Skip(err)
	}
	defer r.Close()
	ui.DrawPrepared(r)
	for _, k := range []SurfaceKind{SurfaceScrim, SurfaceModalPanel, SurfacePopover, SurfaceTabsList} {
		if skin.surfaces[k] == 0 {
			t.Errorf("surface %d was not offered to the skin", k)
		}
	}
}

func TestSkinPaintsTooltipSurface(t *testing.T) {
	skin := &recordingSkin{}
	ui := NewUI()
	ui.SetSkin(skin)
	ui.Viewport = Rect{W: 400, H: 400}
	hint := idButton("hint", "Hint").Width(Px(80)).Height(Px(32)).WithTooltip("Helpful")
	drawSkinned(t, ui, idFlexColumn("root", hint))
	b := ui.worldBounds(ui.byID["hint"])
	ui.PointerMove(b.X+4, b.Y+4)
	ui.Update(time.Second)
	r, err := newTestRenderer(400, 400, 1, NeutralLight())
	if err != nil {
		t.Skip(err)
	}
	defer r.Close()
	ui.DrawPrepared(r)
	if skin.surfaces[SurfaceTooltip] == 0 {
		t.Fatal("tooltip surface was not offered to the skin")
	}
}

func (s *recordingSkin) PaintPart(_ *Renderer, p *PartPaint) bool {
	if s.parts == nil {
		s.parts = map[PartKind]int{}
	}
	s.parts[p.Kind]++
	if p.Kind == PartCommandItem {
		p.Ink = RGB(0x112233)
	}
	return p.Kind != PartCalendarNav // nav falls through to the built-in button
}

func TestSkinPaintsCompositeWidgetParts(t *testing.T) {
	skin := &recordingSkin{}
	ui := NewUI()
	ui.SetSkin(skin)
	month := time.Date(2026, time.October, 1, 0, 0, 0, 0, time.UTC)
	drawSkinned(t, ui, idFlexColumn("root",
		idNewCalendar("cal", CalendarProps{Options: CalendarOptions{Month: month, Today: month.AddDate(0, 0, 10)}}).Width(Px(280)).Height(Px(300)),
		idNewCommand("cmd", CommandProps{Options: CommandOptions{Items: []CommandItem{{ID: "a", Text: "Alpha", Value: "a"}}, Selected: "a"}}).Width(Px(280)).Height(Px(120)),
		idNewChart("chart", ChartProps{Options: ChartOptions{Type: ChartBar, Labels: []string{"x"}, Series: []ChartSeries{{Key: "k", Values: []float64{1}}}}}).Width(Px(280)).Height(Px(120)),
	))
	for _, k := range []PartKind{PartCalendarSurface, PartCalendarNav, PartCalendarDay, PartCommandSurface, PartCommandItem, PartChartFrame} {
		if skin.parts[k] == 0 {
			t.Errorf("part %d was not offered to the skin", k)
		}
	}
	if skin.parts[PartCalendarDay] < 28 {
		t.Errorf("calendar offered %d days", skin.parts[PartCalendarDay])
	}
}

type metricSkin struct{ DefaultSkin }

func (metricSkin) Metrics() Metrics { return Metrics{ButtonHeight: 50, CheckboxSize: 24} }

func TestSkinMetricsOverrideNaturalSizesOnly(t *testing.T) {
	r, err := newTestRenderer(300, 200, 1, NeutralLight())
	if err != nil {
		t.Skip(err)
	}
	defer r.Close()
	size := func(skin Skin) (button, input, checkbox Rect) {
		ui := NewUI()
		ui.SetSkin(skin)
		ui.MeasureWidget = r.MeasureWidget
		explicit := idButton("explicit", "X").Height(Px(20))
		if err := ui.AddTree(idFlexColumn("root",
			idButton("b", "Go"), idInput("i"), idCheckbox("c"), explicit).Align(AlignStart)); err != nil {
			t.Fatal(err)
		}
		if err := ui.Layout(Rect{W: 300, H: 300}); err != nil {
			t.Fatal(err)
		}
		if e := ui.byID["explicit"].Bounds; e.H != 20 {
			t.Fatalf("explicit height lost: %v", e.H)
		}
		return ui.byID["b"].Bounds, ui.byID["i"].Bounds, ui.byID["c"].Bounds
	}
	b0, i0, c0 := size(nil)
	b1, i1, c1 := size(metricSkin{})
	if b0.H != 36 || c0.W != 16 {
		t.Fatalf("built-in sizes changed: %v %v", b0, c0)
	}
	if b1.H != 50 || c1.W != 24 || c1.H != 24 || i1.W != i0.W || i1.H != i0.H {
		t.Fatalf("metrics not applied: button=%v checkbox=%v input=%v/%v", b1, c1, i1, i0)
	}
}

func TestSkinPaintsRemainingStructuralParts(t *testing.T) {
	skin := &recordingSkin{}
	ui := NewUI()
	ui.SetSkin(skin)
	scroll := idScrollArea("scroll", idFlexRow("tall").Height(Px(800))).ContentSize(0, 800).Width(Px(120)).Height(Px(100))
	panels := idNewResizable("split", ResizableProps{Options: ResizableOptions{WithHandle: true, Panels: map[string]ResizablePanelOptions{
		"left": {Size: 50}, "right": {Size: 50}}}},
		idFlexRow("left"), idFlexRow("right")).Width(Px(200)).Height(Px(60))
	carousel := idNewCarousel("car", CarouselProps{}, idFlexRow("s1"), idFlexRow("s2")).Width(Px(200)).Height(Px(100))
	accordion := idNewAccordion("acc", AccordionProps{Items: []AccordionItem{{Value: "a", Title: "A", Description: "Body"}}, Values: []string{"a"}})
	drawSkinned(t, ui, idFlexColumn("root",
		idCard("card"), scroll, panels, carousel, accordion,
		idNewInputOTP("otp", InputOTPProps{Options: InputOTPOptions{MaxLength: 4, Groups: []int{2, 2}}}),
	))
	for kind, name := range map[PartKind]string{PartScrollThumb: "scroll thumb", PartResizeHandle: "resize handle", PartCarouselButton: "carousel button", PartAccordionContent: "accordion content", PartOTPSlot: "otp slot"} {
		if skin.parts[kind] == 0 {
			t.Errorf("%s was not offered to the skin", name)
		}
	}
	if skin.surfaces[SurfaceCard] == 0 {
		t.Error("card surface was not offered to the skin")
	}
}

func TestSkinPaintsComposedComponents(t *testing.T) {
	skin := &recordingSkin{}
	ui := NewUI()
	ui.SetSkin(skin)
	ui.Viewport = Rect{W: 900, H: 700}
	if _, err := ui.AddSidebar(SidebarOptions{ID: "nav", Items: []SidebarItem{{Value: "a", Text: "A"}}}); err != nil {
		t.Fatal(err)
	}
	toaster, err := ui.AddToaster(ToasterOptions{ID: "toasts"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := toaster.Add(ToastOptions{ID: "t1", Title: "Saved"}); err != nil {
		t.Fatal(err)
	}
	if _, err := ui.AddDrawer(DrawerOptions{ID: "drawer", Title: "D", Side: SheetBottom, Open: true, AnimationDuration: 0}); err != nil {
		t.Fatal(err)
	}
	if _, err := ui.AddTreeView(TreeViewOptions{ID: "tree", Bounds: Rect{X: 300, Y: 0, W: 200, H: 120}, Nodes: []TreeNode{{ID: "n", Text: "Node"}}, Selected: "n"}); err != nil {
		t.Fatal(err)
	}
	if _, err := ui.AddDataTable(DataTableOptions{ID: "table", Selectable: true,
		Columns: []DataTableColumn{{ID: "name", Label: "Name", Width: 120}},
		Rows:    []DataTableRow{{ID: "r", Cells: map[string]string{"name": "Row"}}}}); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(ui.Viewport); err != nil {
		t.Fatal(err)
	}
	ui.Update(time.Second)
	r, err := newTestRenderer(900, 700, 1, NeutralLight())
	if err != nil {
		t.Skip(err)
	}
	defer r.Close()
	ui.DrawPrepared(r)
	for _, k := range []SurfaceKind{SurfaceSidebar, SurfaceToast, SurfaceDrawer} {
		if skin.surfaces[k] == 0 {
			t.Errorf("surface %d was not offered to the skin", k)
		}
	}
	for _, k := range []PartKind{PartTreeRow, PartTableRow, PartDrawerGrip} {
		if skin.parts[k] == 0 {
			t.Errorf("part %d was not offered to the skin", k)
		}
	}
}

type menuSizeSkin struct{ DefaultSkin }

func (menuSizeSkin) Metrics() Metrics { return Metrics{MenuFontSize: 11} }

func TestSkinMenuFontSizeYieldsToWidgetSize(t *testing.T) {
	ui := NewUI()
	if got := ui.menuFontSize(&Widget{}); got != menuLabelStyle.fontSize {
		t.Fatalf("built-in menu font = %v", got)
	}
	ui.SetSkin(menuSizeSkin{})
	if got := ui.menuFontSize(&Widget{}); got != 11 {
		t.Fatalf("skin menu font = %v", got)
	}
	if got := ui.menuFontSize(&Widget{Size: 13}); got != 13 {
		t.Fatalf("widget Size must win, got %v", got)
	}
}

type motionSkin struct{ DefaultSkin }

func (motionSkin) Motion() *MotionTheme {
	return &MotionTheme{Control: Transition{Duration: .5}}
}

func TestSkinSuppliesDefaultMotion(t *testing.T) {
	builtin := NewUI()
	builtin.UseSkinMotion()
	if builtin.Motion == nil || builtin.Motion.Selection.Spring == nil {
		t.Fatalf("built-in look stayed instant: %+v", builtin.Motion)
	}
	skinned := NewUI()
	skinned.SetSkin(motionSkin{})
	skinned.UseSkinMotion()
	if skinned.Motion == nil || skinned.Motion.Control.Duration != .5 {
		t.Fatalf("skin timing ignored: %+v", skinned.Motion)
	}
	chosen := &MotionTheme{}
	own := NewUI()
	own.Motion = chosen
	own.SetSkin(motionSkin{})
	own.UseSkinMotion()
	if own.Motion != chosen {
		t.Fatal("skin replaced the application's motion theme")
	}
}

type fadeSkin struct{ DefaultSkin }

func (fadeSkin) Metrics() Metrics { return Metrics{DisabledOpacity: .25} }

func TestDisabledTextFadesToTheSkinsOpacity(t *testing.T) {
	for _, test := range []struct {
		skin Skin
		want float64
	}{{nil, .5}, {fadeSkin{}, .25}} {
		ui := NewUI()
		ui.SetSkin(test.skin)
		r, gpu := gpuRoutingRenderer(t, 200, 100, 1, NeutralLight())
		text := &Widget{ID: "text", Kind: TextKind, Text: "Details", Disabled: true, Bounds: Rect{W: 120, H: 20}}
		addWidget(t, ui, text)
		ui.drawDecoration(r, text, State{Disabled: true})
		if gpu.textOpacity != test.want {
			t.Fatalf("skin %T: opacity %v, want %v", test.skin, gpu.textOpacity, test.want)
		}
	}
}
