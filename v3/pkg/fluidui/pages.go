package fluidui

import (
	"errors"
	"fmt"
	"slices"
)

// pagesSpec is what Page collects for Pages to build.
type pagesSpec struct {
	values []string
	bodies [][]Element
	scenes pageScenes
}

// pageScenes are the scene transitions of a Pages: one for any change, and some for
// a particular two pages.
type pageScenes struct {
	all     *SceneTransition
	between map[[2]string]*SceneTransition
}

func (s pageScenes) between2(a, b string) *SceneTransition {
	if t := s.between[[2]string{a, b}]; t != nil {
		return t
	}
	if t := s.between[[2]string{b, a}]; t != nil {
		return t
	}
	return s.all
}

// pagesView shows one page at a time.
type pagesView struct {
	values  []string
	pages   []*Widget
	current int
	// focus is what had focus in each page when it was left.
	focus  map[string]string
	id     string
	scenes pageScenes
}

// Pages shows one of its pages, the one r names, and keeps the others mounted and
// hidden: what the user typed, chose or scrolled to is there when they come back,
// and focus returns to where it was. r is usually a Nav, for history:
//
//	nav := fluidui.NewNav("notes")
//	fluidui.Pages(nav).Page("notes", notes).Page("settings", settings)
//
// An empty value shows the first page. A value that names no page is reported as a
// failed action, and the page stays as it was.
func Pages(r Ref[string]) Element {
	return idPages(placeholderID(), r)
}

// idPages is Pages with the ID it is given.
func idPages(id string, r Ref[string]) Element {
	spec := &pagesSpec{}
	e := shell(id, FlexKind, nil, nil)
	e.spec = spec
	e.build = func(s Element) Element {
		id := s.Widget.ID
		if r == nil || len(spec.values) == 0 {
			return failedElement(id, errors.New("pages need a Ref and at least one page"))
		}
		view := &pagesView{values: spec.values, current: -1, focus: map[string]string{}, id: id, scenes: spec.scenes}
		root := idFlexColumn(id).Width(Percent(100)).Grow(1).MinHeight(Px(0))
		for i, value := range spec.values {
			page := idFlexColumn(id+"::"+value, spec.bodies[i]...).Width(Percent(100)).Grow(1).MinHeight(Px(0))
			page.Widget.Hidden = true
			view.pages = append(view.pages, page.Widget)
			root.Children = append(root.Children, page)
		}
		return mounted(root, view, nil, func(ui *UI) error {
			_, err := Bind(ui, id, r, Target[string]{Name: "page", OneWay: true, Apply: func(ui *UI, _ *Widget, value string) error {
				return view.show(ui, value)
			}})
			return err
		})
	}
	return e
}

// Scene moves between pages with a scene: the pages play its effect, and a
// component on one page flies to its counterpart on the other. Without it a page
// changes at once.
//
//	fluidui.Pages(nav).Scene(fluidui.SceneTransition{Effect: fluidui.TransitionSlide}).
//		Page("home", home).Page("projects", projects)
func (e Element) Scene(scene SceneTransition) Element {
	if spec, ok := e.spec.(*pagesSpec); ok {
		spec.scenes.all = &scene
	}
	return e
}

// SceneBetween is the scene for moving between two particular pages, either way.
// It takes the place of Scene's for them.
func (e Element) SceneBetween(a, b string, scene SceneTransition) Element {
	if spec, ok := e.spec.(*pagesSpec); ok {
		if spec.scenes.between == nil {
			spec.scenes.between = map[[2]string]*SceneTransition{}
		}
		spec.scenes.between[[2]string{a, b}] = &scene
	}
	return e
}

// Page adds a page to Pages. value is what the Ref holds to show it.
func (e Element) Page(value string, children ...Element) Element {
	if spec, ok := e.spec.(*pagesSpec); ok {
		spec.values = append(spec.values, value)
		spec.bodies = append(spec.bodies, children)
	}
	return e
}

func (p *pagesView) show(view *UI, value string) error {
	next := 0
	if value != "" {
		next = slices.Index(p.values, value)
	}
	if next < 0 {
		return fmt.Errorf("there is no page %q", value)
	}
	if next == p.current {
		return nil
	}
	refocus := p.focus[p.values[next]]
	if p.current >= 0 {
		left := p.pages[p.current]
		if focused := view.byID[view.focused]; focused != nil && view.descendant(focused, left.ID) {
			p.focus[p.values[p.current]] = view.focused
			view.setFocus(nil, view.focusVisible)
		}
	}
	var scene *SceneTransition
	if p.current >= 0 {
		scene = p.scenes.between2(p.values[p.current], p.values[next])
	}
	if err := view.ShowScene(p.id, p.pages[next].ID, scene); err != nil {
		return err
	}
	p.current = next
	if refocus != "" {
		view.RestoreFocus(refocus)
	}
	return nil
}
