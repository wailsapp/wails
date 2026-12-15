//go:build darwin && !ios

package main

import (
	"github.com/ebitengine/purego/objc"
	"github.com/wailsapp/wails/v3/internal/fluidui/accessibility/macos"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

type textRange struct{ Location, Length uintptr }

func checkText(window objc.ID) {
	view := objc.Send[objc.ID](window, sel("contentView"))
	a, err := macos.New(uintptr(view))
	must(err)
	defer a.Close()
	app := fluidui.NewUI()
	input := &fluidui.Widget{ID: "text", Kind: fluidui.InputKind, Text: "A😀B", Bounds: fluidui.Rect{W: 200, H: 32}}
	must(app.Add(input))
	must(a.Publish(app.AccessibilityTree()))
	native := child(view, 0)
	check(text(native, "accessibilityRole") == "AXTextField", "text role missing")
	check(text(native, "accessibilityValue") == "A😀B", "text value missing")
	check(objc.Send[uintptr](native, sel("accessibilityNumberOfCharacters")) == 4, "AX offsets are not UTF16")
	objc.Send[struct{}](native, sel("setAccessibilitySelectedTextRange:"), textRange{1, 2})
	check(a.DrainActions(app) == 1, "AX range setter refused")
	must(a.Publish(app.AccessibilityTree()))
	check(text(native, "accessibilitySelectedText") == "😀", "AX selected text split surrogate")
	replacement := objc.Send[objc.ID](objc.ID(objc.GetClass("NSString")), sel("stringWithUTF8String:"), "xy")
	objc.Send[struct{}](native, sel("setAccessibilitySelectedText:"), replacement)
	check(a.DrainActions(app) == 1 && input.Text == "AxyB", "AX replacement did not edit")
	must(a.Publish(app.AccessibilityTree()))
	objc.Send[struct{}](native, sel("setAccessibilityValue:"), replacement)
	input.Hidden = true
	must(a.Publish(app.AccessibilityTree()))
	input.Hidden = false
	must(a.Publish(app.AccessibilityTree()))
	check(a.DrainActions(app) == 0 && input.Text == "AxyB", "hidden text request revived")
	native = child(view, 0)
	input.Password = true
	input.Text = "password"
	must(a.Publish(app.AccessibilityTree()))
	check(text(native, "accessibilityValue") == "" && text(native, "accessibilitySubrole") == "AXSecureTextField", "AX password exposed")
	check(objc.Send[uintptr](native, sel("accessibilityNumberOfCharacters")) == 0, "AX password length exposed")
	checkAttributedText(a, view)
	must(a.PublishAnnouncements([]fluidui.AccessibilityAnnouncement{{Sequence: 1, Text: "Text checks passed"}}))
}

func checkAttributedText(a *macos.Adapter, view objc.ID) {
	n := fluidui.AccessibilityNode{ID: 700, Role: fluidui.AccessibilityTextArea, Bounds: fluidui.Rect{W: 200, H: 100}, VisibleBounds: fluidui.Rect{W: 200, H: 100}, Text: &fluidui.AccessibilityTextSnapshot{Value: "A😀éZ", Runs: []fluidui.AccessibilityTextRun{{Start: 1, End: 4, Attributes: map[string]string{"family-name": "Helvetica", "size": "18", "weight": "700", "underline": "single", "fg-color": "20,40,60"}}}, Boxes: []fluidui.AccessibilityTextBox{{Start: 1, End: 2, Bounds: fluidui.Rect{X: 10, Y: 20, W: 20, H: 24}}}}}
	must(a.Publish([]fluidui.AccessibilityNode{n}))
	native := child(view, 0)
	check(objc.Send[textRange](native, sel("accessibilityRangeForIndex:"), uintptr(7)).Location == ^uintptr(0), "AX out-of-range index accepted")
	check(objc.Send[textRange](native, sel("accessibilityRangeForIndex:"), uintptr(2)) == (textRange{1, 2}), "AX range split emoji surrogate")
	check(objc.Send[textRange](native, sel("accessibilityRangeForIndex:"), uintptr(4)) == (textRange{3, 2}), "AX range split combining cluster")
	attributed := objc.Send[objc.ID](native, sel("accessibilityAttributedStringForRange:"), textRange{1, 4})
	check(attributed != 0 && objc.Send[uintptr](attributed, sel("length")) == 4, "AX attributed substring missing")
	key := objc.Send[objc.ID](objc.ID(objc.GetClass("NSString")), sel("stringWithUTF8String:"), "AXUnderline")
	underline := objc.Send[objc.ID](attributed, sel("attribute:atIndex:effectiveRange:"), key, uintptr(0), uintptr(0))
	check(underline != 0 && objc.Send[bool](underline, sel("boolValue")), "AX underline formatting missing")
	key = objc.Send[objc.ID](objc.ID(objc.GetClass("NSString")), sel("stringWithUTF8String:"), "AXFont")
	font := objc.Send[objc.ID](attributed, sel("attribute:atIndex:effectiveRange:"), key, uintptr(0), uintptr(0))
	key = objc.Send[objc.ID](objc.ID(objc.GetClass("NSString")), sel("stringWithUTF8String:"), "AXFontSize")
	check(objc.Send[float64](objc.Send[objc.ID](font, sel("objectForKey:"), key), sel("doubleValue")) == 18, "AX font size missing")
	frame := objc.Send[rect](native, sel("accessibilityFrameForRange:"), textRange{1, 2})
	check(frame.Size.W == 20 && frame.Size.H == 24, "AX range frame missing")
	position := point{frame.Origin.X + 10, frame.Origin.Y + 12}
	check(objc.Send[textRange](native, sel("accessibilityRangeForPosition:"), position) == (textRange{1, 2}), "AX point did not resolve emoji")
	n.Text.Protected = true
	must(a.Publish([]fluidui.AccessibilityNode{n}))
	check(objc.Send[objc.ID](native, sel("accessibilityAttributedStringForRange:"), textRange{1, 2}) == 0, "AX attributed substring exposed password")
}
