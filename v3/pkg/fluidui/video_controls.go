package fluidui

import (
	"fmt"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
	"github.com/wailsapp/wails/v3/pkg/fluidui/media"
)

// Mount adds and binds the component in one operation. root supplies its ID,
// parent and layout; the component uses a column flex layout. On validation
// failure the UI, root definition and previous binding remain unchanged.
func (v *Video) Mount(ui *UI, root *Widget) error {
	if v.closed {
		return media.ErrClosed
	}
	if ui == nil || root == nil || root.ID == "" || root.Kind != "" && root.Kind != FlexKind {
		return fmt.Errorf("video mount requires a UI and a named flex root")
	}
	previousID, previousControls := v.rootID, v.controls
	widgets := v.Widgets(root.ID, root.Parent)
	skinRoot := *widgets[0]
	layout := *widgets[0].Flex
	if root.Flex != nil {
		layout = *root.Flex
		layout.Direction = Column
	}
	*widgets[0] = *root
	widgets[0].Kind, widgets[0].Flex = FlexKind, &layout
	if v.options.Skin == VideoSkinFloating {
		if widgets[0].OnKey == nil {
			widgets[0].OnKey = skinRoot.OnKey
		}
		if widgets[0].Theme == nil {
			widgets[0].Theme = skinRoot.Theme
		}
		widgets[0].component = skinRoot.component
		if widgets[0].Accessibility == nil {
			widgets[0].Accessibility = skinRoot.Accessibility
		}
	}
	if err := ui.AddWidgets(widgets...); err != nil {
		v.rootID, v.controls = previousID, previousControls
		return err
	}
	return v.Bind(ui)
}

// Widgets returns one mountable video tree. Position/size the root before
// AddTree, then call Bind so playback updates the mounted copies. Mount combines
// those steps for ordinary use. A Video owns one control tree; other views need
// another Video.
// Controls use standard focus, keyboard, tooltip and slider behaviour.
func (v *Video) Widgets(id, parent string) []*Widget {
	if v.options.Skin == VideoSkinFloating {
		return v.floatingWidgets(id, parent)
	}
	v.rootID = id
	v.controls = make(map[string]*Widget)
	widgets := []*Widget{
		{ID: id, Parent: parent, Kind: FlexKind, Flex: &FlexStyle{Direction: Column, Gap: 8}},
		{ID: id + ":picture", Parent: id, Kind: CustomKind, Paint: v.Paint, Flex: &FlexStyle{Grow: 1, Basis: Px(0), MinHeight: Px(60)}},
	}
	if v.options.Controls == 0 {
		return widgets
	}
	bar := id + ":controls"
	widgets = append(widgets, &Widget{ID: bar, Parent: id, Kind: FlexKind, Flex: &FlexStyle{Direction: Row, AlignItems: AlignCenter, Gap: 10, Height: Px(36), NoShrink: true}})
	add := func(name string, w *Widget) {
		w.ID, w.Parent = id+":"+name, bar
		v.controls[name] = w
		widgets = append(widgets, w)
	}
	if v.options.Controls&VideoPlayPause != 0 {
		add("play", videoButton(lucide.Play, "Play video", v.togglePlayback))
	}
	if v.options.Controls&VideoTimeline != 0 {
		add("timeline", &Widget{Kind: SliderKind, Min: 0, Max: 1, Step: .001, Tooltip: "Video position", Flex: &FlexStyle{Grow: 1, Basis: Px(0), MinWidth: Px(40), Height: Px(32)}, OnEvent: func(e Event) {
			if position, ok := e.Value.(float64); e.Type == Change && ok && v.state.Duration > 0 {
				v.report(v.player.Seek(time.Duration(min(1, max(0, position)) * float64(v.state.Duration))))
			}
		}})
	}
	if v.options.Controls&VideoTime != 0 {
		add("time", &Widget{Kind: TextKind, Size: 12, Flex: &FlexStyle{Width: Px(108), Height: Px(32), NoShrink: true}})
	}
	if v.options.Controls&VideoMute != 0 {
		add("mute", videoButton(lucide.Volume2, "Mute video", func() {
			v.report(v.player.SetMuted(!v.player.State().Muted))
			v.state = v.player.State()
			v.syncControls()
		}))
	}
	if v.options.Controls&VideoVolume != 0 {
		add("volume", &Widget{Kind: SliderKind, Min: 0, Max: 1, Step: .01, Tooltip: "Video volume", Flex: &FlexStyle{Width: Px(88), Height: Px(32), NoShrink: true}, OnEvent: func(e Event) {
			if volume, ok := e.Value.(float64); e.Type == Change && ok {
				v.report(v.player.SetVolume(volume))
			}
		}})
	}
	if v.options.Controls&VideoFullscreen != 0 {
		w := videoButton(lucide.Maximize, "Fullscreen video", func() {
			if v.options.Fullscreen != nil {
				v.options.Fullscreen()
			}
		})
		w.Disabled = v.options.Fullscreen == nil
		add("fullscreen", w)
	}
	v.syncControls()
	return widgets
}

func videoButton(icon lucide.Icon, tooltip string, action func()) *Widget {
	return &Widget{Kind: ButtonKind, Variant: Ghost, Icons: IconSlots{Leading: icon}, Tooltip: tooltip, Flex: &FlexStyle{Width: Px(36), Height: Px(36), NoShrink: true}, OnEvent: func(e Event) {
		if e.Type == Click {
			action()
		}
	}}
}

// Bind connects state updates to widget records copied by AddTree or Replace.
// Call again after replacing the tree. Validation leaves an existing binding intact.
func (v *Video) Bind(ui *UI) error {
	if ui == nil || v.rootID == "" || ui.byID[v.rootID+":picture"] == nil {
		return fmt.Errorf("video widget tree is not mounted")
	}
	controls := make(map[string]*Widget, len(v.controls))
	for name, definition := range v.controls {
		w := ui.byID[definition.ID]
		if w == nil || w.Kind != definition.Kind {
			return fmt.Errorf("video control %q is not mounted", definition.ID)
		}
		controls[name] = w
	}
	v.controls = controls
	v.ui = ui
	v.syncControls()
	return nil
}
