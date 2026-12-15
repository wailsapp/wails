package fluidui

import (
	"fmt"
	"image/color"
	"strconv"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
	"github.com/wailsapp/wails/v3/pkg/fluidui/media"
)

// The floating skin is a native adaptation of Video.js 10's default video
// layout and hotkeys. Provenance and feature mapping: docs/video-player-port.md.
func (v *Video) floatingWidgets(id, parent string) []*Widget {
	v.rootID = id
	v.controls = make(map[string]*Widget)
	palette := NeutralDark()
	palette.Foreground = RGB(0xffffff)
	palette.Primary = RGB(0xffffff)
	palette.PrimaryForeground = RGB(0x15161a)
	palette.Ring = RGB(0xffffff)
	root := &Widget{ID: id, Parent: parent, Kind: FlexKind, Theme: &palette, Flex: &FlexStyle{Direction: Column}, OnKey: v.skinKey, Accessibility: &AccessibilityOptions{Role: AccessibilityGroup, Label: &v.options.Title}}
	root.component = &componentHooks{afterLayout: func(u *UI, w *Widget) {
		padding := flexStyle(w).Padding
		v.layoutSkin(w.Bounds.W - padding.Left - padding.Right)
		if bar := v.controls["bar"]; bar != nil {
			bar.Flex.Left = Px(padding.Left + 12)
			bar.Flex.Right = Px(padding.Right + 12)
			bar.Flex.Bottom = Px(padding.Bottom + 12)
			u.placeAbsolute(bar, w)
			u.layoutFlex(bar)
		}
	}}
	picture := &Widget{ID: id + ":picture", Parent: id, Kind: CustomKind, Paint: v.Paint, Flex: &FlexStyle{Grow: 1, Basis: Px(0), MinHeight: Px(60)}, OnKey: v.skinKey, OnPointer: func(e PointerEvent) bool {
		if v.closed {
			return true
		}
		v.showSkin()
		if e.Phase == PointerRelease && e.Bounds.Contains(e.X, e.Y) {
			v.togglePlayback()
		}
		return true
	}, Accessibility: &AccessibilityOptions{Role: AccessibilityButton, Label: videoLabel("Play or pause video")}}
	widgets := []*Widget{root, picture}
	if v.options.Controls == 0 {
		root.OnKey = nil
		picture.OnPointer, picture.OnKey, picture.Accessibility = nil, nil, nil
		return widgets
	}
	add := func(name, parent string, w *Widget) {
		w.ID = id + ":" + name
		w.Parent = parent
		v.controls[name] = w
		widgets = append(widgets, w)
	}
	barID := id + ":controls"
	add("bar", id, &Widget{ID: barID, Kind: FlexKind, Flex: &FlexStyle{Direction: Row, AlignItems: AlignCenter, Gap: 4, Padding: AllEdges(6), Position: Absolute, Left: Px(12), Right: Px(12), Bottom: Px(12), Height: Px(56)}, Paint: func(r *Renderer, b Rect) {
		r.LiquidGlass(b, GlassOptions{Radius: 14, Thickness: 2, BevelRadius: 1, Tint: color.NRGBA{R: 20, G: 22, B: 28, A: 215}, ReducedTransparency: v.options.ReducedTransparency})
		r.Border(b, 14, 1, color.NRGBA{R: 255, G: 255, B: 255, A: 35})
	}})
	// The map key is descriptive while the ID remains stable for hosting code.
	v.controls["bar"].ID = barID
	button := func(name string, icon lucide.Icon, label string, action func()) {
		w := videoButton(icon, label, func() { v.showSkin(); action() })
		w.Flex.Width, w.Flex.Height = Px(44), Px(44)
		w.PaintControl = paintVideoControl
		w.Accessibility = &AccessibilityOptions{Label: videoLabel(label)}
		add(name, barID, w)
	}
	if v.options.Controls&VideoPlayPause != 0 {
		button("play", lucide.Play, "Play video", v.togglePlayback)
	}
	if v.options.Controls&VideoMute != 0 {
		button("mute", lucide.Volume2, "Mute video", func() {
			v.report(v.player.SetMuted(!v.player.State().Muted))
			v.state = v.player.State()
			v.syncControls()
		})
	}
	if v.options.Controls&VideoVolume != 0 {
		add("volume", barID, &Widget{Kind: SliderKind, Min: 0, Max: 1, Step: .05, Tooltip: "Volume", Flex: &FlexStyle{Width: Px(72), Height: Px(44), NoShrink: true}, PaintControl: v.paintSkinSlider, Accessibility: &AccessibilityOptions{Label: videoLabel("Volume"), FormatValue: func(f float64) string { return fmt.Sprintf("%.0f percent", f*100) }}, OnEvent: func(e Event) {
			if f, ok := e.Value.(float64); e.Type == Change && ok {
				v.showSkin()
				v.report(v.player.SetVolume(f))
				if f > 0 {
					v.report(v.player.SetMuted(false))
				}
			}
		}})
	}
	if v.options.Controls&VideoTime != 0 {
		add("current", barID, &Widget{Kind: TextKind, Size: 12, Flex: &FlexStyle{Width: Px(48), Height: Px(44), NoShrink: true}})
	}
	if v.options.Controls&VideoTimeline != 0 {
		add("timeline", barID, &Widget{Kind: SliderKind, Min: 0, Max: 1, Step: .01, Flex: &FlexStyle{Grow: 1, Basis: Px(0), MinWidth: Px(32), Height: Px(44)}, PaintControl: v.paintSkinSlider, OnPointer: v.scrubPointer, Accessibility: &AccessibilityOptions{Label: videoLabel("Video position"), FormatValue: func(f float64) string {
			return videoTime(time.Duration(f*float64(v.state.Duration))) + " of " + videoTime(v.state.Duration)
		}}, OnEvent: func(e Event) {
			if f, ok := e.Value.(float64); e.Type == Change && ok {
				v.showSkin()
				v.scrubValue = f
				if !v.scrubbing {
					v.seekFraction(f)
				}
			}
		}})
	}
	if v.options.Controls&VideoTime != 0 {
		button("time", lucide.Icon(0), "Toggle remaining time", func() { v.remaining = !v.remaining; v.syncSkinControls() })
		v.controls["time"].Flex.Width = Px(60)
	}
	if len(v.options.TextTracks) > 0 {
		button("captions", lucide.Captions, "Toggle captions", v.toggleCaptions)
	}
	settings := v.settingsOptions()
	if len(settings) > 0 {
		button("settings", lucide.Settings2, "Playback settings", func() {})
		w := v.controls["settings"]
		w.Kind = DropdownKind
		w.Options = settings
		w.OnEvent = func(e Event) {
			v.showSkin()
			if e.Type == Click {
				if value, ok := e.Value.(string); ok {
					v.chooseSetting(value)
				}
			}
		}
	}
	if len(v.options.Chapters) > 0 {
		button("chapters", lucide.ListVideo, "Chapters", func() {})
		w := v.controls["chapters"]
		w.Kind = DropdownKind
		for i, c := range v.options.Chapters {
			w.Options = append(w.Options, SelectOption{Value: strconv.Itoa(i), Label: videoTime(c.Start) + "  " + c.Text})
		}
		w.OnEvent = func(e Event) {
			v.showSkin()
			if e.Type == Click {
				if value, ok := e.Value.(string); ok {
					if i, err := strconv.Atoi(value); err == nil && i >= 0 && i < len(v.options.Chapters) {
						v.report(v.player.Seek(v.options.Chapters[i].Start))
					}
				}
			}
		}
	}
	if v.options.PictureInPicture != nil {
		button("pip", lucide.PictureInPicture2, "Picture in picture", v.options.PictureInPicture)
	}
	if v.options.Controls&VideoFullscreen != 0 && v.options.Fullscreen != nil {
		button("fullscreen", lucide.Maximize, "Enter fullscreen", v.options.Fullscreen)
	}
	if v.options.Controls&VideoPlayPause != 0 {
		w := videoButton(lucide.Play, "Play video", v.togglePlayback)
		w.PaintControl = paintVideoControl
		w.Accessibility = &AccessibilityOptions{Label: videoLabel("Play video")}
		w.Flex = &FlexStyle{Position: Absolute, Width: Px(64), Height: Px(64), Left: Percent(50), Top: Percent(50), Margin: Edges{Left: -32, Top: -32}}
		add("large", id, w)
	}
	v.syncControls()
	return widgets
}
func videoLabel(s string) *string { return &s }

func (v *Video) settingsOptions() []SelectOption {
	var options []SelectOption
	if _, ok := v.player.(media.RateController); ok {
		var rates []SelectOption
		for _, rate := range []float64{.25, .5, .75, 1, 1.25, 1.5, 1.75, 2} {
			value := strconv.FormatFloat(rate, 'f', -1, 64)
			rates = append(rates, SelectOption{Value: "rate:" + value, Label: value + "×", Kind: MenuRadio, Group: "rate", Checked: rate == 1})
		}
		options = append(options, SelectOption{Value: "speed-menu", Label: "Playback speed", Children: rates})
	}
	if len(v.options.TextTracks) > 0 {
		tracks := []SelectOption{{Value: "track:-1", Label: "Off", Kind: MenuRadio, Group: "track", Checked: true}}
		for i, track := range v.options.TextTracks {
			tracks = append(tracks, SelectOption{Value: "track:" + strconv.Itoa(i), Label: track.Label, Kind: MenuRadio, Group: "track"})
		}
		options = append(options, SelectOption{Value: "captions-menu", Label: "Captions", Children: tracks})
	}
	if len(v.options.Chapters) > 0 {
		var chapters []SelectOption
		for i, c := range v.options.Chapters {
			chapters = append(chapters, SelectOption{Value: "chapter:" + strconv.Itoa(i), Label: videoTime(c.Start) + "  " + c.Text})
		}
		options = append(options, SelectOption{Value: "chapters-menu", Label: "Chapters", Children: chapters})
	}
	return options
}
func (v *Video) chooseSetting(value string) {
	if v.closed {
		return
	}
	if rate, ok := strings.CutPrefix(value, "rate:"); ok {
		f, err := strconv.ParseFloat(rate, 64)
		if err != nil {
			return
		}
		if p, ok := v.player.(media.RateController); ok {
			v.report(p.SetPlaybackRate(f))
		}
	}
	if track, ok := strings.CutPrefix(value, "track:"); ok {
		if i, err := strconv.Atoi(track); err == nil && i >= -1 && i < len(v.options.TextTracks) {
			v.captionTrack = i
		}
	}
	if chapter, ok := strings.CutPrefix(value, "chapter:"); ok {
		if i, err := strconv.Atoi(chapter); err == nil && i >= 0 && i < len(v.options.Chapters) {
			v.report(v.player.Seek(v.options.Chapters[i].Start))
		}
	}
	v.syncSkinControls()
}
func (v *Video) toggleCaptions() {
	if v.captionTrack >= 0 {
		v.captionTrack = -1
	} else if len(v.options.TextTracks) > 0 {
		v.captionTrack = 0
	}
	v.showSkin()
}
func (v *Video) syncSkinControls() {
	for _, name := range []string{"settings", "captions", "chapters", "pip"} {
		if w := v.controls[name]; w != nil {
			w.Disabled = v.closed || name == "chapters" && v.state.Duration <= 0
			if name == "captions" {
				w.Checked = v.captionTrack >= 0
			}
		}
	}
	if w := v.controls["bar"]; w != nil {
		w.Disabled = v.closed
	}
	if w := v.controls["large"]; w != nil {
		w.Disabled = v.closed || v.state.Status == media.Empty || v.state.Status == media.Failed
	}
	position := v.state.Position
	if v.scrubbing {
		position = time.Duration(v.scrubValue * float64(v.state.Duration))
	}
	if w := v.controls["current"]; w != nil {
		w.Text = videoTime(position)
	}
	if w := v.controls["time"]; w != nil {
		w.Text = videoTime(v.state.Duration)
		if v.remaining {
			w.Text = "−" + videoTime(v.state.Duration-position)
		}
	}
	if w := v.controls["fullscreen"]; w != nil && v.options.FullscreenActive != nil {
		w.Icons.Leading = lucide.Maximize
		w.Tooltip = "Enter fullscreen"
		if v.options.FullscreenActive() {
			w.Icons.Leading = lucide.Minimize
			w.Tooltip = "Exit fullscreen"
		}
		w.Accessibility.Label = videoLabel(w.Tooltip)
	}
	if w := v.controls["settings"]; w != nil {
		for i := range w.Options {
			if w.Options[i].Value == "chapters-menu" {
				w.Options[i].Disabled = v.state.Duration <= 0
			}
			for j := range w.Options[i].Children {
				o := &w.Options[i].Children[j]
				switch o.Group {
				case "track":
					o.Checked = o.Value == "track:"+strconv.Itoa(v.captionTrack)
				case "rate":
					if p, ok := v.player.(media.RateController); ok {
						o.Checked = o.Value == "rate:"+strconv.FormatFloat(p.PlaybackRate(), 'f', -1, 64)
					}
				}
			}
		}
	}
}
