// Package app is the counter's window-independent model and shared interaction
// scenario. Both the headless test and the live GPU host use this exact tree.
package app

import (
	"fmt"

	"github.com/wailsapp/wails/v3/internal/fluidui/binding"
	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/internal/fluidui/reactive"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const Width, Height = 640, 420

type Counter struct {
	UI         *fluidui.UI
	Scope      *reactive.Scope
	Count      *reactive.Signal[int]
	Name       *reactive.Signal[string]
	Invalidate func()
}

func New() (*Counter, error) {
	c := &Counter{UI: fluidui.NewUI(), Scope: reactive.New()}
	c.UI.SetSkin(borealis.Skin())
	c.Count = reactive.NewSignal(c.Scope, 0)
	c.Name = reactive.NewSignal(c.Scope, "")
	root := fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Column, Gap: 16, Padding: fluidui.AllEdges(28),
	},
		fluidui.NewText("A small, reactive workspace", fluidui.TextProps{Truncate: true}).ID("title"),
		fluidui.Text("One model updates the count and its derived summary.").ID("hint").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}),
		fluidui.NewInput(fluidui.InputProps{Placeholder: "Workspace name", OnChange: c.Name.Set}).ID("name").WithFlex(fluidui.FlexStyle{Height: fluidui.Px(36), NoShrink: true}),
		fluidui.NewText("", fluidui.TextProps{Truncate: true}).ID("count"),
		fluidui.NewText("", fluidui.TextProps{Truncate: true}).ID("summary"),
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 12, Height: fluidui.Px(36), NoShrink: true},
			fluidui.NewButton("Add one", fluidui.ButtonProps{OnClick: func() { c.Count.Update(func(n int) int { return n + 1 }) }}).ID("increment").WithFlex(fluidui.FlexStyle{Width: fluidui.Px(112), Height: fluidui.Px(36), NoShrink: true}),
			fluidui.NewButton("Reset", fluidui.ButtonProps{Variant: fluidui.Secondary, OnClick: func() { c.Count.Set(0) }}).ID("reset").WithFlex(fluidui.FlexStyle{Width: fluidui.Px(112), Height: fluidui.Px(36), NoShrink: true}),
		).ID("actions"),
	).ID("app")
	if err := c.UI.AddTree(root); err != nil {
		c.Scope.Dispose()
		return nil, err
	}
	summary := reactive.NewMemo(c.Scope, func() string {
		name := c.Name.Get()
		if name == "" {
			name = "Untitled"
		}
		return fmt.Sprintf("%s · doubled: %d", name, c.Count.Get()*2)
	})
	values := []struct {
		id   string
		read func() string
	}{
		{"count", func() string { return fmt.Sprintf("Count: %d", c.Count.Get()) }},
		{"summary", summary.Get},
	}
	for _, value := range values {
		if _, err := binding.Text(c.Scope, c.UI, value.id, c.invalidate, value.read); err != nil {
			c.Scope.Dispose()
			return nil, err
		}
	}
	return c, nil
}

func (c *Counter) invalidate() {
	if c.Invalidate != nil {
		c.Invalidate()
	}
}

// Settle supplies the headless driver's update and viewport boundary. The live
// host instead gives Scope to Game.Reactive and measures text with its renderer.
func (c *Counter) Settle() error {
	c.Scope.Flush()
	return c.UI.Layout(fluidui.Rect{W: Width, H: Height})
}
