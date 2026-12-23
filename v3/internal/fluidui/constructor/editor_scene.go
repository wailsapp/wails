package constructor

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// sceneID starts the IDs of the Scene section. It is under the Motion section's, so a
// field being typed in keeps the panel standing (see motionRefresh).
const sceneID = "inspector:motion:scene"

// scenePreview is a scene playing on the canvas: Play, or the scrub bar holding it.
type scenePreview struct {
	pages, from, to string
	// started is false until the canvas shows the page it starts from.
	started bool
	// hold is where the scrub bar holds it, as a share of its length, or -1 to play.
	hold float64
}

// sceneEnds is the two pages a pages node's scene is edited between: the ones chosen, or
// the page showing and the one after it.
func (e *Editor) sceneEnds(pages *viewdoc.Node) (from, to *viewdoc.Node) {
	panes := viewdoc.Panes(pages)
	if len(panes) < 2 {
		return nil, nil
	}
	if pick, ok := e.scenePicks[pages.ID]; ok {
		from, to = e.Document.Node(pick[0]), e.Document.Node(pick[1])
		if from != nil && to != nil && from != to && slices.Contains(panes, from) && slices.Contains(panes, to) {
			return from, to
		}
	}
	active := viewdoc.ActivePane(pages, viewdoc.NodeProps(pages), e.designPanes)
	return panes[active], panes[(active+1)%len(panes)]
}

func paneLabel(n *viewdoc.Node) string { return cmp.Or(n.Name, n.ID) }

// sceneNodeLabel names a node in the scene's lists: what it is, and what it says or,
// for a container, what the first thing in it says.
func sceneNodeLabel(n *viewdoc.Node) string {
	if n.Name != "" {
		return n.Type + " " + n.Name
	}
	var first func(*viewdoc.Node) string
	first = func(d *viewdoc.Node) string {
		if label := nodeLabel(d); label != d.Type && label != d.Name {
			return label
		}
		for _, child := range d.Children {
			if label := first(child); label != "" {
				return label
			}
		}
		return ""
	}
	said := first(n)
	if said == "" {
		return n.Type + " · " + n.ID
	}
	return fmt.Sprintf("%s “%s”", n.Type, said)
}

var sceneReasons = map[string]string{"key": "same scene key", "component": "same component", "place": "same place", "link": "added"}

// sceneWidgets is the Scene section of a pages node: how it moves from one page to
// another, the pairs that fly between them, and the parts with entrances of their own.
// Everything here is suggested until it is changed, and the file keeps only the changes.
func (e *Editor) sceneWidgets(parent string, node *viewdoc.Node, motion *viewdoc.NodeMotion, width float64, y *float64) []*fluidui.Widget {
	nodeID := node.ID
	scene := motion.Scene
	if scene == nil {
		scene = &viewdoc.MotionScene{}
	}
	from, to := e.sceneEnds(node)
	row := &fluidui.Widget{ID: sceneID + ":heading:row", Parent: parent, Kind: fluidui.FlexKind, Flex: absolute(0, *y, width, 26)}
	row.Flex.Direction, row.Flex.AlignItems, row.Flex.Gap = fluidui.Row, fluidui.AlignCenter, 6
	*y += 34
	disabled := from == nil
	defs := []*fluidui.Widget{row,
		{ID: sceneID + ":heading", Parent: row.ID, Kind: fluidui.TextKind, Text: "Scene", Size: 13, Weight: 600, Flex: &fluidui.FlexStyle{Grow: 1, Height: fluidui.Px(20)}},
		{ID: sceneID + ":back", Parent: row.ID, Kind: fluidui.ButtonKind, Text: "Back", Icons: fluidui.IconSlots{Leading: lucide.Undo2}, Variant: fluidui.Outline,
			Tooltip: "Play it from the second page to the first, as going back does", Disabled: disabled,
			Flex: &fluidui.FlexStyle{Width: fluidui.Px(72), Height: fluidui.Px(26), NoShrink: true}, OnEvent: clicked(func() { e.playScene(nodeID, to.ID, from.ID, -1) })},
		{ID: sceneID + ":play", Parent: row.ID, Kind: fluidui.ButtonKind, Text: "Play", Icons: fluidui.IconSlots{Leading: lucide.Play}, Variant: fluidui.Outline,
			Tooltip: "Play it on the canvas, from the first page to the second", Disabled: disabled,
			Flex: &fluidui.FlexStyle{Width: fluidui.Px(72), Height: fluidui.Px(26), NoShrink: true}, OnEvent: clicked(func() { e.playScene(nodeID, from.ID, to.ID, -1) })},
	}
	if from == nil {
		defs = append(defs, &fluidui.Widget{ID: sceneID + ":lonely", Parent: parent, Kind: fluidui.TextKind, Text: "Add a second page to move between.", Size: 12, Tone: fluidui.ToneMuted, Flex: absolute(0, *y, width, 18)})
		*y += 26
		return defs
	}
	// The two pages, side by side.
	var pages []fluidui.SelectOption
	for _, pane := range viewdoc.Panes(node) {
		pages = append(pages, fluidui.SelectOption{Value: pane.ID, Label: paneLabel(pane)})
	}
	ends := &fluidui.Widget{ID: sceneID + ":ends", Parent: parent, Kind: fluidui.FlexKind, Flex: absolute(0, *y, width, 53)}
	ends.Flex.Direction, ends.Flex.Gap = fluidui.Row, 8
	defs = append(defs, ends)
	end := func(key, label string, value *viewdoc.Node, other *viewdoc.Node, first bool) {
		cell := &fluidui.Widget{ID: sceneID + ":" + key + ":cell", Parent: ends.ID, Kind: fluidui.FlexKind, Flex: &fluidui.FlexStyle{Direction: fluidui.Column, Gap: 3, Grow: 1, Basis: fluidui.Px(0), Height: fluidui.Px(53)}}
		defs = append(defs, cell,
			&fluidui.Widget{ID: sceneID + ":" + key + ":label", Parent: cell.ID, Kind: fluidui.TextKind, Text: label, Size: 11, Weight: 500, Flex: &fluidui.FlexStyle{Height: fluidui.Px(18)}},
			&fluidui.Widget{ID: sceneID + ":" + key, Parent: cell.ID, Kind: fluidui.SelectKind, Choice: value.ID, Text: paneLabel(value), Options: pages,
				Tooltip: "The scene is edited between these two pages; it plays the same way between any two",
				Flex:    &fluidui.FlexStyle{Height: fluidui.Px(32)}, OnEvent: func(ev fluidui.Event) {
					if ev.Type != fluidui.Change {
						return
					}
					picked := fmt.Sprint(ev.Value)
					pick := [2]string{picked, other.ID}
					if !first {
						pick = [2]string{other.ID, picked}
					}
					if pick[0] == pick[1] { // the same page both ends: swap them
						pick = [2]string{value.ID, other.ID}
						if first {
							pick = [2]string{other.ID, value.ID}
						}
						pick[0], pick[1] = pick[1], pick[0]
					}
					if e.scenePicks == nil {
						e.scenePicks = map[string][2]string{}
					}
					e.scenePicks[nodeID] = pick
					e.designPanes[nodeID] = pick[0]
					e.sceneDirty, e.inspectorDirty = true, true
				}})
	}
	end("from", "From", from, to, true)
	end("to", "To", to, from, false)
	*y += 61
	defs = append(defs, e.sceneScrub(parent, nodeID, from.ID, to.ID, width, y)...)
	setScene := func(label string, change func(*viewdoc.MotionScene)) func(*viewdoc.NodeMotion, string) {
		return func(m *viewdoc.NodeMotion, v string) {
			if m.Scene == nil {
				m.Scene = &viewdoc.MotionScene{}
			}
			change(m.Scene)
			_ = label
		}
	}
	catalog := viewdoc.MotionCatalog()
	sceneCatalog := catalog["scene"].(map[string]any)
	effects := []fluidui.SelectOption{{Value: motionNone, Label: "Fade (the default)"}}
	for _, name := range sceneCatalog["effects"].([]string) {
		if name != "fade" {
			effects = append(effects, fluidui.SelectOption{Value: name, Label: presetLabel(name)})
		}
	}
	defs = append(defs, e.motionChoice(parent, nodeID, sceneID+":effect", "Pages", scene.Effect, "What the two pages do while the pairs fly between them", effects, width, y,
		func(m *viewdoc.NodeMotion, v string) {
			setScene("effect", func(s *viewdoc.MotionScene) { s.Effect = v })(m, v)
		})...)
	sceneNumber := func(key, label, value, suffix, tip string, apply func(*viewdoc.MotionScene, float64)) {
		defs = append(defs, e.motionNumber(parent, nodeID, sceneID+":"+key, label, value, suffix, tip, width, y, func(m *viewdoc.NodeMotion, v float64) {
			if m.Scene == nil {
				m.Scene = &viewdoc.MotionScene{}
			}
			apply(m.Scene, v)
		})...)
	}
	if scene.Effect == "slide" {
		sceneNumber("angle", "Comes from", trimNumber(scene.Angle), "°", "The direction the new page comes from: 0 is the right, 90 below. Going back reverses it.", func(s *viewdoc.MotionScene, v float64) { s.Angle = v })
		sceneNumber("distance", "Distance", trimNumber(scene.Distance), "px", "How far the pages slide; empty is 48", func(s *viewdoc.MotionScene, v float64) { s.Distance = v })
	}
	timing := viewdoc.MotionTiming{}
	if scene.Transition != nil {
		timing = *scene.Transition
	}
	sceneTiming := func(s *viewdoc.MotionScene) *viewdoc.MotionTiming {
		if s.Transition == nil {
			s.Transition = &viewdoc.MotionTiming{}
		}
		return s.Transition
	}
	sceneNumber("duration", "Duration", trimNumber(timing.Duration), "s", "The whole scene, in seconds; empty is 0.4", func(s *viewdoc.MotionScene, v float64) { sceneTiming(s).Duration = v })
	stateEases := catalog["stateEases"].([]string)
	defs = append(defs, e.motionChoice(parent, nodeID, sceneID+":ease", "Ease", timing.Ease, "Empty eases in and out; a spring takes the place of this", motionNames(stateEases), width, y,
		func(m *viewdoc.NodeMotion, v string) {
			setScene("", func(s *viewdoc.MotionScene) { sceneTiming(s).Ease = v })(m, v)
		})...)
	defs = append(defs, e.motionChoice(parent, nodeID, sceneID+":spring", "Spring", timing.Spring, "Timed by physics, not a duration", motionNames(catalog["springs"].([]string)), width, y,
		func(m *viewdoc.NodeMotion, v string) {
			setScene("", func(s *viewdoc.MotionScene) { sceneTiming(s).Spring = v })(m, v)
		})...)
	defs = append(defs, e.scenePairs(parent, node, scene, from, to, width, y)...)
	defs = append(defs, e.sceneParts(parent, node, scene, from, to, width, y)...)
	return defs
}

// sceneScrub is a bar that holds the scene at a moment on the canvas, to look at it.
func (e *Editor) sceneScrub(parent, pagesID, from, to string, width float64, y *float64) []*fluidui.Widget {
	value := 0.
	if p := e.scenePreview; p != nil && p.pages == pagesID && p.hold >= 0 {
		value = p.hold
	}
	label := fieldLabel(parent, sceneID+":scrub:label", "Scrub", width, y)
	slider := &fluidui.Widget{ID: sceneID + ":scrub", Parent: parent, Kind: fluidui.SliderKind, Value: value * 100, Min: 0, Max: 100, Step: 1,
		Tooltip: "Drag to hold the scene at a moment on the canvas; let go and it plays on", Flex: absolute(0, *y, width, 24), OnEvent: func(ev fluidui.Event) {
			switch ev.Type {
			case fluidui.Change:
				if v, ok := ev.Value.(float64); ok {
					e.holdScene(pagesID, from, to, v/100)
				}
			case fluidui.Commit, fluidui.Blur:
				e.releaseScene()
			}
		}}
	*y += 34
	return []*fluidui.Widget{label, slider}
}

// scenePairs lists the pairs that fly between the two pages, each with what changes it.
func (e *Editor) scenePairs(parent string, node *viewdoc.Node, scene *viewdoc.MotionScene, from, to *viewdoc.Node, width float64, y *float64) []*fluidui.Widget {
	nodeID := node.ID
	defs := []*fluidui.Widget{{ID: sceneID + ":pairs", Parent: parent, Kind: fluidui.TextKind, Text: "Pairs", Size: 11, Weight: 600, Flex: absolute(0, *y+4, width, 18)}}
	*y += 26
	links := viewdoc.SceneLinks(scene, from, to)
	if len(links) == 0 {
		defs = append(defs, &fluidui.Widget{ID: sceneID + ":pairs:none", Parent: parent, Kind: fluidui.TextKind, Size: 12, Tone: fluidui.ToneMuted, Flex: absolute(0, *y, width, 34),
			Text: "Nothing on these pages pairs yet. Give two components the same scene key, or add a pair below."})
		*y += 42
	}
	fits := []fluidui.SelectOption{{Value: motionNone, Label: "Fit: auto"}}
	for _, fit := range []string{"stretch", "width", "position"} {
		fits = append(fits, fluidui.SelectOption{Value: fit, Label: "Fit: " + fit})
	}
	fades := []fluidui.SelectOption{{Value: motionNone, Label: "Fade: auto"}, {Value: "through", Label: "Through"}, {Value: "across", Label: "Cross"}}
	for i, l := range links {
		key := fmt.Sprintf("%s:pair:%d", sceneID, i)
		a, b := e.Document.Node(l.From), e.Document.Node(l.To)
		if a == nil || b == nil {
			continue
		}
		pairFrom, pairTo, reason := l.From, l.To, l.Reason
		head := &fluidui.Widget{ID: key + ":row", Parent: parent, Kind: fluidui.FlexKind, Flex: absolute(0, *y, width, 36)}
		head.Flex.Direction, head.Flex.AlignItems, head.Flex.Gap = fluidui.Row, fluidui.AlignCenter, 8
		names := &fluidui.Widget{ID: key + ":names", Parent: head.ID, Kind: fluidui.FlexKind, Flex: &fluidui.FlexStyle{Direction: fluidui.Column, Grow: 1, MinWidth: fluidui.Px(0), Height: fluidui.Px(36)}}
		defs = append(defs, head,
			&fluidui.Widget{ID: key + ":on", Parent: head.ID, Kind: fluidui.SwitchKind, Checked: !l.Off, Tooltip: "Fly this pair; off, each plays its page's effect",
				Flex: &fluidui.FlexStyle{Width: fluidui.Px(36), Height: fluidui.Px(20), NoShrink: true}, OnEvent: func(ev fluidui.Event) {
					if ev.Type == fluidui.Change {
						on, _ := ev.Value.(bool)
						e.setSceneLink(nodeID, pairFrom, pairTo, reason, "Pair", func(link *viewdoc.MotionSceneLink) { link.Off = !on })
					}
				}},
			names,
			&fluidui.Widget{ID: key + ":name", Parent: names.ID, Kind: fluidui.TextKind, Text: sceneNodeLabel(a), Size: 12, Truncate: true, Flex: &fluidui.FlexStyle{Height: fluidui.Px(18)}},
			&fluidui.Widget{ID: key + ":partner", Parent: names.ID, Kind: fluidui.TextKind, Text: "→ " + sceneNodeLabel(b) + " · " + sceneReasons[reason], Size: 11, Tone: fluidui.ToneMuted, Truncate: true,
				Tooltip: "Paired because of the " + sceneReasons[reason], Flex: &fluidui.FlexStyle{Height: fluidui.Px(16)}},
		)
		*y += 42 - 28
		*y += 28
		if l.Off {
			continue
		}
		var authored viewdoc.MotionSceneLink
		for _, link := range scene.Links {
			if link.From == l.From && link.To == l.To || link.From == l.To && link.To == l.From {
				authored = link
			}
		}
		controls := &fluidui.Widget{ID: key + ":controls", Parent: parent, Kind: fluidui.FlexKind, Flex: absolute(0, *y, width, 32)}
		controls.Flex.Direction, controls.Flex.Gap = fluidui.Row, 6
		choose := func(field, value, tip string, options []fluidui.SelectOption, apply func(*viewdoc.MotionSceneLink, string)) {
			choice := cmp.Or(value, motionNone)
			defs = append(defs, &fluidui.Widget{ID: key + ":" + field, Parent: controls.ID, Kind: fluidui.SelectKind, Choice: choice, Options: options, Tooltip: tip,
				Flex: &fluidui.FlexStyle{Grow: 1, Basis: fluidui.Px(0), Height: fluidui.Px(32)}, OnEvent: func(ev fluidui.Event) {
					if ev.Type == fluidui.Change {
						v := fmt.Sprint(ev.Value)
						if v == motionNone {
							v = ""
						}
						e.setSceneLink(nodeID, pairFrom, pairTo, reason, "Pair "+field, func(link *viewdoc.MotionSceneLink) { apply(link, v) })
					}
				}})
		}
		defs = append(defs, controls)
		choose("fit", authored.Fit, "How each fills the moving frame: auto keeps text its size and stretches a shape that barely changes", fits, func(link *viewdoc.MotionSceneLink, v string) { link.Fit = v })
		choose("fade", authored.Fade, "Through has the old one gone by halfway, so their contents never overlap; cross changes one into the other for as long as it moves. Auto fades through, and crosses text", fades, func(link *viewdoc.MotionSceneLink, v string) { link.Fade = v })
		e.motionField(controls.ID, nodeID, key+":delay", "Delay", trimNumber(authored.Delay), "0", "s", "Seconds before this pair starts to fly", &fluidui.FlexStyle{Width: fluidui.Px(76), Height: fluidui.Px(32), NoShrink: true},
			func(m *viewdoc.NodeMotion, v float64) {
				sceneLinkIn(m, pairFrom, pairTo, func(link *viewdoc.MotionSceneLink) { link.Delay = v })
				tidySceneLinks(m, reason)
			})
		if reason == "link" {
			defs = append(defs, &fluidui.Widget{ID: key + ":remove", Parent: controls.ID, Kind: fluidui.ButtonKind, Variant: fluidui.Ghost, Icons: fluidui.IconSlots{Leading: lucide.Trash},
				Tooltip: "Remove this pair", Flex: &fluidui.FlexStyle{Width: fluidui.Px(32), Height: fluidui.Px(32), NoShrink: true}, OnEvent: clicked(func() {
					e.setMotion(nodeID, "Remove pair", func(m *viewdoc.NodeMotion) {
						if m.Scene != nil {
							m.Scene.Links = slices.DeleteFunc(m.Scene.Links, func(link viewdoc.MotionSceneLink) bool {
								return link.From == pairFrom && link.To == pairTo || link.From == pairTo && link.To == pairFrom
							})
						}
						tidyScene(m)
					})
				})})
		}
		*y += 40
	}
	// Add a pair: a component on each page.
	used := map[string]bool{}
	for _, l := range links {
		if !l.Off {
			used[l.From], used[l.To] = true, true
		}
	}
	options := func(page *viewdoc.Node, prompt string) []fluidui.SelectOption {
		list := []fluidui.SelectOption{{Value: motionNone, Label: prompt}}
		page.Walk(func(n *viewdoc.Node) bool {
			if n != page && !used[n.ID] {
				list = append(list, fluidui.SelectOption{Value: n.ID, Label: sceneNodeLabel(n)})
			}
			return true
		})
		return list
	}
	add := &fluidui.Widget{ID: sceneID + ":add", Parent: parent, Kind: fluidui.FlexKind, Flex: absolute(0, *y, width, 32)}
	add.Flex.Direction, add.Flex.Gap = fluidui.Row, 6
	pick := e.scenePairPick
	defs = append(defs, add,
		&fluidui.Widget{ID: sceneID + ":add:from", Parent: add.ID, Kind: fluidui.SelectKind, Choice: cmp.Or(pick[0], motionNone), Options: options(from, "Pair a component on "+paneLabel(from)),
			Flex: &fluidui.FlexStyle{Grow: 1, Basis: fluidui.Px(0), Height: fluidui.Px(32)}, OnEvent: func(ev fluidui.Event) {
				if ev.Type == fluidui.Change {
					e.scenePairPick[0] = sceneChoice(ev.Value)
					e.addScenePair(nodeID)
				}
			}},
		&fluidui.Widget{ID: sceneID + ":add:to", Parent: add.ID, Kind: fluidui.SelectKind, Choice: cmp.Or(pick[1], motionNone), Options: options(to, "with one on "+paneLabel(to)),
			Flex: &fluidui.FlexStyle{Grow: 1, Basis: fluidui.Px(0), Height: fluidui.Px(32)}, OnEvent: func(ev fluidui.Event) {
				if ev.Type == fluidui.Change {
					e.scenePairPick[1] = sceneChoice(ev.Value)
					e.addScenePair(nodeID)
				}
			}},
	)
	*y += 40
	return defs
}

func sceneChoice(value any) string {
	v := fmt.Sprint(value)
	if v == motionNone {
		return ""
	}
	return v
}

// addScenePair adds the pair chosen in the two lists, once both are chosen.
func (e *Editor) addScenePair(pagesID string) {
	pick := e.scenePairPick
	if pick[0] == "" || pick[1] == "" {
		e.inspectorDirty = true
		return
	}
	e.scenePairPick = [2]string{}
	e.setMotion(pagesID, "Add pair", func(m *viewdoc.NodeMotion) {
		sceneLinkIn(m, pick[0], pick[1], func(*viewdoc.MotionSceneLink) {})
	})
}

// sceneParts lists the components that have an entrance of their own in the scene, and
// offers one for any other.
func (e *Editor) sceneParts(parent string, node *viewdoc.Node, scene *viewdoc.MotionScene, from, to *viewdoc.Node, width float64, y *float64) []*fluidui.Widget {
	nodeID := node.ID
	defs := []*fluidui.Widget{{ID: sceneID + ":parts", Parent: parent, Kind: fluidui.TextKind, Text: "Own entrances", Size: 11, Weight: 600, Flex: absolute(0, *y+4, width, 18),
		Tooltip: "A component here enters with its own effect and delay, rather than with its page or in a pair"}}
	*y += 26
	effects := []fluidui.SelectOption{}
	for _, name := range []string{"fade", "slide", "scale", "blur", "wipe", "iris", "dissolve", "pixelate", "ripple"} {
		effects = append(effects, fluidui.SelectOption{Value: name, Label: presetLabel(name)})
	}
	for i, part := range scene.Parts {
		n := e.Document.Node(part.ID)
		if n == nil {
			continue
		}
		key := fmt.Sprintf("%s:part:%d", sceneID, i)
		partID := part.ID
		defs = append(defs, &fluidui.Widget{ID: key + ":name", Parent: parent, Kind: fluidui.TextKind, Text: sceneNodeLabel(n), Size: 12, Flex: absolute(0, *y, width, 18)})
		*y += 22
		controls := &fluidui.Widget{ID: key + ":controls", Parent: parent, Kind: fluidui.FlexKind, Flex: absolute(0, *y, width, 32)}
		controls.Flex.Direction, controls.Flex.Gap = fluidui.Row, 6
		defs = append(defs, controls, &fluidui.Widget{ID: key + ":effect", Parent: controls.ID, Kind: fluidui.SelectKind, Choice: cmp.Or(part.Effect, "fade"), Options: effects,
			Flex: &fluidui.FlexStyle{Grow: 1, Basis: fluidui.Px(0), Height: fluidui.Px(32)}, OnEvent: func(ev fluidui.Event) {
				if ev.Type == fluidui.Change {
					v := fmt.Sprint(ev.Value)
					e.setMotion(nodeID, "Set entrance", func(m *viewdoc.NodeMotion) {
						scenePartIn(m, partID, func(p *viewdoc.MotionScenePart) { p.Effect = v })
					})
				}
			}})
		e.motionField(controls.ID, nodeID, key+":delay", "Delay", trimNumber(part.Delay), "0", "s", "Seconds after the scene starts", &fluidui.FlexStyle{Width: fluidui.Px(76), Height: fluidui.Px(32), NoShrink: true},
			func(m *viewdoc.NodeMotion, v float64) {
				scenePartIn(m, partID, func(p *viewdoc.MotionScenePart) { p.Delay = v })
			})
		defs = append(defs, &fluidui.Widget{ID: key + ":remove", Parent: controls.ID, Kind: fluidui.ButtonKind, Variant: fluidui.Ghost, Icons: fluidui.IconSlots{Leading: lucide.Trash},
			Tooltip: "It enters with its page again", Flex: &fluidui.FlexStyle{Width: fluidui.Px(32), Height: fluidui.Px(32), NoShrink: true}, OnEvent: clicked(func() {
				e.setMotion(nodeID, "Remove entrance", func(m *viewdoc.NodeMotion) {
					if m.Scene != nil {
						m.Scene.Parts = slices.DeleteFunc(m.Scene.Parts, func(p viewdoc.MotionScenePart) bool { return p.ID == partID })
					}
					tidyScene(m)
				})
			})})
		*y += 40
	}
	options := []fluidui.SelectOption{{Value: motionNone, Label: "Give a component its own entrance"}}
	for _, page := range []*viewdoc.Node{from, to} {
		options = append(options, fluidui.SelectOption{Kind: fluidui.MenuLabel, Label: paneLabel(page)})
		page.Walk(func(n *viewdoc.Node) bool {
			if n != page && !slices.ContainsFunc(scene.Parts, func(p viewdoc.MotionScenePart) bool { return p.ID == n.ID }) {
				options = append(options, fluidui.SelectOption{Value: n.ID, Label: sceneNodeLabel(n)})
			}
			return true
		})
	}
	defs = append(defs, &fluidui.Widget{ID: sceneID + ":parts:add", Parent: parent, Kind: fluidui.SelectKind, Choice: motionNone, Options: options, Flex: absolute(0, *y, width, 32),
		OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Change {
				if id := sceneChoice(ev.Value); id != "" {
					e.setMotion(nodeID, "Add entrance", func(m *viewdoc.NodeMotion) {
						scenePartIn(m, id, func(p *viewdoc.MotionScenePart) {
							if p.Effect == "" {
								p.Effect, p.Delay = "slide", .1
							}
						})
					})
				}
			}
		}})
	*y += 40
	return defs
}

// setSceneLink changes the link for a pair, adding it if there is none.
func (e *Editor) setSceneLink(pagesID, from, to, reason, label string, change func(*viewdoc.MotionSceneLink)) {
	e.setMotion(pagesID, "Set "+label, func(m *viewdoc.NodeMotion) {
		sceneLinkIn(m, from, to, change)
		tidySceneLinks(m, reason)
	})
}

// sceneLinkIn finds a pair's link, either way round, or adds one.
func sceneLinkIn(m *viewdoc.NodeMotion, from, to string, change func(*viewdoc.MotionSceneLink)) {
	if m.Scene == nil {
		m.Scene = &viewdoc.MotionScene{}
	}
	for i, link := range m.Scene.Links {
		if link.From == from && link.To == to || link.From == to && link.To == from {
			change(&m.Scene.Links[i])
			return
		}
	}
	m.Scene.Links = append(m.Scene.Links, viewdoc.MotionSceneLink{From: from, To: to})
	change(&m.Scene.Links[len(m.Scene.Links)-1])
}

// tidySceneLinks drops a link that no longer changes a suggested pair, so the file says
// only what differs from the suggestion. A link that adds a pair is the pair.
func tidySceneLinks(m *viewdoc.NodeMotion, reason string) {
	if m.Scene != nil && reason != "link" {
		m.Scene.Links = slices.DeleteFunc(m.Scene.Links, func(link viewdoc.MotionSceneLink) bool {
			return !link.Off && link.Fit == "" && link.Fade == "" && link.Delay == 0 && link.Transition == nil
		})
	}
	tidyScene(m)
}

func scenePartIn(m *viewdoc.NodeMotion, id string, change func(*viewdoc.MotionScenePart)) {
	if m.Scene == nil {
		m.Scene = &viewdoc.MotionScene{}
	}
	for i, part := range m.Scene.Parts {
		if part.ID == id {
			change(&m.Scene.Parts[i])
			return
		}
	}
	m.Scene.Parts = append(m.Scene.Parts, viewdoc.MotionScenePart{ID: id})
	change(&m.Scene.Parts[len(m.Scene.Parts)-1])
}

// tidyScene takes away a scene with nothing left in it, and timing that says nothing.
func tidyScene(m *viewdoc.NodeMotion) {
	s := m.Scene
	if s == nil {
		return
	}
	if s.Transition != nil && *s.Transition == (viewdoc.MotionTiming{}) {
		s.Transition = nil
	}
	if s.Effect == "" && s.Distance == 0 && s.Angle == 0 && s.Scale == 0 && s.Blur == 0 && s.Transition == nil && !s.NoMorph && len(s.Links) == 0 && len(s.Parts) == 0 {
		m.Scene = nil
	}
}

// componentSceneWidgets is a component's own part in the scenes of the pages node it is
// on: what it pairs with on each other page, and a key to pair it by.
func (e *Editor) componentSceneWidgets(parent string, node, pages, page *viewdoc.Node, motion *viewdoc.NodeMotion, width float64, y *float64) []*fluidui.Widget {
	nodeID, pagesID := node.ID, pages.ID
	defs := []*fluidui.Widget{{ID: sceneID + ":mine", Parent: parent, Kind: fluidui.TextKind, Text: "In the scene", Size: 11, Weight: 600, Flex: absolute(0, *y+4, width, 18)}}
	*y += 26
	pagesMotion, _ := pages.Motion()
	var scene *viewdoc.MotionScene
	if pagesMotion != nil {
		scene = pagesMotion.Scene
	}
	for i, other := range viewdoc.Panes(pages) {
		if other == page {
			continue
		}
		text := "Enters with " + paneLabel(other) + "’s page"
		for _, l := range viewdoc.SceneLinks(scene, page, other) {
			if l.From != nodeID {
				continue
			}
			if partner := e.Document.Node(l.To); partner != nil {
				text = "Flies to " + sceneNodeLabel(partner) + " on " + paneLabel(other) + " (" + sceneReasons[l.Reason] + ")"
				if l.Off {
					text = "Would fly to " + sceneNodeLabel(partner) + " on " + paneLabel(other) + ", but the pair is off"
				}
			}
		}
		defs = append(defs, &fluidui.Widget{ID: fmt.Sprintf("%s:mine:%d", sceneID, i), Parent: parent, Kind: fluidui.TextKind, Text: text, Size: 12, Flex: absolute(0, *y, width, 34)})
		*y += 38
	}
	key := &fluidui.Widget{ID: sceneID + ":key", Parent: parent, Kind: fluidui.InputKind, Text: motion.SceneKey, Placeholder: "Scene key", Flex: absolute(0, *y, width, 32),
		Tooltip: "Components with the same key on two pages fly from one to the other", Disabled: e.Document.IsLocked(nodeID), OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Commit || ev.Type == fluidui.Blur {
				if v := fmt.Sprint(ev.Value); v != motion.SceneKey {
					e.setMotion(nodeID, "Set scene key", func(m *viewdoc.NodeMotion) { m.SceneKey = v })
				}
			}
		}}
	*y += 40
	edit := &fluidui.Widget{ID: sceneID + ":open", Parent: parent, Kind: fluidui.ButtonKind, Text: "Edit the scene", Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.Layers},
		Tooltip: "Select the pages node, where the whole scene is", Flex: absolute(0, *y, width, 30), OnEvent: clicked(func() { e.selectNode(pagesID) })}
	*y += 38
	return append(defs, key, edit)
}

// pageSceneWidgets is what a page of a pages node offers: the way to its scene.
func (e *Editor) pageSceneWidgets(parent string, pages *viewdoc.Node, width float64, y *float64) []*fluidui.Widget {
	pagesID := pages.ID
	defs := []*fluidui.Widget{
		{ID: sceneID + ":page", Parent: parent, Kind: fluidui.TextKind, Text: "This is a page of a pages node. Its scene says how it moves to and from the others.", Size: 12, Tone: fluidui.ToneMuted, Flex: absolute(0, *y, width, 34)},
		{ID: sceneID + ":open", Parent: parent, Kind: fluidui.ButtonKind, Text: "Edit the scene", Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.Layers},
			Tooltip: "Select the pages node, where the whole scene is", Flex: absolute(0, *y+40, width, 30), OnEvent: clicked(func() { e.selectNode(pagesID) })},
	}
	*y += 78
	return defs
}

// scenePage is the pages node a node is on, and the page, if it is on one.
func (e *Editor) scenePage(id string) (pages, page *viewdoc.Node) {
	for at := id; ; {
		parent := e.Document.Parent(at)
		if parent == nil {
			return nil, nil
		}
		if parent.Type == viewdoc.PagesType {
			return parent, e.Document.Node(at)
		}
		at = parent.ID
	}
}

// playScene plays a pages node's scene on the canvas from one page to another. The canvas
// first shows the page it starts from; tickScene starts it once it does.
func (e *Editor) playScene(pagesID, from, to string, hold float64) {
	if e.UI.ReducedMotion {
		e.Status = "Nothing plays while the system asks for reduced motion"
		return
	}
	if e.designPanes == nil {
		e.designPanes = map[string]string{}
	}
	e.designPanes[pagesID] = from
	e.scenePreview = &scenePreview{pages: pagesID, from: from, to: to, hold: hold}
	e.sceneDirty = true
}

// holdScene holds the scene at a share of its length, starting it if need be.
func (e *Editor) holdScene(pagesID, from, to string, at float64) {
	p := e.scenePreview
	if p == nil || p.pages != pagesID || p.from != from || p.to != to || !e.UI.ScenePlaying(viewdoc.WidgetID(pagesID)) && p.started {
		e.playScene(pagesID, from, to, at)
		return
	}
	p.hold = at
	if p.started {
		e.seekScene(p)
	}
}

func (e *Editor) seekScene(p *scenePreview) {
	container := viewdoc.WidgetID(p.pages)
	if length, ok := e.UI.SceneLength(container); ok {
		_, _ = e.UI.SeekScene(container, p.hold*length)
	}
}

// releaseScene lets a scene the scrub bar holds play on to its end.
func (e *Editor) releaseScene() {
	p := e.scenePreview
	if p == nil || p.hold < 0 {
		return
	}
	p.hold = -1
	if p.started {
		_, _ = e.UI.SeekScene(viewdoc.WidgetID(p.pages), -1)
	}
}

// tickScene starts a scene once the canvas shows its first page, and when it ends,
// leaves the canvas on the page it ended on.
func (e *Editor) tickScene() bool {
	p := e.scenePreview
	if p == nil || e.sceneDirty {
		return false
	}
	pages := e.Document.Node(p.pages)
	if pages == nil {
		e.scenePreview = nil
		return false
	}
	container := viewdoc.WidgetID(p.pages)
	if p.hold >= 0 && e.Document.Selected != p.pages {
		e.releaseScene() // the scene is no longer what is being looked at
	}
	if !p.started {
		p.started = true
		motion, _ := pages.Motion()
		var scene *viewdoc.MotionScene
		if motion != nil {
			scene = motion.Scene
		}
		from, to := e.Document.Node(p.from), e.Document.Node(p.to)
		if from == nil || to == nil {
			e.scenePreview = nil
			return false
		}
		spec := scene.Between(from, to)
		e.report(e.UI.ShowScene(container, viewdoc.WidgetID(p.to), &spec))
		if p.hold >= 0 {
			e.seekScene(p)
		}
		return true
	}
	if e.UI.ScenePlaying(container) {
		return false
	}
	// It ended: the canvas stays on the page it ended on, with hits for that page.
	e.scenePreview = nil
	e.designPanes[p.pages] = p.to
	e.sceneDirty = true
	return true
}
