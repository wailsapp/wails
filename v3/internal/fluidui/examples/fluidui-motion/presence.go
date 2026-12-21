package main

import (
	"fmt"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/animations"
)

type presenceLab struct {
	app  *app
	next int
	ids  []string
}

func newPresenceLab(a *app) *presenceLab { return &presenceLab{app: a} }

func (p *presenceLab) section() fluidui.Element {
	list := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 7}).ID("presence-list")
	buttons := row("presence-buttons",
		fluidui.Button("Add item").ID("presence-add").OnClick(func() { p.add() }),
		fluidui.Button("Remove last").ID("presence-remove").OnClick(func() { p.removeLast() }),
		fluidui.Button("Reset list").ID("presence-reset").OnClick(func() { p.reset() }),
	)
	count := fluidui.Text("0 toast rows").ID("presence-count").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true})
	return p.app.sectionElement("presence-panel", "Presence and exits", "RemoveAnimated keeps an exiting subtree painted but inert, then detaches it. AddChildTree mounts new rows under the live list.", buttons, list, count)
}

func (p *presenceLab) reset() {
	for _, id := range append([]string{}, p.ids...) {
		_ = p.app.ui.Remove(id)
	}
	p.ids = nil
	for i := 0; i < 3; i++ {
		p.add()
	}
}

func (p *presenceLab) add() {
	id := fmt.Sprintf("presence-row-%d", p.next)
	p.next++
	row := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Row, Gap: 10, Height: fluidui.Px(42), Padding: fluidui.AllEdges(8), NoShrink: true},
		fluidui.NewText(fmt.Sprintf("Toast %02d · mounted with a spring, exits with a wipe of opacity.", p.next), fluidui.TextProps{Truncate: true}).ID(id+"::copy"),
		fluidui.Button("Remove").ID(id+"::remove").OnClick(func() { p.dismiss(id) }),
	).ID(id)
	row.Widget.Motion = &fluidui.MotionSpec{
		Initial:    animations.NewProps().WithOpacity(0).WithY(-10),
		Animate:    animations.NewProps().WithOpacity(1),
		Exit:       animations.NewProps().WithOpacity(0).WithX(24),
		Transition: animations.SpringTransition(animations.SpringStiff()),
	}
	row.Widget.Flex.Grow = 1
	if err := p.app.ui.AddChildTree("presence-list", row); err != nil {
		p.app.setStatus(err.Error())
		return
	}
	p.ids = append(p.ids, id)
	p.sync()
}

func (p *presenceLab) removeLast() {
	if len(p.ids) == 0 {
		return
	}
	p.dismiss(p.ids[len(p.ids)-1])
}

func (p *presenceLab) dismiss(id string) {
	for i, existing := range p.ids {
		if existing != id {
			continue
		}
		p.ids = append(p.ids[:i], p.ids[i+1:]...)
		if err := p.app.ui.RemoveAnimated(id); err != nil {
			p.app.setStatus(err.Error())
		}
		p.sync()
		return
	}
}

func (p *presenceLab) sync() {
	if count, ok := p.app.ui.Lookup("presence-count"); ok {
		count.Text = fmt.Sprintf("%d toast rows · exiting rows stay painted but inert", len(p.ids))
	}
}
