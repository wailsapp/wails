package constructor

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"runtime"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

const (
	frameControl  = "editor:frame"
	frameDevices  = "editor:frame-device"
	frameNoneKey  = "none" // what is kept for None, as no choice at all means the default
	frameDesigned = "design"
	frameMargin   = 8.
	frameControlH = 30.

	// A Pixel 7 in points, the phone v3/ANDROID.md makes an emulator of. The phone
	// preset is an iPhone 14's.
	androidPhoneWidth, androidPhoneHeight = 412, 915
)

// frameChoice is how the canvas shows a project. It is a designer's setting: it stays in
// Constructor's own state, and never reaches the view file, a running application or a
// picture taken with wails3 shot.
type frameChoice struct {
	Platform string `json:"platform"`
	Device   string `json:"device,omitempty"`
}

var frameOptions = []fluidui.SelectOption{
	{Value: string(fluidui.FrameMacOS), Label: "macOS"},
	{Value: string(fluidui.FrameWindows), Label: "Windows"},
	{Value: string(fluidui.FrameLinux), Label: "Linux"},
	{Value: string(fluidui.FrameIOS), Label: "iOS"},
	{Value: string(fluidui.FrameAndroid), Label: "Android"},
	{Value: frameNoneKey, Label: "No frame"},
}

// hostFrame is the platform Constructor is running on.
func hostFrame() string {
	switch runtime.GOOS {
	case "darwin":
		return string(fluidui.FrameMacOS)
	case "windows":
		return string(fluidui.FrameWindows)
	}
	return string(fluidui.FrameLinux)
}

// frameKey is the project a choice belongs to: the folder of its views.
// frameKey is the folder of the open view. It is asked every frame, and on Windows
// filepath.Dir allocates, so the answer is kept until the view changes.
func (e *Editor) frameKey() string {
	if e.frameFolder.folder == "" || e.frameFolder.path != e.Path {
		e.frameFolder.path, e.frameFolder.folder = e.Path, filepath.Dir(e.Path)
	}
	return e.frameFolder.folder
}

func (e *Editor) frameChosen() frameChoice {
	choice, ok := e.frames[e.frameKey()]
	if !ok {
		choice.Platform = hostFrame()
	}
	return choice
}

func (e *Editor) chooseFrame(change func(*frameChoice)) {
	choice := e.frameChosen()
	change(&choice)
	if e.frames == nil {
		e.frames = map[string]frameChoice{}
	}
	e.frames[e.frameKey()] = choice
	e.keepStages()
	e.syncFrameControls()
	e.refresh()
}

// canvasFrame is the frame to draw: what was chosen, saying what the design says. Preview
// keeps it: trying the interface is trying it in the window or on the phone it is for.
func (e *Editor) canvasFrame() fluidui.WindowFrame {
	choice := e.frameChosen()
	if choice.Platform == frameNoneKey || e.stage == stageComponent {
		return fluidui.WindowFrame{}
	}
	window := e.Document.CurrentWindow()
	theme := e.designTheme()
	return fluidui.WindowFrame{Platform: fluidui.FramePlatform(choice.Platform), Title: window.Title, Dark: theme.Dark, Screen: theme.Background,
		Frameless:  windowFlag(window, "frameless", false),
		NoMinimise: windowFlag(window, "disableMinimise", false),
		NoMaximise: windowFlag(window, "disableMaximise", false) || !windowFlag(window, "resizable", true)}
}

func windowFlag(window *viewdoc.Window, key string, otherwise bool) bool {
	raw, ok := window.Extra[key]
	if !ok {
		return otherwise
	}
	value := otherwise
	if json.Unmarshal(raw, &value) != nil {
		return otherwise
	}
	return value
}

// frameDevice is the device the canvas lays the page out for, if it is one: the page gets
// the screen less its status and home areas, whatever size the design is.
func (e *Editor) frameDevice() (WindowSizePreset, bool) {
	frame := e.canvasFrame()
	if frame.Platform != fluidui.FrameIOS && frame.Platform != fluidui.FrameAndroid {
		return WindowSizePreset{}, false
	}
	device := e.frameChosen().Device
	if device == frameDesigned {
		return WindowSizePreset{}, false
	}
	if device == "" {
		device = "phone"
	}
	preset, ok := windowSizePreset(device)
	if !ok {
		return WindowSizePreset{}, false
	}
	if frame.Platform == fluidui.FrameAndroid && device == "phone" {
		preset.Width, preset.Height = androidPhoneWidth, androidPhoneHeight
	}
	top, bottom := frame.ScreenInsets()
	preset.Height -= int(top + bottom)
	return preset, true
}

// canvasPage is the size the page is laid out at on the canvas.
func (e *Editor) canvasPage() (width, height int) {
	if device, ok := e.frameDevice(); ok {
		return device.Width, device.Height
	}
	return e.windowShown()
}

// canvasLabel says what is on the canvas, and is plain about anything a person could
// take for more than it is.
func (e *Editor) canvasLabel() string {
	window := e.Document.CurrentWindow()
	width, height := e.windowShown()
	label := fmt.Sprintf("%s  ·  %d × %d", window.Title, width, height)
	if e.Preview {
		return label + "  ·  Preview"
	}
	if device, ok := e.frameDevice(); ok && (device.Width != width || device.Height != height) {
		label += fmt.Sprintf("  ·  shown at %d × %d", device.Width, device.Height)
	}
	return label
}

func (e *Editor) mountFrameControls(host string) error {
	options := []fluidui.SelectOption{{Value: "phone", Label: "Phone"}, {Value: "tablet", Label: "Tablet"}, {Value: frameDesigned, Label: "Design's size"}}
	if err := e.add(&fluidui.Widget{ID: frameDevices, Parent: host, Kind: fluidui.SelectKind, Options: options, Tooltip: "The device to lay the page out for. The design keeps its own size", OnEvent: func(ev fluidui.Event) {
		if ev.Type == fluidui.Change {
			e.chooseFrame(func(c *frameChoice) { c.Device = fmt.Sprint(ev.Value) })
		}
	}}); err != nil {
		return err
	}
	frameName := "Device frame"
	if err := e.add(&fluidui.Widget{ID: frameControl, Parent: host, Kind: fluidui.SelectKind, Options: frameOptions, Tooltip: "The frame shown around the design here. It is not part of the design", Accessibility: &fluidui.AccessibilityOptions{Label: &frameName}, OnEvent: func(ev fluidui.Event) {
		if ev.Type == fluidui.Change {
			e.chooseFrame(func(c *frameChoice) { c.Platform = fmt.Sprint(ev.Value) })
		}
	}}); err != nil {
		return err
	}
	if err := e.add(&fluidui.Widget{ID: wiringToggle, Parent: host, Kind: fluidui.ToggleKind, Text: "Connections", Variant: fluidui.Outline, Size: 12, Icons: fluidui.IconSlots{Leading: lucide.Waypoints}, Tooltip: "Shows how the design is wired to Go, and lets you wire it. It is not part of the design", OnEvent: func(ev fluidui.Event) {
		if on, ok := ev.Value.(bool); ok && ev.Type == fluidui.Change {
			e.setWiring(on)
		}
	}}); err != nil {
		return err
	}
	e.syncFrameControls()
	return nil
}

// layoutFrameControls keeps them in the canvas's top right corner.
func (e *Editor) layoutFrameControls(width, height float64) {
	const frameWidth, deviceWidth = 164., 112.
	x := width - frameWidth - frameMargin
	e.widgets[frameControl].Bounds = fluidui.Rect{X: x, Y: frameMargin, W: frameWidth, H: frameControlH}
	e.widgets[frameDevices].Bounds = fluidui.Rect{X: x - deviceWidth - 6, Y: frameMargin, W: deviceWidth, H: frameControlH}
	e.syncFrameControls()
}

func (e *Editor) syncFrameControls() {
	control, devices := e.widgets[frameControl], e.widgets[frameDevices]
	if control == nil || devices == nil {
		return
	}
	choice := e.frameChosen()
	device := choice.Device
	if device == "" {
		device = "phone"
	}
	mobile := choice.Platform == string(fluidui.FrameIOS) || choice.Platform == string(fluidui.FrameAndroid)
	bare := e.Preview || e.stage == stageComponent // a component is on a stage, not in a window
	control.Choice, control.Hidden = choice.Platform, bare
	devices.Choice, devices.Hidden = device, bare || !mobile
	toggle := e.widgets[wiringToggle]
	beside := control.Bounds
	if !devices.Hidden {
		beside = devices.Bounds
	}
	toggle.Checked, toggle.Hidden = e.wiringOn(), e.Preview
	toggle.Bounds = fluidui.Rect{X: beside.X - wiringToggleW - 6, Y: frameMargin, W: wiringToggleW, H: frameControlH}
}
