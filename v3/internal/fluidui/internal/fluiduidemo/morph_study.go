package fluiduidemo

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/internal/fluidui/transitioneditor"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// NewMorphs puts the combining controls front and centre for manual inspection.
func NewMorphs(dark bool) (*Demo, error) {
	d := &Demo{UI: fluidui.NewUI(), Dark: dark}
	d.UI.SetSkin(borealis.Skin())
	d.UI.Motion = borealis.Skin().Motion()
	motion := fluidui.NewSwitch("morphs-animations", fluidui.SwitchProps{Checked: true, OnChange: func(on bool) { d.UI.ReducedMotion = !on }})
	appearance := fluidui.NewButton("morphs-theme", "Appearance", fluidui.ButtonProps{Variant: fluidui.Ghost, OnClick: func() { d.setDark(!d.Dark) }})
	toolbar := fluidui.NewFlex("morphs-toolbar", fluidui.FlexStyle{Height: fluidui.Px(56), NoShrink: true, Padding: fluidui.Edges{Left: 24, Right: 24}, Gap: 12, AlignItems: fluidui.AlignCenter},
		studioText("morphs-brand", "Borealis", 17, 600, false), studioText("morphs-subtitle", "Control morphs", 12, 400, true).WithFlex(fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(0)}),
		dynamicOption("morphs-motion", "Animations", motion), appearance)
	toolbar.Widget.Paint = studyFlatSurface
	structural, register := StructuralMorphSample(d.UI, d.status)
	content := fluidui.NewFlex("morphs-content", fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Percent(100), MaxWidth: fluidui.Px(880), Padding: fluidui.AllEdges(32), Gap: 24, NoShrink: true},
		controlMorphExample(d, "morph-demo"), SharedMorphSample(d.UI, d.status), structural)
	board := fluidui.NewFlex("morphs-board", fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Percent(100), AlignItems: fluidui.AlignCenter}, content)
	scroll := fluidui.NewScrollArea("morphs-scroll", fluidui.ScrollAreaProps{}, board).WithFlex(fluidui.FlexStyle{Grow: 1, MinHeight: fluidui.Px(0), MinWidth: fluidui.Px(0)})
	editor := transitioneditor.New("morph-editor", transitioneditor.Options{Animations: true, Theme: func() fluidui.Theme { return ApplicationTheme(d.Dark) }})
	inspector := fluidui.NewScrollArea("morphs-inspector", fluidui.ScrollAreaProps{}, editor.Element()).WithFlex(fluidui.FlexStyle{Width: fluidui.Px(300), NoShrink: true, MinHeight: fluidui.Px(0)})
	inspector.Widget.ScrollArea = &fluidui.ScrollAreaOptions{RequireChildScrollFocus: true}
	body := fluidui.NewFlex("morphs-body", fluidui.FlexStyle{Grow: 1, MinHeight: fluidui.Px(0), MinWidth: fluidui.Px(0)}, scroll, inspector)
	status := studioText("morphs-status", "Select layers → edit together → split. Values remain yours.", 12, 400, true)
	d.message = status.Widget
	footer := fluidui.NewFlex("morphs-footer", fluidui.FlexStyle{Height: fluidui.Px(32), Padding: fluidui.Edges{Left: 24, Right: 24}, NoShrink: true, AlignItems: fluidui.AlignCenter}, status)
	footer.Widget.Paint = studyFlatSurface
	root := fluidui.NewFlex("morphs-root", fluidui.FlexStyle{Direction: fluidui.Column}, toolbar, body, footer)
	root.Widget.Paint = paintRoot
	root.Widget.OnStep = func(app *fluidui.UI, _ *fluidui.Widget) bool {
		motion.Widget.Checked = !app.ReducedMotion
		return false
	}
	root.Widget.OnStepPending = func() bool { return false }
	if err := d.UI.AddTree(root); err != nil {
		return nil, err
	}
	if err := register(); err != nil {
		return nil, err
	}
	if err := editor.Attach(d.UI, "morphs-content"); err != nil {
		return nil, err
	}
	editor.SetTarget("structure-scene")
	editor.SetPropertiesVisible(true)
	return d, nil
}
