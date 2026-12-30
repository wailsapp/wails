// Copyright 2018 The Ebiten Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package inpututil provides utility functions of input like keyboard or mouse.
package inpututil

import (
	"maps"
	"slices"
	"sync"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/hook"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/inputstate"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/ui"
)

type touchState struct {
	duration int
	x        float64
	y        float64
}

type inputState struct {
	touchStates     map[gpu.TouchID]touchState
	prevTouchStates map[gpu.TouchID]touchState

	touchIDsBuf []gpu.TouchID

	m sync.RWMutex
}

var theInputState = &inputState{
	touchStates:     map[gpu.TouchID]touchState{},
	prevTouchStates: map[gpu.TouchID]touchState{},
}

func init() {
	hook.AppendHookOnBeforeUpdate(func() error {
		theInputState.update()
		return nil
	})
}

func (i *inputState) update() {
	i.m.Lock()
	defer i.m.Unlock()

	// Touches

	// Copy the touch durations and positions.
	clear(i.prevTouchStates)
	maps.Copy(i.prevTouchStates, i.touchStates)

	i.touchIDsBuf = gpu.AppendTouchIDs(i.touchIDsBuf[:0])
	for _, id := range i.touchIDsBuf {
		state := i.touchStates[id]
		state.duration++
		state.x, state.y = gpu.TouchPositionF(id)
		i.touchStates[id] = state
	}

	// Remove released touches.
	for id := range i.touchStates {
		if !slices.Contains(i.touchIDsBuf, id) {
			delete(i.touchStates, id)
		}
	}
}

// AppendPressedKeys append currently pressed keyboard keys to keys and returns the extended buffer.
// Giving a slice that already has enough capacity works efficiently.
//
// AppendPressedKeys must be called in a game's Update, not Draw.
//
// AppendPressedKeys is concurrent safe.
func AppendPressedKeys(keys []gpu.Key) []gpu.Key {
	return inputstate.AppendPressedKeys(keys)
}

// PressedKeys returns a set of currently pressed keyboard keys.
//
// PressedKeys must be called in a game's Update, not Draw.
//
// Deprecated: as of v2.2. Use AppendPressedKeys instead.
func PressedKeys() []gpu.Key {
	return AppendPressedKeys(nil)
}

// AppendJustPressedKeys append just pressed keyboard keys to keys and returns the extended buffer.
// Giving a slice that already has enough capacity works efficiently.
//
// AppendJustPressedKeys must be called in a game's Update, not Draw.
//
// AppendJustPressedKeys is concurrent safe.
func AppendJustPressedKeys(keys []gpu.Key) []gpu.Key {
	return inputstate.AppendJustPressedKeys(keys)
}

// AppendJustReleasedKeys append just released keyboard keys to keys and returns the extended buffer.
// Giving a slice that already has enough capacity works efficiently.
//
// AppendJustReleasedKeys must be called in a game's Update, not Draw.
//
// AppendJustReleasedKeys is concurrent safe.
func AppendJustReleasedKeys(keys []gpu.Key) []gpu.Key {
	return inputstate.AppendJustReleasedKeys(keys)
}

// IsKeyJustPressed returns a boolean value indicating
// whether the given key is pressed just in the current tick.
//
// IsKeyJustPressed always returns false for a key that represents multiple keys like [ebiten.KeyShift].
// Use its left and right variants like [ebiten.KeyShiftLeft] and [ebiten.KeyShiftRight] instead.
//
// IsKeyJustPressed must be called in a game's Update, not Draw.
//
// IsKeyJustPressed is concurrent safe.
func IsKeyJustPressed(key gpu.Key) bool {
	return inputstate.Get().IsKeyJustPressed(ui.Key(key))
}

// IsKeyJustReleased returns a boolean value indicating
// whether the given key is released just in the current tick.
//
// IsKeyJustReleased always returns false for a key that represents multiple keys like [ebiten.KeyShift].
// Use its left and right variants like [ebiten.KeyShiftLeft] and [ebiten.KeyShiftRight] instead.
//
// IsKeyJustReleased must be called in a game's Update, not Draw.
//
// IsKeyJustReleased is concurrent safe.
func IsKeyJustReleased(key gpu.Key) bool {
	return inputstate.Get().IsKeyJustReleased(ui.Key(key))
}

// KeyPressDuration returns how long the key is pressed in ticks (Update).
//
// KeyPressDuration follows [ebiten.IsKeyPressed], and thus returns a positive value for a modifier key
// released in the current tick.
//
// KeyPressDuration always returns 0 for a key that represents multiple keys like [ebiten.KeyShift].
// Use its left and right variants like [ebiten.KeyShiftLeft] and [ebiten.KeyShiftRight] instead.
//
// KeyPressDuration must be called in a game's Update, not Draw.
//
// KeyPressDuration is concurrent safe.
func KeyPressDuration(key gpu.Key) int {
	return int(inputstate.Get().KeyPressDuration(ui.Key(key)))
}

// IsMouseButtonJustPressed returns a boolean value indicating
// whether the given mouse button is pressed just in the current tick.
//
// IsMouseButtonJustPressed must be called in a game's Update, not Draw.
//
// IsMouseButtonJustPressed is concurrent safe.
func IsMouseButtonJustPressed(button gpu.MouseButton) bool {
	return inputstate.Get().IsMouseButtonJustPressed(ui.MouseButton(button))
}

// IsMouseButtonJustReleased returns a boolean value indicating
// whether the given mouse button is released just in the current tick.
//
// IsMouseButtonJustReleased must be called in a game's Update, not Draw.
//
// IsMouseButtonJustReleased is concurrent safe.
func IsMouseButtonJustReleased(button gpu.MouseButton) bool {
	return inputstate.Get().IsMouseButtonJustReleased(ui.MouseButton(button))
}

// MouseButtonPressDuration returns how long the mouse button is pressed in ticks (Update).
//
// MouseButtonPressDuration must be called in a game's Update, not Draw.
//
// MouseButtonPressDuration is concurrent safe.
func MouseButtonPressDuration(button gpu.MouseButton) int {
	return int(inputstate.Get().MouseButtonPressDuration(ui.MouseButton(button)))
}

// AppendJustPressedTouchIDs append touch IDs that are created just in the current tick to touchIDs,
// and returns the extended buffer.
// Giving a slice that already has enough capacity works efficiently.
//
// The touches are sampled once per tick, so a touch which was created and released between two
// ticks is not reported at all.
// A new touch which reuses an ID that is still being tracked is not reported either, as its ID is
// not new.
//
// AppendJustPressedTouchIDs must be called in a game's Update, not Draw.
//
// AppendJustPressedTouchIDs is concurrent safe.
func AppendJustPressedTouchIDs(touchIDs []gpu.TouchID) []gpu.TouchID {
	theInputState.m.RLock()
	defer theInputState.m.RUnlock()

	origLen := len(touchIDs)
	for id, state := range theInputState.touchStates {
		if state.duration != 1 {
			continue
		}
		touchIDs = append(touchIDs, id)
	}

	slices.Sort(touchIDs[origLen:])
	return touchIDs
}

// JustPressedTouchIDs returns touch IDs that are created just in the current tick.
//
// JustPressedTouchIDs must be called in a game's Update, not Draw.
//
// Deprecated: as of v2.2. Use AppendJustPressedTouchIDs instead.
func JustPressedTouchIDs() []gpu.TouchID {
	return AppendJustPressedTouchIDs(nil)
}

// AppendJustReleasedTouchIDs append touch IDs that are released just in the current tick to touchIDs,
// and returns the extended buffer.
// Giving a slice that already has enough capacity works efficiently.
//
// A touch which was created and released between two ticks is not reported as released, and a new
// touch which reused the ID of a released one is reported as a continuation of the previous touch.
//
// AppendJustReleasedTouchIDs must be called in a game's Update, not Draw.
//
// AppendJustReleasedTouchIDs is concurrent safe.
func AppendJustReleasedTouchIDs(touchIDs []gpu.TouchID) []gpu.TouchID {
	theInputState.m.RLock()
	defer theInputState.m.RUnlock()

	origLen := len(touchIDs)
	// Iterate prevTouchStates instead of touchStates since touchStates doesn't have released touches.
	for id, state := range theInputState.prevTouchStates {
		if state.duration == 0 {
			continue
		}
		if theInputState.touchStates[id].duration != 0 {
			continue
		}
		touchIDs = append(touchIDs, id)
	}

	slices.Sort(touchIDs[origLen:])
	return touchIDs
}

// IsTouchJustReleased returns a boolean value indicating
// whether the given touch is released just in the current tick.
//
// A touch which was created and released between two ticks is not reported as released, and a new
// touch which reused the ID of a released one is reported as a continuation of the previous touch.
//
// IsTouchJustReleased must be called in a game's Update, not Draw.
//
// IsTouchJustReleased is concurrent safe.
func IsTouchJustReleased(id gpu.TouchID) bool {
	theInputState.m.RLock()
	defer theInputState.m.RUnlock()

	current := theInputState.touchStates[id]
	prev := theInputState.prevTouchStates[id]
	return current.duration == 0 && prev.duration > 0
}

// TouchPressDuration returns how long the touch remains in ticks (Update).
//
// The duration is counted per touch ID, not per touch: a new touch which reused the ID of a touch
// released between two ticks continues the duration of the previous touch.
//
// TouchPressDuration must be called in a game's Update, not Draw.
//
// TouchPressDuration is concurrent safe.
func TouchPressDuration(id gpu.TouchID) int {
	theInputState.m.RLock()
	defer theInputState.m.RUnlock()
	return theInputState.touchStates[id].duration
}

// TouchPositionInPreviousTick returns the position in the previous tick.
// If the touch is a just-released touch, TouchPositionInPreviousTick returns the last position of the touch.
//
// The position is tracked per touch ID, not per touch: a new touch which reused the ID of a touch
// released between two ticks continues the position of the previous touch.
//
// TouchPositionInPreviousTick must be called in a game's Update, not Draw.
//
// TouchPositionInPreviousTick is concurrent safe.
func TouchPositionInPreviousTick(id gpu.TouchID) (int, int) {
	x, y := TouchPositionFInPreviousTick(id)
	return int(x), int(y)
}

// TouchPositionFInPreviousTick returns the high-precision position in the previous tick.
// If the touch is a just-released touch, TouchPositionFInPreviousTick returns the last position of the touch.
//
// The position is tracked per touch ID, not per touch: a new touch which reused the ID of a touch
// released between two ticks continues the position of the previous touch.
//
// TouchPositionFInPreviousTick must be called in a game's Update, not Draw.
//
// TouchPositionFInPreviousTick is concurrent safe.
func TouchPositionFInPreviousTick(id gpu.TouchID) (float64, float64) {
	theInputState.m.RLock()
	defer theInputState.m.RUnlock()

	state := theInputState.prevTouchStates[id]
	return state.x, state.y
}
