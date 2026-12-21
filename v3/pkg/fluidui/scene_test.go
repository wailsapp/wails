package fluidui

import (
	"math"
	"testing"
)

// scenePages is a sidebar-style app: a home page with a card of projects, and a
// projects page where that card is the header.
func scenePages(t *testing.T, scene SceneTransition) (*UI, *Nav) {
	t.Helper()
	nav := NewNav("home")
	page := func(id, title string, card Element) Element {
		return idFlexColumn(id+"-body",
			idText(id+"-title", title).FontSize(24),
			card,
			idText(id+"-only-"+id, "only here"),
		).Gap(12).Padding(16)
	}
	view := mountTree(t, idPages("pages", nav).Scene(scene).
		Page("home", page("home", "Home", idCard("summary", idText("summary-text", "3 projects")).Width(Px(200)).Height(Px(80)).SceneKey("projects"))).
		Page("projects", page("projects", "Projects", idCard("header", idText("header-text", "All projects")).Width(Px(600)).Height(Px(160)).SceneKey("projects"))))
	laidOut(t, view)
	return view, nav
}

func sceneAdvance(t *testing.T, view *UI, seconds float64) {
	t.Helper()
	view.AnimationTime += seconds
	view.StepEffects()
	settleLayout(t, view)
}

func TestSceneSuggestsPairsByKeyAndName(t *testing.T) {
	view, _ := scenePages(t, SceneTransition{})
	got := map[string]SuggestedSceneLink{}
	for _, l := range view.SuggestSceneLinks("pages::home", "pages::projects") {
		got[l.From] = l
	}
	// The bodies are all their pages hold, so they are not a pair: what is inside them
	// is, by key and by name.
	if len(got) != 3 || got["summary"] != (SuggestedSceneLink{From: "summary", To: "header", Reason: SceneLinkKey}) ||
		got["home-title"].To != "projects-title" || got["home-only-home"].To != "projects-only-projects" {
		t.Fatalf("%+v", got)
	}
	// A link switches one off, and it is still listed, as off.
	off, err := view.SceneLinks("pages::home", "pages::projects", SceneTransition{Links: []SceneLink{{From: "projects-title", To: "home-title", Off: true}}})
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range off {
		if l.From == "home-title" && !l.Off {
			t.Fatalf("a link names a pair either way round: %+v", off)
		}
	}
}

func TestAPairCarriesWhatIsInsideIt(t *testing.T) {
	nav := NewNav("a")
	page := func(p string) Element {
		return idFlexColumn(p+"-body", idText(p+"-title", "T"), idCard(p+"-card", idText(p+"-card-text", "x")))
	}
	view := mountTree(t, idPages("p", nav).Page("a", page("a")).Page("b", page("b")))
	laidOut(t, view)
	got := map[string]string{}
	for _, l := range view.SuggestSceneLinks("p::a", "p::b") {
		got[l.From] = l.To
	}
	if len(got) != 2 || got["a-title"] != "b-title" || got["a-card"] != "b-card" {
		t.Fatalf("the card's text goes with the card: %v", got)
	}
}

func TestSceneNeverPairsDifferentKinds(t *testing.T) {
	nav := NewNav("a")
	view := mountTree(t, idPages("p", nav).
		Page("a", idText("a-title", "Title")).
		Page("b", idButton("b-title", "Title")))
	laidOut(t, view)
	if links := view.SuggestSceneLinks("p::a", "p::b"); len(links) != 0 {
		t.Fatalf("a text and a button are not the same component: %+v", links)
	}
}

func cardScene() SceneTransition {
	return SceneTransition{Timing: Transition{Duration: 1, Easing: EaseLinear}}
}

func nearFrame(a, b affine) bool {
	for _, d := range []float64{a.a - b.a, a.d - b.d, a.x - b.x, a.y - b.y} {
		if math.Abs(d) > .5 {
			return false
		}
	}
	return true
}

func TestASceneFliesTheCardIntoTheHeader(t *testing.T) {
	view, nav := scenePages(t, cardScene())
	summary := widget(t, view, "summary")
	start, _ := view.sceneScreen(summary)
	nav.Set("projects")
	settleLayout(t, view)
	view.StepEffects() // the first frame starts it
	header := widget(t, view, "header")
	if !view.ScenePlaying("pages") || header.scene == nil || header.scene.role != sceneFlyIn || summary.scene.role != sceneFlyOut {
		t.Fatal("the card and header are not flying")
	}
	home := widget(t, view, "pages::home")
	if home.Hidden || !home.Inert || home.Flex.Position != Absolute {
		t.Fatal("the page being left should stay on screen, out of flow and inert, until the scene ends")
	}
	// At the start the header is drawn where the card was, as wide as it. Its shape
	// differs, so by default it keeps its own: SceneFitWidth.
	at, _ := view.sceneDisplayed(header, header.scene)
	if math.Abs(at.a-start.a) > .5 || math.Abs(at.x-start.x) > .5 || math.Abs(at.y-start.y) > .5 || math.Abs(at.d-160*200./600) > .5 {
		t.Fatalf("header starts at %+v, card was at %+v", at, start)
	}
	sceneAdvance(t, view, .5)
	end, _ := view.sceneScreen(header)
	mid, _ := view.sceneDisplayed(header, header.scene)
	if math.Abs(mid.a-(start.a+end.a)/2) > 1 || math.Abs(mid.y-(start.y+end.y)/2) > 1 {
		t.Fatalf("halfway is %+v between %+v and %+v", mid, start, end)
	}
	if a := header.scene.alpha(); a <= .5 || a >= 1 {
		t.Fatalf("fading through, the header is mostly in by halfway: %v", a)
	}
	if !sharedMorphActive(header) {
		t.Fatal("a flying component draws above the pages")
	}
	sceneAdvance(t, view, .6)
	view.StepEffects()
	if view.ScenePlaying("pages") || header.scene != nil || summary.scene != nil {
		t.Fatal("the scene did not end")
	}
	if !home.Hidden || home.Inert || home.Flex.Position != InFlow {
		t.Fatal("the page left should be hidden and put back in flow")
	}
	if view.HasPendingTimers() {
		t.Fatal("a finished scene must let the window sleep")
	}
}

func TestASceneReversesFromWhatIsOnScreen(t *testing.T) {
	view, nav := scenePages(t, cardScene())
	nav.Set("projects")
	settleLayout(t, view)
	view.StepEffects() // the first frame starts it
	sceneAdvance(t, view, .3)
	header := widget(t, view, "header")
	before, _ := view.sceneDisplayed(header, header.scene)
	stats := widget(t, view, "pages::home")
	fadeBefore, _, _, _ := view.sceneComposition(stats, 1, nil, Filter{}, nil)
	nav.Back()
	settleLayout(t, view)
	view.StepEffects()
	if !view.ScenePlaying("pages") || header.scene == nil || header.scene.role != sceneFlyOut {
		t.Fatal("going back should fly the header back to the card")
	}
	after, _ := view.sceneDisplayed(header, header.scene)
	if !nearFrame(before, after) {
		t.Fatalf("reversing jumped from %+v to %+v", before, after)
	}
	if fadeAfter, _, _, _ := view.sceneComposition(stats, 1, nil, Filter{}, nil); math.Abs(fadeAfter-fadeBefore) > .01 {
		t.Fatalf("the page coming back jumped from %v to %v opacity", fadeBefore, fadeAfter)
	}
	home := widget(t, view, "pages::home")
	if home.Hidden || home.Inert || home.Flex.Position != InFlow {
		t.Fatal("the page coming back is in flow and live at once")
	}
	if p := widget(t, view, "pages::projects"); !p.Inert || p.Flex.Position != Absolute {
		t.Fatal("the page now being left goes out of flow")
	}
	sceneAdvance(t, view, 2)
	view.StepEffects()
	if view.ScenePlaying("pages") || !widget(t, view, "pages::projects").Hidden || widget(t, view, "pages::home").Hidden {
		t.Fatal("the scene back did not end on home")
	}
}

func TestReducedMotionChangesPageAtOnce(t *testing.T) {
	view, nav := scenePages(t, cardScene())
	view.ReducedMotion = true
	nav.Set("projects")
	settleLayout(t, view)
	view.StepEffects() // the first frame starts it
	if view.ScenePlaying("pages") || !widget(t, view, "pages::home").Hidden {
		t.Fatal("reduced motion plays no scene")
	}
}

func TestPagesWithNoSceneChangeAtOnce(t *testing.T) {
	nav := NewNav("a")
	view := mountTree(t, idPages("p", nav).Page("a", idText("a-t", "A")).Page("b", idText("b-t", "B")))
	laidOut(t, view)
	nav.Set("b")
	settleLayout(t, view)
	if view.ScenePlaying("p") || !widget(t, view, "p::a").Hidden {
		t.Fatal("Pages without Scene must keep changing at once")
	}
}

func TestScenePartsWaitTheirTurn(t *testing.T) {
	scene := cardScene()
	scene.Parts = []ScenePart{{ID: "projects-only-projects", Effect: TransitionSlide, Delay: .5, Timing: &Transition{Duration: .25}}}
	view, nav := scenePages(t, scene)
	nav.Set("projects")
	settleLayout(t, view)
	view.StepEffects() // the first frame starts it
	part := widget(t, view, "projects-only-projects").scene
	if part == nil || part.role != sceneEnter {
		t.Fatal("the part has no entrance")
	}
	sceneAdvance(t, view, .4)
	if part.value != 0 {
		t.Fatalf("it should still be waiting: %v", part.value)
	}
	if !view.StepEffects() {
		t.Fatal("a scene waiting out a delay must still ask for frames")
	}
	sceneAdvance(t, view, .2)
	if part.value <= 0 || part.value >= 1 {
		t.Fatalf("it should be entering: %v", part.value)
	}
	if length, _ := view.SceneLength("pages"); math.Abs(length-1) > 1e-9 {
		t.Fatalf("the scene lasts the longest of its parts: %v", length)
	}
}

func TestSeekHoldsASceneForAnEditor(t *testing.T) {
	view, nav := scenePages(t, cardScene())
	nav.Set("projects")
	settleLayout(t, view)
	view.StepEffects() // the first frame starts it
	if _, err := view.SeekScene("pages", .25); err != nil {
		t.Fatal(err)
	}
	sceneAdvance(t, view, 5)
	header := widget(t, view, "header")
	if !view.ScenePlaying("pages") || math.Abs(header.scene.value-.25) > 1e-9 {
		t.Fatal("a held scene stays where it was put")
	}
	if _, err := view.SeekScene("pages", -1); err != nil {
		t.Fatal(err)
	}
	sceneAdvance(t, view, .5)
	if math.Abs(header.scene.value-.75) > 1e-6 {
		t.Fatalf("letting go plays on from where it was held: %v", header.scene.value)
	}
}

func TestASceneRejectsWhatItCannotPlay(t *testing.T) {
	for name, scene := range map[string]SceneTransition{
		"custom pages":  {Effect: TransitionCustom},
		"empty link":    {Links: []SceneLink{{From: "a"}}},
		"unknown fit":   {Links: []SceneLink{{From: "a", To: "b", Fit: "squash"}}},
		"negative wait": {Parts: []ScenePart{{ID: "a", Delay: -1}}},
	} {
		if validateSceneTransition(scene) == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

func TestTextCrossesOverTheWholeScene(t *testing.T) {
	view, nav := scenePages(t, cardScene())
	nav.Set("projects")
	settleLayout(t, view)
	view.StepEffects() // the first frame starts it
	title, card := widget(t, view, "projects-title"), widget(t, view, "header")
	if title.scene.fade != SceneFadeAcross || card.scene.fade != SceneFadeThrough {
		t.Fatalf("text crosses over the whole scene, and a card fades through, by default: %q %q", title.scene.fade, card.scene.fade)
	}
	var alphas []float64
	for range 4 {
		sceneAdvance(t, view, .2)
		alphas = append(alphas, title.scene.alpha())
	}
	// At .2, .4, .6 and .8 of the scene the title is still on its way in.
	for i, a := range alphas {
		if a <= 0 || a >= 1 || i > 0 && a <= alphas[i-1] {
			t.Fatalf("the title should fade in for the whole scene: %v", alphas)
		}
	}
	old := widget(t, view, "home-title")
	if a := old.scene.alpha(); a <= 0 {
		t.Fatalf("the old title should still be fading out at .8: %v", a)
	}
}

func TestACardFadesThrough(t *testing.T) {
	scene := cardScene()
	view, nav := scenePages(t, scene)
	nav.Set("projects")
	settleLayout(t, view)
	view.StepEffects() // the first frame starts it
	sceneAdvance(t, view, .5)
	if a := widget(t, view, "summary").scene.alpha(); a != 0 {
		t.Fatalf("fading through, the card leaving is gone by halfway: %v", a)
	}
}

func TestAReplacedContainerEndsItsScene(t *testing.T) {
	view, nav := scenePages(t, cardScene())
	nav.Set("projects")
	settleLayout(t, view)
	view.StepEffects() // the first frame starts it
	// An editor rebuilds the tree under the scene, with the same IDs.
	if err := view.Remove("pages"); err != nil {
		t.Fatal(err)
	}
	fresh := NewNav("home")
	if err := view.AddTree(idPages("pages", fresh).Page("home", idText("again", "x")).Page("projects", idText("other", "y"))); err != nil {
		t.Fatal(err)
	}
	settleLayout(t, view)
	sceneAdvance(t, view, 2)
	if view.ScenePlaying("pages") {
		t.Fatal("the old scene should have gone with its widgets")
	}
	if widget(t, view, "pages::home").Hidden || !widget(t, view, "pages::projects").Hidden {
		t.Fatal("the old scene must not hide the new tree's pages")
	}
}

func TestASceneStartsOnTheFrameThatFirstDrawsIt(t *testing.T) {
	view, nav := scenePages(t, cardScene())
	// The window has been idle: its clock last moved long ago, and the click that
	// changes page comes before the frame that moves it on.
	nav.Set("projects")
	settleLayout(t, view)
	view.AnimationTime += 30
	view.StepEffects()
	if header := widget(t, view, "header"); header.scene == nil || header.scene.value != 0 {
		t.Fatal("the scene should start on its first frame, not where the idle clock left it")
	}
	sceneAdvance(t, view, .5)
	if v := widget(t, view, "header").scene.value; v != .5 {
		t.Fatalf("halfway: %v", v)
	}
}

func TestTheIncomingPageTakesClicksMidScene(t *testing.T) {
	nav := NewNav("a")
	pressed := ""
	view := mountTree(t, idPages("p", nav).Scene(SceneTransition{Effect: TransitionFade, Timing: Transition{Duration: 1, Easing: EaseLinear}}).
		Page("a", idFlexColumn("a-body", idButton("a-go", "Go").OnClick(func() { pressed = "a" }), idButton("a-only", "Only A").OnClick(func() { pressed = "a-only" })).Gap(8)).
		Page("b", idFlexColumn("b-body", idButton("b-go", "Go").Width(Px(300)).OnClick(func() { pressed = "b" }), idButton("b-only", "Only B").OnClick(func() { pressed = "b-only" })).Gap(8)))
	laidOut(t, view)
	nav.Set("b")
	settleLayout(t, view)
	view.StepEffects()
	sceneAdvance(t, view, .5)
	// b-only is on the incoming page, under where a-only is still drawn: the page being
	// left is inert, so the click is b-only's.
	clickWidget(t, view, "b-only")
	if pressed != "b-only" {
		t.Fatalf("pressed %q", pressed)
	}
	// b-go flies in from a-go: a click where it is drawn now is its.
	goButton := widget(t, view, "b-go")
	if goButton.scene == nil || goButton.scene.role != sceneFlyIn {
		t.Fatal("b-go should be flying")
	}
	frame, _ := view.sceneDisplayed(goButton, goButton.scene)
	pressed = ""
	x, y := frame.x+frame.a/2, frame.y+frame.d/2
	view.PointerDown(x, y)
	view.PointerUp(x, y)
	if pressed != "b" {
		t.Fatalf("a click on the flying button at %v,%v pressed %q", x, y, pressed)
	}
}

// A frame keeps the picture of a widget whose drawing has not changed. One a scene moves
// or fades changes every frame, though nothing about the widget itself does, so its old
// picture must not be kept: a title once stayed as it was until the scene ended.
func TestASceneNeverKeepsAnOldPicture(t *testing.T) {
	r, _ := gpuRoutingRenderer(t, 800, 600, 1, NeutralLight())
	view, nav := scenePages(t, cardScene())
	nav.Set("projects")
	settleLayout(t, view)
	view.StepEffects()
	sceneAdvance(t, view, .3)
	for _, id := range []string{"home-title", "projects-title", "pages::home", "pages::projects"} {
		if key := view.computeReuseKey(r, widget(t, view, id)); key != 0 {
			t.Errorf("%s keeps its picture mid-scene", id)
		}
	}
	sceneAdvance(t, view, 2)
	view.StepEffects()
	if key := view.computeReuseKey(r, widget(t, view, "projects-title")); key == 0 {
		t.Error("once the scene ends, a still widget's picture can be kept again")
	}
}

func TestAHeldSceneLetsTheWindowSleep(t *testing.T) {
	view, nav := scenePages(t, cardScene())
	nav.Set("projects")
	settleLayout(t, view)
	view.StepEffects()
	if _, err := view.SeekScene("pages", .4); err != nil {
		t.Fatal(err)
	}
	if view.StepEffects() || view.HasPendingTimers() {
		t.Fatal("a scene held still asks for no frames")
	}
	if _, err := view.SeekScene("pages", -1); err != nil {
		t.Fatal(err)
	}
	if !view.StepEffects() || !view.HasPendingTimers() {
		t.Fatal("let go, it plays on")
	}
}

func TestKeysDoNotFollowAPageThatIsLeaving(t *testing.T) {
	nav := NewNav("a")
	view := mountTree(t, idPages("p", nav).Scene(SceneTransition{}).Page("a", idInput("a-field")).Page("b", idInput("b-field")))
	laidOut(t, view)
	if err := view.Focus("a-field"); err != nil {
		t.Fatal(err)
	}
	if err := view.ShowScene("p", "p::b", &SceneTransition{}); err != nil {
		t.Fatal(err)
	}
	view.TextInput("typed")
	if widget(t, view, "a-field").Text != "" {
		t.Fatal("typing went to the page being left")
	}
}

func TestAPairCanCrossOverTheWholeScene(t *testing.T) {
	scene := cardScene()
	scene.Links = []SceneLink{{From: "summary", To: "header", Fade: SceneFadeAcross}}
	view, nav := scenePages(t, scene)
	nav.Set("projects")
	settleLayout(t, view)
	view.StepEffects()
	sceneAdvance(t, view, .5)
	if a := widget(t, view, "header").scene.alpha(); math.Abs(a-.5) > 1e-9 {
		t.Fatalf("crossing, the header is half in at halfway: %v", a)
	}
}
