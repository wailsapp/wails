package viewdoc

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// PagesType is the node that shows one of its children at a time, as fluidui.Pages does in
// Go: its value binding names the page, and motion.scene says how it moves between
// them.
const PagesType = "pages"

// MotionScene is how a pages node moves from one page to another: what the pages do,
// and how the components that match on two pages fly from one to the other. It becomes
// a fluidui.SceneTransition.
//
//	"motion": { "scene": {
//	  "effect": "slide", "angle": 90,
//	  "transition": { "duration": 0.5, "ease": "easeInOut" },
//	  "links": [ { "from": "card_1", "to": "card_4", "fit": "width" } ],
//	  "parts": [ { "id": "list_2", "effect": "fade", "delay": 0.15 } ]
//	} }
//
// The pairs are suggested, and the file holds only what changes them.
type MotionScene struct {
	// Effect is what the two pages do: fade (the default), slide, scale, blur, or
	// none to move only the pairs.
	Effect   string  `json:"effect,omitempty"`
	Distance float64 `json:"distance,omitempty"`
	Angle    float64 `json:"angle,omitempty"`
	Scale    float64 `json:"scale,omitempty"`
	Blur     float64 `json:"blur,omitempty"`
	// Transition times the scene. Zero is .4 seconds, eased in and out.
	Transition *MotionTiming `json:"transition,omitempty"`
	// NoMorph leaves out the suggested pairs; links can still add some.
	NoMorph bool `json:"noMorph,omitempty"`
	// Links add pairs, or change or switch off suggested ones.
	Links []MotionSceneLink `json:"links,omitempty"`
	// Parts give components their own entrance and delay.
	Parts []MotionScenePart `json:"parts,omitempty"`
}

// MotionSceneLink is a pair: from on one page flies to to on the other, either way.
type MotionSceneLink struct {
	From       string        `json:"from"`
	To         string        `json:"to"`
	Off        bool          `json:"off,omitempty"`
	Fit        string        `json:"fit,omitempty"`
	Fade       string        `json:"fade,omitempty"`
	Delay      float64       `json:"delay,omitempty"`
	Transition *MotionTiming `json:"transition,omitempty"`
}

// MotionScenePart is a component's own part in a scene.
type MotionScenePart struct {
	ID         string        `json:"id"`
	Effect     string        `json:"effect,omitempty"`
	Delay      float64       `json:"delay,omitempty"`
	Transition *MotionTiming `json:"transition,omitempty"`
	Distance   float64       `json:"distance,omitempty"`
	Angle      float64       `json:"angle,omitempty"`
	Scale      float64       `json:"scale,omitempty"`
	Blur       float64       `json:"blur,omitempty"`
}

var (
	sceneEffects = []string{"fade", "slide", "scale", "blur", "none"}
	sceneFits    = []string{string(fluidui.SceneFitStretch), string(fluidui.SceneFitWidth), string(fluidui.SceneFitPosition)}
	sceneFades   = []string{string(fluidui.SceneFadeAcross), string(fluidui.SceneFadeThrough)}
	// scenePairTypes are the catalogue's components that pair by their place among
	// their kind on each page: the first heading with the first heading. Layout and
	// running text do not, as nothing about their place says they are the same thing.
	scenePairTypes = []string{"heading", "card", "image", "avatar", "stat", "chart", "table", "list", "progress", "badge", "icon"}
)

// SceneSuggestion is a pair a scene suggests, and why.
type SceneSuggestion struct {
	From, To string
	// Reason is "key" for the same sceneKey, "component" for the same project
	// component in the same place among its kind, or "place" for the same catalogue
	// component in the same place, such as each page's first heading. "link" is a pair
	// a link adds.
	Reason string
	Off    bool
	Fit    string
	Fade   string
}

// SceneLinks lists the pairs a pages node's scene flies between two of its pages: the
// suggestions, with the scene's links applied. A pair inside another goes with it.
func SceneLinks(scene *MotionScene, from, to *Node) []SceneSuggestion {
	if scene == nil {
		scene = &MotionScene{}
	}
	var links []SceneSuggestion
	if !scene.NoMorph {
		links = suggestScenePairs(from, to)
	}
	inFrom, inTo := nodeSet(from), nodeSet(to)
	for _, l := range scene.Links {
		a, b := l.From, l.To
		if inTo[a] && inFrom[b] {
			a, b = b, a
		} else if !inFrom[a] || !inTo[b] {
			continue
		}
		i := slices.IndexFunc(links, func(s SceneSuggestion) bool { return s.From == a || s.To == b })
		if i >= 0 && links[i].From == a && links[i].To == b {
			links[i].Off, links[i].Fit, links[i].Fade = l.Off, l.Fit, l.Fade
			continue
		}
		if l.Off {
			continue
		}
		if i >= 0 {
			links = slices.Delete(links, i, i+1)
		}
		links = append(links, SceneSuggestion{From: a, To: b, Reason: "link", Fit: l.Fit, Fade: l.Fade})
	}
	for i, l := range links {
		if l.Reason != "link" && slices.ContainsFunc(scene.Parts, func(p MotionScenePart) bool { return p.ID == l.From || p.ID == l.To }) {
			links[i].Off = true
		}
	}
	var kept []SceneSuggestion
	for _, l := range links {
		inside := slices.ContainsFunc(links, func(o SceneSuggestion) bool {
			return !o.Off && o.From != l.From && within(from, o.From, l.From)
		})
		if !inside {
			kept = append(kept, l)
		}
	}
	return kept
}

// suggestScenePairs pairs the nodes of two pages by what they are, never by what they
// say: the same sceneKey, then the same project component, then the same catalogue
// component, each by its place among its kind on its page.
func suggestScenePairs(from, to *Node) []SceneSuggestion {
	var links []SceneSuggestion
	used := map[string]bool{}
	pair := func(a, b *Node, reason string) {
		if used[a.ID] || used[b.ID] {
			return
		}
		used[a.ID], used[b.ID] = true, true
		links = append(links, SceneSuggestion{From: a.ID, To: b.ID, Reason: reason})
	}
	fromNodes, toNodes := descendants(from), descendants(to)
	keyed := func(nodes []*Node) map[string][]*Node {
		m := map[string][]*Node{}
		for _, n := range nodes {
			if key := sceneKey(n); key != "" {
				m[key] = append(m[key], n)
			}
		}
		return m
	}
	fromKeys, toKeys := keyed(fromNodes), keyed(toNodes)
	for _, n := range fromNodes {
		key := sceneKey(n)
		if key != "" && len(fromKeys[key]) == 1 && len(toKeys[key]) == 1 {
			pair(n, toKeys[key][0], "key")
		}
	}
	byKind := func(nodes []*Node, kind func(*Node) string) map[string][]*Node {
		m := map[string][]*Node{}
		for _, n := range nodes {
			if k := kind(n); k != "" && !used[n.ID] {
				m[k] = append(m[k], n)
			}
		}
		return m
	}
	for _, step := range []struct {
		reason string
		kind   func(*Node) string
	}{{"component", projectComponent}, {"place", func(n *Node) string {
		if projectComponent(n) == "" && slices.Contains(scenePairTypes, n.Type) {
			return n.Type
		}
		return ""
	}}} {
		a, b := byKind(fromNodes, step.kind), byKind(toNodes, step.kind)
		for _, kind := range sortedStringKeys(a) {
			for i, n := range a[kind] {
				if i < len(b[kind]) {
					pair(n, b[kind][i], step.reason)
				}
			}
		}
	}
	// In the order the nodes appear, so a list reads as the page does.
	order := map[string]int{}
	for i, n := range fromNodes {
		order[n.ID] = i
	}
	slices.SortStableFunc(links, func(x, y SceneSuggestion) int { return order[x.From] - order[y.From] })
	return links
}

// projectComponent is the project component a node is an instance of, before or after
// it was expanded.
func projectComponent(n *Node) string {
	if n.Instance != "" {
		return n.Instance
	}
	if _, known := Component(n.Type); !known && n.Type != "" {
		return n.Type
	}
	return ""
}

func sceneKey(n *Node) string {
	motion, err := n.Motion()
	if err != nil || motion == nil {
		return ""
	}
	return motion.SceneKey
}

// descendants are a node's nodes in the order they appear, not including itself, and
// not looking inside a project component, which is one thing to a scene.
func descendants(n *Node) []*Node {
	var nodes []*Node
	var walk func(*Node)
	walk = func(node *Node) {
		for _, child := range node.Children {
			nodes = append(nodes, child)
			if projectComponent(child) == "" {
				walk(child)
			}
		}
	}
	walk(n)
	return nodes
}

func nodeSet(n *Node) map[string]bool {
	set := map[string]bool{}
	for _, d := range descendants(n) {
		set[d.ID] = true
	}
	return set
}

// within reports whether the node inner is inside outer, under root.
func within(root *Node, outer, inner string) bool {
	found := false
	root.Walk(func(n *Node) bool {
		if n.ID == outer {
			n.Walk(func(d *Node) bool {
				if d.ID == inner && d != n {
					found = true
				}
				return !found
			})
			return false
		}
		return !found
	})
	return found
}

// Between is the fluidui.SceneTransition this scene plays between two pages: its pairs
// are worked out here, from the file, and passed as links.
func (s *MotionScene) Between(from, to *Node) fluidui.SceneTransition {
	if s == nil {
		s = &MotionScene{}
	}
	effect := fluidui.TransitionEffect(s.Effect)
	t := fluidui.SceneTransition{Effect: effect, Timing: sceneTiming(s.Transition), Distance: s.Distance, Angle: s.Angle,
		Scale: s.Scale, Blur: s.Blur, NoMorph: true}
	authored := func(a, b string) *MotionSceneLink {
		for i, l := range s.Links {
			if l.From == a && l.To == b || l.From == b && l.To == a {
				return &s.Links[i]
			}
		}
		return nil
	}
	for _, l := range SceneLinks(s, from, to) {
		if l.Off {
			continue
		}
		link := fluidui.SceneLink{From: WidgetID(l.From), To: WidgetID(l.To), Fit: fluidui.SceneFit(l.Fit), Fade: fluidui.SceneFade(l.Fade)}
		if a := authored(l.From, l.To); a != nil {
			link.Delay = a.Delay
			if a.Transition != nil {
				timing := sceneTiming(a.Transition)
				link.Timing = &timing
			}
		}
		t.Links = append(t.Links, link)
	}
	for _, p := range s.Parts {
		part := fluidui.ScenePart{ID: WidgetID(p.ID), Effect: fluidui.TransitionEffect(p.Effect), Delay: p.Delay, Distance: p.Distance,
			Angle: p.Angle, Scale: p.Scale, Blur: p.Blur}
		if part.Effect == "" {
			part.Effect = fluidui.TransitionFade
		}
		if p.Transition != nil {
			timing := sceneTiming(p.Transition)
			part.Timing = &timing
		}
		t.Parts = append(t.Parts, part)
	}
	return t
}

// sceneTiming is a scene's timing: zero is the engine's own, .4 seconds.
func sceneTiming(t *MotionTiming) fluidui.Transition {
	if t == nil {
		return fluidui.Transition{}
	}
	if spring := motionSprings[t.Spring]; spring != nil {
		value := spring()
		return fluidui.Transition{Spring: &value}
	}
	timing := fluidui.Transition{Duration: t.Duration, Easing: wholeNodeEases[t.Ease]}
	if t.Ease == "" {
		timing.Easing = fluidui.EaseInOut
	}
	return timing
}

// PaneValue is the page a pages node's value names: a child's ID, or its name, so a
// navigation menu's labels can choose pages as they are.
func PaneValue(n *Node, value string) *Node {
	for _, child := range n.Children {
		if child.ID == value {
			return child
		}
	}
	for _, child := range n.Children {
		if child.Name != "" && strings.EqualFold(child.Name, value) {
			return child
		}
	}
	return nil
}

// ShowPage moves a compiled pages node to the page value names, playing its scene from
// the page showing now. A value that names no page is left alone.
func ShowPage(view *fluidui.UI, n *Node, value string) error {
	to := PaneValue(n, value)
	if to == nil {
		if value == "" && len(n.Children) > 0 {
			to = n.Children[0]
		} else {
			return fmt.Errorf("pages %q has no page %q", n.ID, value)
		}
	}
	var from *Node
	for _, child := range n.Children {
		if w, ok := view.Lookup(WidgetID(child.ID)); ok && !w.Hidden && !w.Inert && child != to {
			from = child
		}
	}
	var spec *fluidui.SceneTransition
	motion, _ := n.Motion()
	if from != nil && motion != nil && motion.Scene != nil {
		t := motion.Scene.Between(from, to)
		spec = &t
	}
	return view.ShowScene(WidgetID(n.ID), WidgetID(to.ID), spec)
}

// validateScene reports what is wrong with a node's scene.
func validateScene(n *Node, motion *NodeMotion, children func(string) bool, report func(property, format string, args ...any)) {
	s := motion.Scene
	if s == nil {
		return
	}
	if n.Type != PagesType {
		report(".scene", "only a pages node has a scene; it moves between its pages")
		return
	}
	if s.Effect != "" && !slices.Contains(sceneEffects, s.Effect) {
		report(".scene.effect", "no scene effect %q%s", s.Effect, keyHint(s.Effect, sceneEffects))
	}
	checkTiming := func(key string, t *MotionTiming) {
		if t == nil {
			return
		}
		if t.Duration < 0 || t.Duration > 60 {
			report(key+".duration", "must be from 0 to 60 seconds, not %v", t.Duration)
		}
		if _, simple := wholeNodeEases[t.Ease]; t.Ease != "" && !simple {
			report(key+".ease", "a scene moves with %s, or a spring", strings.Join(sortedNames(wholeNodeEases), ", "))
		}
		if _, known := motionSprings[t.Spring]; t.Spring != "" && !known {
			report(key+".spring", "no spring %q%s", t.Spring, keyHint(t.Spring, sortedNames(motionSprings)))
		}
	}
	checkTiming(".scene.transition", s.Transition)
	checkDelay := func(key string, delay float64) {
		if delay < 0 || delay > 60 {
			report(key+".delay", "must be from 0 to 60 seconds, not %v", delay)
		}
	}
	for i, l := range s.Links {
		key := fmt.Sprintf(".scene.links[%d]", i)
		for _, end := range []struct{ name, id string }{{"from", l.From}, {"to", l.To}} {
			if end.id == "" {
				report(key+"."+end.name, "a link needs %s", end.name)
			} else if !children(end.id) {
				report(key+"."+end.name, "no node %q inside %q", end.id, n.ID)
			}
		}
		if l.Fit != "" && !slices.Contains(sceneFits, l.Fit) {
			report(key+".fit", "no fit %q%s", l.Fit, keyHint(l.Fit, sceneFits))
		}
		if l.Fade != "" && !slices.Contains(sceneFades, l.Fade) {
			report(key+".fade", "no fade %q%s", l.Fade, keyHint(l.Fade, sceneFades))
		}
		checkDelay(key, l.Delay)
		checkTiming(key+".transition", l.Transition)
	}
	for i, p := range s.Parts {
		key := fmt.Sprintf(".scene.parts[%d]", i)
		if p.ID == "" || !children(p.ID) {
			report(key+".id", "no node %q inside %q", p.ID, n.ID)
		}
		if p.Effect != "" && !slices.Contains(effectNames(), p.Effect) {
			report(key+".effect", "no effect %q%s", p.Effect, keyHint(p.Effect, effectNames()))
		}
		checkDelay(key, p.Delay)
		checkTiming(key+".transition", p.Transition)
	}
}

// sceneCatalog is what MotionCatalog says about scenes.
func sceneCatalog() map[string]any {
	return map[string]any{
		"effects":   sceneEffects,
		"fits":      sceneFits,
		"fades":     sceneFades,
		"pairTypes": scenePairTypes,
		"keys":      []string{"effect", "distance", "angle", "scale", "blur", "transition", "noMorph", "links", "parts"},
		"linkKeys":  []string{"from", "to", "off", "fit", "fade", "delay", "transition"},
		"partKeys":  []string{"id", "effect", "delay", "transition", "distance", "angle", "scale", "blur"},
	}
}

// pages writes a pages node as fluidui.Pages, with its scene's pairs spelled out: Go pairs
// by ID, and Constructor's IDs say nothing of the page they are on.
func (e *ejector) pages(n *Node) string {
	ref := `fluidui.NewProperty("")`
	if bindings, _ := n.Bindings(); bindings["value"].Source != "" {
		ref = e.reference(bindings["value"].Source)
	}
	code := "fluidui.Pages(" + ref + ").ID(" + strconv.Quote(n.ID) + ")"
	if motion, _ := n.Motion(); motion != nil && motion.Scene != nil {
		code += ".\n" + e.scene(n, motion.Scene)
	}
	for _, child := range n.Children {
		code += fmt.Sprintf(".\nPage(%q, %s)", paneName(child), e.node(child))
	}
	return code
}

// paneName is the value that shows a page: its name, or else its ID.
func paneName(n *Node) string {
	if n.Name != "" {
		return n.Name
	}
	return n.ID
}

func (e *ejector) scene(n *Node, s *MotionScene) string {
	var fields []string
	if s.Effect != "" {
		fields = append(fields, fmt.Sprintf("Effect: fluidui.TransitionEffect(%q)", s.Effect))
	}
	if s.Transition != nil {
		fields = append(fields, "Timing: "+e.sceneTiming(s.Transition))
	}
	for _, f := range []struct {
		name  string
		value float64
	}{{"Distance", s.Distance}, {"Angle", s.Angle}, {"Scale", s.Scale}, {"Blur", s.Blur}} {
		if f.value != 0 {
			fields = append(fields, fmt.Sprintf("%s: %g", f.name, f.value))
		}
	}
	fields = append(fields, "NoMorph: true")
	var links []string
	seen := map[string]bool{}
	for i, a := range n.Children {
		for _, b := range n.Children[i+1:] {
			for _, l := range SceneLinks(s, a, b) {
				key := l.From + ">" + l.To
				if l.Off || seen[key] {
					continue
				}
				seen[key] = true
				link := fmt.Sprintf("{From: %q, To: %q", l.From, l.To)
				if l.Fit != "" {
					link += fmt.Sprintf(", Fit: fluidui.SceneFit(%q)", l.Fit)
				}
				if l.Fade != "" {
					link += fmt.Sprintf(", Fade: fluidui.SceneFade(%q)", l.Fade)
				}
				for _, authored := range s.Links {
					if authored.From == l.From && authored.To == l.To || authored.From == l.To && authored.To == l.From {
						if authored.Delay != 0 {
							link += fmt.Sprintf(", Delay: %g", authored.Delay)
						}
						if authored.Transition != nil {
							link += ", Timing: &" + e.sceneTiming(authored.Transition)
						}
					}
				}
				links = append(links, link+"}")
			}
		}
	}
	if len(links) > 0 {
		fields = append(fields, "Links: []fluidui.SceneLink{\n"+strings.Join(links, ",\n")+",\n}")
	}
	var parts []string
	for _, p := range s.Parts {
		effect := p.Effect
		if effect == "" {
			effect = "fade"
		}
		part := fmt.Sprintf("{ID: %q, Effect: fluidui.TransitionEffect(%q)", p.ID, effect)
		if p.Delay != 0 {
			part += fmt.Sprintf(", Delay: %g", p.Delay)
		}
		if p.Transition != nil {
			part += ", Timing: &" + e.sceneTiming(p.Transition)
		}
		for _, f := range []struct {
			name  string
			value float64
		}{{"Distance", p.Distance}, {"Angle", p.Angle}, {"Scale", p.Scale}, {"Blur", p.Blur}} {
			if f.value != 0 {
				part += fmt.Sprintf(", %s: %g", f.name, f.value)
			}
		}
		parts = append(parts, part+"}")
	}
	if len(parts) > 0 {
		fields = append(fields, "Parts: []fluidui.ScenePart{\n"+strings.Join(parts, ",\n")+",\n}")
	}
	return "Scene(fluidui.SceneTransition{" + strings.Join(fields, ", ") + "})"
}

// sceneTiming writes a scene's timing as Go: a tween, or a named spring.
func (e *ejector) sceneTiming(t *MotionTiming) string {
	if name := goSprings[t.Spring]; name != "" {
		e.imports["github.com/wailsapp/wails/v3/pkg/fluidui/animations"] = true
		return "fluidui.Transition{Spring: &[]animations.Spring{animations." + name + "()}[0]}"
	}
	return goTiming(sceneTiming(t))
}
