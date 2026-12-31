package fluidui

import (
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui/media"
)

func (v *Video) showSkin() {
	if v.ui != nil {
		v.lastActivity = v.ui.AnimationTime
	}
	v.skinVisible = true
	if w := v.controls["bar"]; w != nil {
		w.Hidden = false
	}
}
func (v *Video) updateSkin() bool {
	if v.options.Skin != VideoSkinFloating || v.options.Controls == 0 || v.ui == nil {
		return false
	}
	before := v.skinVisible
	root := v.ui.byID[v.rootID]
	if root == nil {
		return false
	}
	bounds := v.ui.worldBounds(root)
	x, y := v.ui.pointerX, v.ui.pointerY
	if bounds.Contains(x, y) && (x != v.lastPointerX || y != v.lastPointerY) {
		v.showSkin()
	}
	v.lastPointerX, v.lastPointerY = x, y
	keyboard := v.ui.focusVisible && v.ui.descendant(v.ui.byID[v.ui.focused], v.rootID)
	hoveringControls := v.ui.descendant(v.ui.byID[v.ui.hover], v.rootID+":controls")
	menu := v.ui.selectMenu != nil && v.ui.descendant(v.ui.byID[v.ui.selectMenu.owner], v.rootID)
	visible := v.state.Status != media.Playing || v.err != nil || v.scrubbing || keyboard || hoveringControls || menu || v.ui.AnimationTime-v.lastActivity < 3
	v.skinVisible = visible
	if w := v.controls["bar"]; w != nil {
		w.Hidden = !visible
	}
	changed := before != visible
	if w := v.controls["large"]; w != nil {
		hidden := v.state.Status != media.Paused && v.state.Status != media.Ended || v.err != nil
		if w.Hidden != hidden {
			w.Hidden = hidden
			changed = true
		}
	}
	text := ""
	if v.captionTrack >= 0 && v.captionTrack < len(v.options.TextTracks) {
		for _, cue := range v.options.TextTracks[v.captionTrack].Cues {
			if v.state.Position >= cue.Start && v.state.Position < cue.End {
				if text != "" {
					text += "\n"
				}
				text += cue.Text
			}
		}
	}
	if text != v.captionText {
		v.captionText = text
		changed = true
	}
	// Hover previews follow the pointer even when no new video frame arrives.
	if w := v.controls["timeline"]; w != nil && v.ui.hover == w.ID {
		changed = true
	}
	return changed
}
func (v *Video) layoutSkin(width float64) {
	for name, threshold := range map[string]float64{"volume": 760, "current": 620, "captions": 560, "chapters": 680, "pip": 520, "time": 440} {
		if w := v.controls[name]; w != nil {
			w.Hidden = width < threshold
			if w.Hidden && v.ui != nil && v.ui.focused == w.ID {
				v.ui.Focus(v.rootID + ":play")
			}
		}
	}
}
func (v *Video) seekFraction(f float64) {
	if v.state.Duration <= 0 || v.closed {
		return
	}
	v.report(v.player.Seek(time.Duration(min(1, max(0, f)) * float64(v.state.Duration))))
}
func (v *Video) scrubPointer(e PointerEvent) bool {
	if v.closed {
		return false
	}
	v.showSkin()
	switch e.Phase {
	case PointerPress:
		v.scrubbing = true
		v.scrubValue = v.controls["timeline"].Value
		status := v.player.State().Status
		v.resumeAfterScrub = status == media.Playing || status == media.Buffering
		if v.resumeAfterScrub {
			v.report(v.player.Pause())
		}
	case PointerRelease, PointerCancel:
		if !v.scrubbing {
			return true
		}
		if e.Phase == PointerRelease {
			// Include the final pointer position before committing a single seek.
			if v.ui != nil {
				w := v.controls["timeline"]
				v.ui.slide(w, v.ui.pointerX, v.ui.pointerY)
				v.ui.emit(w, Commit, w.Value)
			}
			v.seekFraction(v.scrubValue)
		}
		v.scrubbing = false
		if v.resumeAfterScrub {
			v.report(v.player.Play())
		}
		v.resumeAfterScrub = false
		v.state = v.player.State()
		v.syncControls()
		return true
	}
	return false // Native slider retains capture, range geometry and keyboard input.
}

func (v *Video) cancelScrub() {
	v.scrubbing, v.resumeAfterScrub = false, false
	if v.ui != nil && v.ui.captured == v.rootID+":timeline" {
		v.ui.CancelPointer()
	}
}
func (v *Video) skinKey(key Key, mods Modifiers) bool {
	if v.closed || mods.Meta || mods.Control || mods.Alt {
		return false
	}
	v.showSkin()
	if key == KeyTab {
		return false
	}
	if v.ui != nil {
		w := v.ui.byID[v.ui.focused]
		if w != nil {
			if w.Kind == SliderKind && (key == KeyLeft || key == KeyRight || key == KeyUp || key == KeyDown || key == KeyHome || key == KeyEnd || key == KeyPageUp || key == KeyPageDown) {
				return false
			}
			if (w.Kind == ButtonKind || w.Kind == DropdownKind) && (key == KeySpace || key == KeyEnter) {
				return false
			}
		}
	}
	state := v.player.State()
	switch key {
	case KeySpace, KeyK:
		v.togglePlayback()
	case KeyM:
		v.report(v.player.SetMuted(!state.Muted))
	case KeyLeft, KeyJ:
		if state.Duration > 0 {
			v.report(v.player.Seek(max(0, state.Position-10*time.Second)))
		}
	case KeyRight, KeyL:
		if state.Duration > 0 {
			v.report(v.player.Seek(min(state.Duration, state.Position+10*time.Second)))
		}
	case KeyUp:
		v.report(v.player.SetVolume(min(1, state.Volume+.05)))
	case KeyDown:
		v.report(v.player.SetVolume(max(0, state.Volume-.05)))
	case KeyHome:
		v.seekFraction(0)
	case KeyEnd:
		v.seekFraction(1)
	case KeyF:
		if v.options.Fullscreen == nil {
			return false
		}
		v.options.Fullscreen()
	case KeyI:
		if v.options.PictureInPicture == nil {
			return false
		}
		v.options.PictureInPicture()
	case KeyC:
		if len(v.options.TextTracks) == 0 {
			return false
		}
		v.toggleCaptions()
	case KeyEscape:
		if v.options.Fullscreen == nil || v.options.FullscreenActive == nil || !v.options.FullscreenActive() {
			return false
		}
		v.options.Fullscreen()
	default:
		digit := strings.TrimPrefix(string(key), "numpad-")
		if len(digit) != 1 || digit[0] < '0' || digit[0] > '9' {
			return false
		}
		v.seekFraction(float64(digit[0]-'0') / 10)
	}
	v.state = v.player.State()
	v.syncControls()
	return true
}
