package stage

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"os"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestBorealisAvatarGroupNativeStates(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("native GPU test")
	}
	for _, dark := range []bool{false, true} {
		for _, scale := range []float64{1, 2} {
			t.Run(fmt.Sprintf("dark-%t-%gx", dark, scale), func(t *testing.T) { checkAvatarGroupNative(t, dark, scale) })
		}
	}
}

func checkAvatarGroupNative(t *testing.T, dark bool, scale float64) {
	t.Helper()
	theme := borealis.Light()
	if dark {
		theme = borealis.Dark()
	}
	backend, err := gpudraw.New(int(320*scale), int(280*scale), scale, "../assets/Inter.ttf")
	if err != nil {
		t.Fatal(err)
	}
	r, err := fluidui.NewGPURenderer(uihost.Key{}, int(320*scale), int(280*scale), scale, theme, backend)
	if err != nil {
		backend.Close()
		t.Fatal(err)
	}
	defer r.Close()
	source := image.NewRGBA(image.Rect(0, 0, 24, 12))
	for y := range 12 {
		for x := range 24 {
			c := color.RGBA{R: 210, G: 85, B: 90, A: 255}
			if x >= 12 {
				c = color.RGBA{R: 54, G: 172, B: 144, A: 255}
			}
			source.SetRGBA(x, y, c)
		}
	}
	bitmap, err := fluidui.NewBitmap(source)
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	members := []fluidui.AvatarMember{{Name: "Ada Lovelace", Fallback: "AL"}, {Name: "Grace Hopper", Fallback: "GH"}, {Name: "Alan Turing", Fallback: "AT"}, {Name: "Katherine Johnson", Fallback: "KJ"}}
	group := fluidui.NewAvatarGroup(fluidui.AvatarGroupProps{Max: 3, OnOverflow: func() { calls++ }}, members...).ID("team")
	ring := fluidui.RGB(0xcaa26c)
	images := fluidui.NewAvatarGroup(fluidui.AvatarGroupProps{Layout: fluidui.AvatarGroupRow, Size: 40, Ring: &ring}, fluidui.AvatarMember{Name: "Cover", Image: bitmap, Fit: fluidui.ImageCover}, fluidui.AvatarMember{Name: "Contain", Image: bitmap, Fit: fluidui.ImageContain}).ID("images")
	custom := fluidui.NewAvatarGroup(fluidui.AvatarGroupProps{Ring: &ring}, members[:2]...).ID("ring")
	rtl := fluidui.NewDirection(fluidui.RightToLeft, fluidui.NewAvatarGroup(fluidui.AvatarGroupProps{}, members[:3]...).ID("rtl-team")).ID("rtl")
	empty := fluidui.NewAvatarGroup(fluidui.AvatarGroupProps{Label: "Empty team"}).ID("empty")
	root := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, AlignItems: fluidui.AlignStart, Gap: 12, Padding: fluidui.Edges{Top: 16, Right: 16, Bottom: 16, Left: 16}, Width: fluidui.Px(320)}, group, images, custom, rtl, empty).ID("root")
	app := fluidui.NewUI()
	app.SetSkin(borealis.Skin())
	app.Motion = borealis.Skin().Motion()
	app.MeasureWidget = r.MeasureWidget
	if err := app.AddTree(root); err != nil {
		t.Fatal(err)
	}
	var clock time.Duration
	frame := 0
	draw := func(advance time.Duration) []byte {
		t.Helper()
		clock += advance
		app.Update(clock)
		if err := app.Layout(fluidui.Rect{W: 320, H: 280}); err != nil {
			t.Fatal(err)
		}
		backend.BeginFrame()
		r.Clear()
		app.DrawPrepared(r)
		backend.EndFrame()
		if x, y, n, _ := backend.VerifyFrame(); n != 0 {
			t.Fatalf("frame%d mismatch%d at%d,%d", frame, n, x, y)
		}
		pixels := make([]byte, int(320*scale)*int(280*scale)*4)
		backend.Image().ReadPixels(pixels)
		saveEffectFrame(t, backend, fmt.Sprintf("avatar-dark-%t-%gx-%02d.png", dark, scale, frame))
		frame++
		return pixels
	}
	rest := draw(0)
	first, _ := app.Bounds("team::avatar:0")
	second, _ := app.Bounds("team::avatar:1")
	if first.W != 32 || first.X+first.W-second.X != 8 {
		t.Fatalf("default overlap changed: %+v %+v", first, second)
	}
	overflow, _ := app.Bounds("team::overflow")
	x, y := overflow.X+overflow.W/2, overflow.Y+overflow.H/2
	app.PointerMove(x, y)
	draw(time.Millisecond)
	hover := draw(200 * time.Millisecond)
	if bytes.Equal(rest, hover) {
		t.Fatal("hover has no visible feedback")
	}
	app.PointerDown(x, y)
	pressed := draw(200 * time.Millisecond)
	if bytes.Equal(hover, pressed) {
		t.Fatal("press has no visible feedback")
	}
	app.PointerUp(x, y)
	draw(200 * time.Millisecond)
	if calls != 1 {
		t.Fatal("pointer overflow activation failed")
	}
	if !app.FocusWidget("team::overflow") {
		t.Fatal("overflow focus failed")
	}
	draw(200 * time.Millisecond)
	app.KeyDown(fluidui.KeyEnter, false)
	draw(200 * time.Millisecond)
	if calls != 2 {
		t.Fatal("keyboard overflow activation failed")
	}
	root.Widget.Disabled = true
	draw(time.Millisecond)
	disabled := draw(200 * time.Millisecond)
	app.PointerDown(x, y)
	app.PointerUp(x, y)
	app.KeyDown(fluidui.KeyEnter, false)
	draw(200 * time.Millisecond)
	if calls != 2 {
		t.Fatal("disabled ancestor activated overflow")
	}
	if bytes.Equal(rest, disabled) {
		t.Fatal("disabled group not visually distinct")
	}
	root.Widget.Disabled = false
	app.ReducedMotion = true
	app.PointerMove(310, 270)
	settled := draw(time.Millisecond)
	if !bytes.Equal(settled, draw(time.Millisecond)) {
		t.Fatal("reduced motion did not settle")
	}
	// The image path must preserve fit: contain leaves the top center empty,
	// while cover fills it with image pixels. Compare interior, away from edges.
	cover, _ := app.Bounds("images::avatar:0")
	contain, _ := app.Bounds("images::avatar:1")
	sample := func(b fluidui.Rect) []byte {
		ix := int((b.X + b.W/2) * scale)
		iy := int((b.Y + 4) * scale)
		start := (iy*int(320*scale) + ix) * 4
		return settled[start : start+4]
	}
	if bytes.Equal(sample(cover), sample(contain)) {
		t.Fatal("image fit modes lost their distinct content bounds")
	}
	for _, node := range app.AccessibilityTree() {
		if node.WidgetID == "empty" && node.Name != "Empty team, 0 members" {
			t.Fatal("empty group semantics changed")
		}
	}
	root.Widget.Flex.Width = fluidui.Px(180)
	draw(time.Millisecond)
	imageAvatar, _ := app.Lookup("images::avatar:0")
	imageAvatar.Image = nil
	imageAvatar.Text = "CV"
	draw(time.Millisecond)
}
