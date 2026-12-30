// Copyright 2015 Hajime Hoshi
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

package gpu

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/inputstate"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/ui"
)

// AppendInputChars appends "printable" runes, read from the keyboard at the time Update is called, to runes,
// and returns the extended buffer.
// Giving a slice that already has enough capacity works efficiently.
//
// AppendInputChars represents the environment's locale-dependent translation of keyboard
// input to Unicode characters. On the other hand, Key represents a physical key of US keyboard layout
//
// "Control" and modifier keys should be handled with IsKeyPressed.
//
// AppendInputChars is concurrent-safe.
//
// On Android (ebitenmobile), EbitenView must be focusable to enable to handle keyboard keys.
func AppendInputChars(runes []rune) []rune {
	return inputstate.Get().AppendInputChars(runes)
}

// InputChars return "printable" runes read from the keyboard at the time Update is called.
//
// Deprecated: as of v2.2. Use AppendInputChars instead.
func InputChars() []rune {
	return AppendInputChars(nil)
}

// IsKeyPressed returns a boolean indicating whether key is pressed.
//
// If you want to know whether the key started being pressed in the current tick,
// use inpututil.IsKeyJustPressed
//
// Note that a Key represents a physical key of US keyboard layout.
// For example, KeyQ represents Q key on US keyboards and ' (quote) key on Dvorak keyboards.
//
// For a modifier key ([KeyAlt], [KeyControl], [KeyShift], [KeyMeta], and their left and right variants),
// IsKeyPressed reports true when the key was pressed at any point in the current tick, including a key
// released in the current tick.
//
// IsKeyPressed is concurrent-safe.
//
// On Android (ebitenmobile), EbitenView must be focusable to enable to handle keyboard keys.
func IsKeyPressed(key Key) bool {
	return inputstate.Get().IsKeyPressed(ui.Key(key))
}

// IsCapsLockOn reports whether Caps Lock is on.
//
// The state is reported as off on platforms that do not report it, like mobiles and consoles.
// On browsers, the state is the one carried by the last input event the app received.
//
// IsCapsLockOn is concurrent-safe.
func IsCapsLockOn() bool {
	return inputstate.Get().IsCapsLockOn()
}

// IsNumLockOn reports whether the numeric keypad produces digits instead of acting as navigation keys.
//
// The state is reported as on on platforms that do not report it, like mobiles and consoles, and on
// macOS, where the numeric keypad always produces digits.
// On browsers, the state is the one carried by the last input event the app received.
//
// IsNumLockOn is concurrent-safe.
func IsNumLockOn() bool {
	return inputstate.Get().IsNumLockOn()
}

// KeyName returns a key name for the current keyboard layout.
// For example, KeyName(KeyQ) returns 'q' for a QWERTY keyboard, and returns 'a' for an AZERTY keyboard.
//
// KeyName returns an empty string if 1) the key doesn't have a physical key name, 2) the platform doesn't support KeyName,
// or 3) the main loop doesn't start yet.
//
// KeyName is supported by desktops and browsers.
//
// KeyName is concurrent-safe.
func KeyName(key Key) string {
	return ui.Get().KeyName(ui.Key(key))
}

// CursorPosition returns a position of a mouse cursor relative to the game screen (window).
// The cursor position is 'logical' position and this considers the scale of the screen.
//
// CursorPosition returns (0, 0) before the main loop on desktops and browsers.
//
// CursorPosition always returns (0, 0) on mobile native applications.
//
// CursorPosition is concurrent-safe.
func CursorPosition() (x, y int) {
	cx, cy := inputstate.Get().CursorPosition()
	return int(cx), int(cy)
}

// CursorPositionF returns a high-precision position of a mouse cursor relative to the game screen (window).
// The cursor position is 'logical' position and this considers the scale of the screen.
//
// CursorPositionF returns (0, 0) before the main loop on desktops and browsers.
//
// CursorPositionF always returns (0, 0) on mobile native applications.
//
// CursorPositionF is concurrent-safe.
func CursorPositionF() (x, y float64) {
	return inputstate.Get().CursorPosition()
}

// Wheel returns x and y offsets of the mouse wheel or touchpad scroll.
// It returns 0 if the wheel isn't being rolled.
//
// Wheel is concurrent-safe.
func Wheel() (xoff, yoff float64) {
	return inputstate.Get().Wheel()
}

// IsMouseButtonPressed returns a boolean indicating whether mouseButton is pressed.
//
// If you want to know whether the mouseButton started being pressed in the current tick,
// use inpututil.IsMouseButtonJustPressed
//
// IsMouseButtonPressed is concurrent-safe.
func IsMouseButtonPressed(mouseButton MouseButton) bool {
	return inputstate.Get().IsMouseButtonPressed(ui.MouseButton(mouseButton))
}

// TouchID represents a touch's identifier.
type TouchID int

// AppendTouchIDs appends the current touch states to touches, and returns the extended buffer.
// Giving a slice that already has enough capacity works efficiently.
//
// If you want to know whether a touch started being pressed in the current tick,
// use inpututil.JustPressedTouchIDs
//
// AppendTouchIDs doesn't append anything when there are no touches.
// AppendTouchIDs always does nothing on desktops.
//
// AppendTouchIDs is concurrent-safe.
func AppendTouchIDs(touches []TouchID) []TouchID {
	return inputstate.AppendTouchIDs(touches)
}

// TouchIDs returns the current touch states.
//
// Deprecated: as of v2.2. Use AppendTouchIDs instead.
func TouchIDs() []TouchID {
	return AppendTouchIDs(nil)
}

// TouchPosition returns the position for the touch of the specified ID.
//
// If the touch of the specified ID is not present, TouchPosition returns (0, 0).
//
// TouchPosition is concurrent-safe.
func TouchPosition(id TouchID) (int, int) {
	x, y := inputstate.Get().TouchPosition(ui.TouchID(id))
	return int(x), int(y)
}

// TouchPositionF returns a high-precision position for the touch of the specified ID.
//
// If the touch of the specified ID is not present, TouchPositionF returns (0, 0).
//
// TouchPositionF is concurrent-safe.
func TouchPositionF(id TouchID) (float64, float64) {
	return inputstate.Get().TouchPosition(ui.TouchID(id))
}
