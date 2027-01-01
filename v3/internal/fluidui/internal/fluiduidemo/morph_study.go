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
	motion := fluidui.NewSwitch(fluidui.SwitchProps{Checked: true, OnChange: func(on bool) { d.UI.ReducedMotion = !on }}).ID("morphs-animations")
	appearance := fluidui.NewButton("Appearance", fluidui.ButtonProps{Variant: fluidui.Ghost, OnClick: func() { d.setDark(!d.Dark) }}).ID("morphs-theme")
	toolbar := fluidui.NewFlex(fluidui.FlexStyle{Height: fluidui.Px(56), NoShrink: true, Padding: fluidui.Edges{Left: 24, Right: 24}, Gap: 12, AlignItems: fluidui.AlignCenter},
		studioText("morphs-brand", "Borealis", 17, 600, false), studioText("morphs-subtitle", "Control morphs", 12, 400, true).WithFlex(fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(0)}),
		dynamicOption("morphs-motion", "Animations", motion), appearance).ID("morphs-toolbar")
	toolbar.Widget.Paint = studyFlatSurface
	structural, register := StructuralMorphSample(d.UI, d.status)
	content := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Percent(100), MaxWidth: fluidui.Px(880), Padding: fluidui.AllEdges(32), Gap: 24, NoShrink: true},
		controlMorphExample(d, "morph-demo"), SharedMorphSample(d.UI, d.status), structural).ID("morphs-content")
	board := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Percent(100), AlignItems: fluidui.AlignCenter}, content).ID("morphs-board")
	scroll := fluidui.NewScrollArea(fluidui.ScrollAreaProps{}, board).ID("morphs-scroll").WithFlex(fluidui.FlexStyle{Grow: 1, MinHeight: fluidui.Px(0), MinWidth: fluidui.Px(0)})
	editor := transitioneditor.New("morph-editor", transitioneditor.Options{Animations: true, Theme: func() fluidui.Theme { return ApplicationTheme(d.Dark) }})
	inspector := fluidui.NewScrollArea(fluidui.ScrollAreaProps{}, editor.Element()).ID("morphs-inspector").WithFlex(fluidui.FlexStyle{Width: fluidui.Px(300), NoShrink: true, MinHeight: fluidui.Px(0)})
	inspector.Widget.ScrollArea = &fluidui.ScrollAreaOptions{RequireChildScrollFocus: true}
	body := fluidui.NewFlex(fluidui.FlexStyle{Grow: 1, MinHeight: fluidui.Px(0), MinWidth: fluidui.Px(0)}, scroll, inspector).ID("morphs-body")
	status := studioText("morphs-status", "Select layers → edit together → split. Values remain yours.", 12, 400, true)
	d.message = status.Widget
	footer := fluidui.NewFlex(fluidui.FlexStyle{Height: fluidui.Px(32), Padding: fluidui.Edges{Left: 24, Right: 24}, NoShrink: true, AlignItems: fluidui.AlignCenter}, status).ID("morphs-footer")
	footer.Widget.Paint = studyFlatSurface
	root := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column}, toolbar, body, footer).ID("morphs-root")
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
