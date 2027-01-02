package fluidui

import (
	"encoding/hex"
	"fmt"
	"image/color"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"
	"github.com/wailsapp/wails/v3/internal/fluidui/syntax"
)

const (
	terminalDefaultColumns  = 80
	terminalDefaultRows     = 24
	terminalDefaultHistory  = 1000
	terminalMaxColumns      = 4096
	terminalMaxRows         = 4096
	terminalMaxCells        = 2_000_000
	terminalMaxCSIParameter = 1<<16 - 1
)

// TerminalCellWidth returns the logical width of one monospace terminal cell.
// Host resize calculations should use the same advance as the terminal renderer.
func TerminalCellWidth(fontSize float64) float64 { return fontSize * 0.6 }

// TerminalTheme sets the terminal surface and its ANSI 16-color palette.
// Indexed colours 16 to 255 and RGB colours from truecolor sequences are resolved
// independently of this palette. A nil TerminalOptions.Theme follows the
// active UI theme, so light and dark changes update the terminal as well.
type TerminalTheme struct {
	Background, Foreground, Cursor color.NRGBA
	ANSI                           [16]color.NRGBA
}

// TerminalDarkTheme returns a copy of a familiar dark terminal palette.
func TerminalDarkTheme() TerminalTheme {
	return terminalTheme(color.NRGBA{R: 16, G: 20, B: 28, A: 255}, color.NRGBA{R: 220, G: 226, B: 237, A: 255}, color.NRGBA{R: 132, G: 170, B: 255, A: 255})
}

// TerminalLightTheme returns a copy of a high-contrast light terminal palette.
func TerminalLightTheme() TerminalTheme {
	return terminalTheme(color.NRGBA{R: 250, G: 250, B: 248, A: 255}, color.NRGBA{R: 34, G: 39, B: 48, A: 255}, color.NRGBA{R: 44, G: 95, B: 174, A: 255})
}

func terminalTheme(background, foreground, cursor color.NRGBA) TerminalTheme {
	return TerminalTheme{Background: background, Foreground: foreground, Cursor: cursor, ANSI: [16]color.NRGBA{
		RGB(0x1d2021), RGB(0xcc241d), RGB(0x98971a), RGB(0xd79921), RGB(0x458588), RGB(0xb16286), RGB(0x689d6a), RGB(0xa89984),
		RGB(0x928374), RGB(0xfb4934), RGB(0xb8bb26), RGB(0xfabd2f), RGB(0x83a598), RGB(0xd3869b), RGB(0x8ec07c), RGB(0xebdbb2),
	}}
}

// TerminalOptions configures a scrollable native terminal. The
// component renders output written through Terminal.Write; it does not launch
// a process or own a PTY. Call Resize when the connected PTY changes geometry.
type TerminalOptions struct {
	ID, Parent string
	Bounds     Rect
	Flex       *FlexStyle
	Columns    int
	Rows       int
	Scrollback int
	FontSize   float64
	// PauseFollow keeps the current scroll position when new output arrives.
	// By default output follows the newest line.
	PauseFollow bool
	// OnInput receives typed characters and terminal key sequences when the
	// terminal is focused. Connect it to the input side of an application-owned
	// PTY or process session.
	OnInput func(string)
	// OnLocalEchoChanged tells the PTY owner whether typed characters should be
	// echoed locally. Apply the value to the PTY's echo setting so SRM mode 12
	// does not display each input character twice.
	OnLocalEchoChanged func(enabled bool)
	// OnResponse receives replies to terminal capability and cursor-position
	// queries from the connected application.
	OnResponse func(string)
	// OnResize is called when a terminal control sequence changes the cell
	// geometry, such as DEC private mode 3 (80/132-column mode). Applications
	// connected to a PTY should apply the reported size to the PTY.
	OnResize func(columns, rows int)
	// Answerback is sent to the host when it transmits ENQ (Ctrl-E). The
	// default is empty, matching terminals without a configured answerback.
	Answerback string
	// OnTitle receives window-title changes requested with OSC 0 or OSC 2.
	OnTitle func(string)
	// OnLink receives a URI when the user clicks text marked with OSC 8. The
	// application decides whether and how to open the URI.
	OnLink func(string)
	// Theme overrides the inherited UI palette. The value is copied.
	Theme *TerminalTheme
}

// Terminal is a retained ANSI terminal component. Write and SendInput from the
// UI goroutine. Its screen, cursor position and scroll offset survive repaints
// and changes of the active theme.
type Terminal struct {
	ui                      *UI
	root                    *Widget
	content                 *Widget
	parser                  *ansi.Parser
	charsetEscape           []byte
	stringUTF8Remaining     int
	stringC1Offsets         []int
	lines                   [][]terminalCell
	lineFormats             []terminalLineFormat
	style                   terminalStyle
	conformanceLevel        int
	utf8Mode                bool
	theme                   *TerminalTheme
	activePalette           TerminalTheme
	paletteOverrides        [256]color.NRGBA
	paletteOverrideSet      [256]bool
	dynamicColorOverrides   [3]color.NRGBA
	dynamicColorOverrideSet [3]bool
	columns                 int
	rows                    int
	history                 int
	font                    float64
	cursorX                 int
	cursorY                 int
	partialLine             int8
	savedX                  int
	savedY                  int
	savedCursor             *terminalCursorState
	trimmed                 int
	wrap                    bool
	originMode              bool
	columnMode132           bool
	insertMode              bool
	keyboardActionMode      bool
	sendReceiveMode         bool
	lineFeedMode            bool
	protect                 bool
	attributeExtent         int
	autoWrap                bool
	reverseWrap             bool
	reverseVideo            bool
	backarrowSendsBS        bool
	mouseX10                bool
	mouseVT200              bool
	mouseButtonEvent        bool
	mouseAnyEvent           bool
	focusReporting          bool
	metaHighBit             bool
	alternateScroll         bool
	mouseEncoding           int
	mouseButtonDown         bool
	mouseButtonModifiers    Modifiers
	showCur                 bool
	cursorBlinkOverride     int8 // 0 follows DECSCUSR, 1 forces blinking, -1 forces steady.
	blinkSlow               bool // visible cells currently use SGR 5
	blinkRapid              bool // visible cells currently use SGR 6
	blinkSlowPhase          bool
	blinkRapidPhase         bool
	cursorBlinkPhase        bool
	blinkPhaseSet           bool
	cursorStyle             int
	appCursor               bool
	appKeypad               bool
	kittyKeyboardFlags      int
	kittyKeyboardStack      []int
	modifyOtherKeys         int
	sgrStack                []terminalSGRState
	altKeyboardFlags        int
	altKeyboardStack        []int
	bracketedPaste          bool
	synchronizedOutput      bool
	syncFrame               *terminalFrame
	charsets                [4]byte
	charsetExtensions       [4]string
	activeGL                int
	activeGR                int
	singleShift             int
	nationalCharsets        bool
	eightBitControls        bool
	savedPrivateModes       map[int]bool
	altSavedCursor          *terminalCursorState
	lastGraphic             rune
	lastGraphicUndo         terminalGraphicUndo
	marginTop, marginBottom int
	marginLeft, marginRight int
	leftRightMarginMode     bool
	tabStops                map[int]bool
	lineTabStops            []map[int]bool
	tabStopModeMultiple     bool
	verticalTabStops        map[int]bool
	defaultTabStops         bool
	follow                  bool
	onInput                 func(string)
	onResponse              func(string)
	onResize                func(columns, rows int)
	answerback              string
	onTitle                 func(string)
	onLink                  func(string)
	hyperlink               string
	pressedLink             string
	onLocalEchoChanged      func(bool)
	cellW                   float64
	lineH                   float64
	images                  []terminalImage
	selection               terminalSelection
	mainScreen              *terminalScreen
	altScreen               *terminalScreen
	syntaxDoc               syntax.Document
	syntaxText              strings.Builder
	syntax                  syntax.Language
	syntaxKind              syntax.Kind
	syntaxOn                bool
	reading                 terminalReadingCache
}

type terminalScreen struct {
	lines                   [][]terminalCell
	lineFormats             []terminalLineFormat
	cursorX, cursorY        int
	partialLine             int8
	savedX, savedY          int
	marginTop, marginBottom int
	marginLeft, marginRight int
	leftRightMarginMode     bool
	wrap, showCur           bool
	scrollX, scrollY        float64
	follow                  bool
	savedCursor             *terminalCursorState
	lineTabStops            []map[int]bool
	verticalTabStops        map[int]bool
	kittyKeyboardFlags      int
	kittyKeyboardStack      []int
}

type terminalFrame struct {
	lines                 [][]terminalCell
	lineFormats           []terminalLineFormat
	lineStart             int
	cursorX, cursorY      int
	partialLine           int8
	columns               int
	showCursor            bool
	cursorStyle           int
	cursorBlinkOverride   int8
	reverseVideo          bool
	scrollY               float64
	lineHeight, cellWidth float64
	viewportHeight        float64
	images                []terminalImage
	theme                 TerminalTheme
}

type terminalCursorState struct {
	x, y                 int
	partialLine          int8
	wrap, showCur        bool
	originMode, autoWrap bool
	insertMode           bool
	cursorStyle          int
	cursorBlinkOverride  int8
	style                terminalStyle
	charsets             [4]byte
	charsetExtensions    [4]string
	activeGL, activeGR   int
	singleShift          int
	eightBitControls     bool
}

type terminalSelection struct {
	anchorRow, anchorCol int
	activeRow, activeCol int
	selecting            bool
	active               bool
}

type terminalImage struct {
	row           int
	bitmap        *Bitmap
	width, height float64
}

// AddTerminal adds a scrolling terminal to the retained UI. The returned
// component implements io.Writer and can receive arbitrary chunks, including
// ANSI escape sequences split across successive Write calls.
func (ui *UI) AddTerminal(options TerminalOptions) (*Terminal, error) {
	if ui == nil {
		return nil, fmt.Errorf("cannot add a terminal to a nil UI")
	}
	return addMounted[*Terminal](ui, idNewTerminal(options.ID, options))
}

// NewTerminal is a scrolling terminal. Its *Terminal, reached with Into,
// implements io.Writer and accepts ANSI escape sequences split across writes.
// Options.ID is replaced by id.
func NewTerminal(options TerminalOptions) Element {
	return idNewTerminal(placeholderID(), options)
}

// idNewTerminal is NewTerminal with the ID it is given.
func idNewTerminal(id string, options TerminalOptions) Element {
	if id == "" {
		return failedElement(id, fmt.Errorf("terminal ID is required"))
	}
	columns, rows, history, font := options.Columns, options.Rows, options.Scrollback, options.FontSize
	if columns == 0 {
		columns = terminalDefaultColumns
	}
	if rows == 0 {
		rows = terminalDefaultRows
	}
	if history == 0 {
		history = terminalDefaultHistory
	}
	if font == 0 {
		font = 13
	}
	if columns < 1 || columns > terminalMaxColumns || rows < 1 || rows > terminalMaxRows || history < 0 || history > terminalMaxCells/columns || columns*(rows+history) > terminalMaxCells {
		return failedElement(id, fmt.Errorf("terminal dimensions exceed supported limits"))
	}
	if !finite(font) || font < 7 || font > 40 {
		return failedElement(id, fmt.Errorf("terminal font size must be between 7 and 40 logical pixels"))
	}
	t := &Terminal{ui: unmounted, columns: columns, rows: rows, history: history, font: font,
		lineH: math.Ceil(font * 1.55), cellW: TerminalCellWidth(font), follow: !options.PauseFollow,
		showCur: true, autoWrap: true, activeGR: 1, singleShift: -1, marginRight: columns - 1, conformanceLevel: 61, utf8Mode: true,
		sendReceiveMode: true, lines: make([][]terminalCell, rows), lineFormats: make([]terminalLineFormat, rows), lineTabStops: make([]map[int]bool, rows), tabStopModeMultiple: true, parser: ansi.NewParser(),
		onInput: options.OnInput, onResponse: options.OnResponse, onResize: options.OnResize, answerback: options.Answerback,
		onTitle: options.OnTitle, onLink: options.OnLink, onLocalEchoChanged: options.OnLocalEchoChanged}
	t.charsets = [4]byte{'B', 'B', 'B', 'B'}
	t.tabStops = make(map[int]bool, columns/8)
	t.verticalTabStops = make(map[int]bool)
	t.defaultTabStops = true
	for column := 8; column < columns; column += 8 {
		t.tabStops[column] = true
	}
	t.ensureLineTabStops()
	if options.Theme != nil {
		palette := *options.Theme
		t.theme = &palette
		t.activePalette = palette
	} else {
		t.activePalette = TerminalDarkTheme()
	}
	t.parser.SetHandler(ansi.Handler{
		Print:     t.print,
		Execute:   t.execute,
		HandleCsi: t.csi,
		HandleEsc: t.esc,
		HandleOsc: func(command int, data []byte) {
			t.lastGraphicUndo.valid = false
			t.restoreStringC1Bytes(data)
			t.handleOsc(command, data)
		},
		HandleDcs: func(cmd ansi.Cmd, params ansi.Params, data []byte) {
			t.lastGraphicUndo.valid = false
			t.restoreStringC1Bytes(data)
			t.handleDcs(cmd, params, data)
		},
	})
	content := idNewCustom(id+"::screen", t.paint)
	content.Widget.FontFamily = MonospaceFont
	t.content = content.Widget
	t.content.Accessibility = &AccessibilityOptions{Role: AccessibilityTextArea, TextSource: terminalReading{t}}
	root := idScrollArea(id, content).OnScroll(t.scrolled)
	t.root = root.Widget
	// Terminal scrollback keeps wheel easing but does not elastically move past
	// either end, which can make a console feel like the entire panel is bouncing.
	t.root.ScrollArea = &ScrollAreaOptions{
		Behavior: ScrollSmooth, HorizontalElasticity: ScrollElasticNone, VerticalElasticity: ScrollElasticNone,
	}
	t.root.Parent = options.Parent
	if t.onInput != nil || t.onLink != nil {
		wheel := func(_ *UI, _ *Widget, x, y, dx, dy float64) bool { return t.mouseWheel(x, y, dx, dy) }
		pointer := func(ui *UI, _ *Widget, phase pointerPhase, x, y float64) bool {
			if phase != pointerMove || !t.mouseAnyEvent || t.mouseButtonDown || !ui.pointVisible(t.root, x, y) || !ui.containsPoint(t.root, x, y) {
				return false
			}
			localX, localY := ui.inputPoint(t.root, x, y)
			t.sendMouseReport(0, false, true, localX-t.root.Bounds.X, localY-t.root.Bounds.Y, Modifiers{})
			return true
		}
		t.root.component = &componentHooks{text: t.textInput, step: t.stepBlink, stepPending: t.blinkPending, wheel: wheel}
		if t.content.component == nil {
			t.content.component = &componentHooks{wheel: wheel, pointer: pointer}
		} else {
			t.content.component.wheel = wheel
			t.content.component.pointer = pointer
		}
		t.root.OnKey = t.keyInput
		t.root.OnPointer = func(event PointerEvent) bool {
			if t.mouseTrackingEnabled() {
				return t.pointerMouseInput(event)
			}
			switch event.Phase {
			case PointerPress:
				_ = t.ui.Focus(t.root.ID)
				row, column := t.pointerRow(event), t.pointerCol(event)
				t.pressedLink = t.hyperlinkAt(row, column)
				t.selection = terminalSelection{anchorRow: row, anchorCol: column, activeRow: row, activeCol: column, selecting: true, active: true}
				return true
			case PointerMove:
				if t.selection.selecting {
					t.selection.activeRow, t.selection.activeCol = t.pointerRow(event), t.pointerCol(event)
					if t.selection.activeRow != t.selection.anchorRow || t.selection.activeCol != t.selection.anchorCol {
						t.pressedLink = ""
					}
				}
				return true
			case PointerRelease, PointerCancel:
				if t.selection.selecting {
					t.selection.activeRow, t.selection.activeCol = t.pointerRow(event), t.pointerCol(event)
					t.selection.selecting = false
				}
				if event.Phase == PointerRelease && t.pressedLink != "" && t.onLink != nil {
					row, column := t.pointerRow(event), t.pointerCol(event)
					if row == t.selection.anchorRow && column == t.selection.anchorCol && t.hyperlinkAt(row, column) == t.pressedLink {
						t.onLink(t.pressedLink)
					}
				}
				t.pressedLink = ""
				return true
			}
			return true
		}
	}
	if t.content.component == nil {
		t.content.component = &componentHooks{}
	}
	t.content.component.accessible = func(ui *UI, _ *Widget, n *AccessibilityNode) {
		if n.Name == "" {
			n.Name = ui.Locale().Text("terminal")
		}
	}
	previousRootEvent := t.root.OnEvent
	t.root.OnEvent = func(event Event) {
		if previousRootEvent != nil {
			previousRootEvent(event)
		}
		if !t.focusReporting || t.onInput == nil {
			return
		}
		switch event.Type {
		case Focus:
			if !t.ui.windowFocusKnown || t.ui.windowFocused {
				t.onInput(t.csiIntroducer() + "I")
			}
		case Blur:
			if !t.ui.windowFocusKnown || t.ui.windowFocused {
				t.onInput(t.csiIntroducer() + "O")
			}
		case WindowFocus:
			if focused, ok := event.Value.(bool); ok {
				if focused {
					t.onInput(t.csiIntroducer() + "I")
				} else {
					t.onInput(t.csiIntroducer() + "O")
				}
			}
		}
	}
	if options.Bounds != (Rect{}) {
		t.root.Bounds = options.Bounds
	}
	if options.Flex != nil {
		root = root.WithFlex(*options.Flex)
	}
	t.updateExtent()
	return mounted(root, t, func(ui *UI) { t.ui = ui }, nil)
}

func (t *Terminal) pointerRow(event PointerEvent) int {
	return max(0, min(len(t.lines)-1, int(math.Floor((t.root.ScrollY+event.Y-8)/t.lineH))))
}

func (t *Terminal) pointerCol(event PointerEvent) int {
	cellScale := 1.0
	row := t.pointerRow(event)
	if t.lineFormatAt(row) != terminalLineSingle {
		cellScale = 2
	}
	maxColumn := t.columns - 1
	if cellScale == 2 {
		maxColumn = (t.columns+1)/2 - 1
	}
	return max(0, min(maxColumn, int(math.Floor((event.X-8)/(t.cellW*cellScale)))))
}

func (t *Terminal) hyperlinkAt(row, column int) string {
	if row < 0 || row >= len(t.lines) || column < 0 || column >= len(t.lines[row]) {
		return ""
	}
	if t.lines[row][column].continuation && column > 0 {
		column--
	}
	return t.lines[row][column].hyperlink
}

func (t *Terminal) mouseTrackingEnabled() bool {
	return t.mouseX10 || t.mouseVT200 || t.mouseButtonEvent || t.mouseAnyEvent
}

func (t *Terminal) activeMouseTrackingMode() int {
	switch {
	case t.mouseAnyEvent:
		return 1003
	case t.mouseButtonEvent:
		return 1002
	case t.mouseVT200:
		return 1000
	case t.mouseX10:
		return 9
	default:
		return 0
	}
}

func (t *Terminal) pointerMouseInput(event PointerEvent) bool {
	switch event.Phase {
	case PointerPress:
		_ = t.ui.Focus(t.root.ID)
		t.selection = terminalSelection{}
		t.mouseButtonDown = true
		t.mouseButtonModifiers = event.Modifiers
		t.sendMouseReport(0, false, false, event.X, event.Y, event.Modifiers)
	case PointerMove:
		mode := t.activeMouseTrackingMode()
		if mode == 1003 || mode == 1002 && t.mouseButtonDown {
			mods := t.mouseButtonModifiers
			if !t.mouseButtonDown {
				mods = Modifiers{}
			}
			t.sendMouseReport(0, false, true, event.X, event.Y, mods)
		}
	case PointerRelease:
		if t.mouseButtonDown && t.activeMouseTrackingMode() != 9 {
			t.sendMouseReport(0, true, false, event.X, event.Y, t.mouseButtonModifiers)
		}
		t.mouseButtonDown = false
		t.mouseButtonModifiers = Modifiers{}
	case PointerCancel:
		t.mouseButtonDown = false
		t.mouseButtonModifiers = Modifiers{}
	}
	return true
}

func (t *Terminal) mouseWheel(x, y, dx, dy float64) bool {
	if dx == 0 && dy == 0 {
		return false
	}
	// XTerm's alternate-scroll mode converts wheel input to cursor keys while
	// a full-screen application is active and has not enabled mouse tracking.
	// This lets menus and editors without mouse support remain navigable.
	if t.alternateScroll && t.mainScreen != nil && t.onInput != nil && !t.mouseTrackingEnabled() && dy != 0 {
		key := KeyUp
		if dy > 0 {
			key = KeyDown
		}
		return t.keyInput(key, Modifiers{})
	}
	if !t.mouseTrackingEnabled() || t.onInput == nil || dx == 0 && dy == 0 {
		return false
	}
	localX, localY := t.ui.inputPoint(t.root, x, y)
	localX, localY = localX-t.root.Bounds.X, localY-t.root.Bounds.Y
	if dy != 0 {
		button := 64
		if dy > 0 {
			button = 65
		}
		t.sendMouseReport(button, false, false, localX, localY, Modifiers{})
	}
	if dx != 0 {
		button := 66
		if dx > 0 {
			button = 67
		}
		t.sendMouseReport(button, false, false, localX, localY, Modifiers{})
	}
	return true
}

func (t *Terminal) sendMouseReport(button int, release, motion bool, x, y float64, modifiers Modifiers) {
	if t.onInput == nil {
		return
	}
	column := clampInt(int(math.Floor((x-8)/t.cellW))+1, 1, t.columns)
	row := clampInt(int(math.Floor((y-8)/t.lineH))+1, 1, t.rows)
	code := button
	modifierCode := 0
	if modifiers.Shift {
		modifierCode += 4
	}
	if modifiers.Alt {
		modifierCode += 8
	}
	if modifiers.Control {
		modifierCode += 16
	}
	code += modifierCode
	if motion {
		code += 32
	}
	final := "M"
	switch t.mouseEncoding {
	case 1006:
		if release {
			final = "m"
		}
		t.onInput(fmt.Sprintf("%s<%d;%d;%d%s", t.csiIntroducer(), code, column, row, final))
	case 1016:
		if release {
			final = "m"
		}
		t.onInput(fmt.Sprintf("%s<%d;%d;%d%s", t.csiIntroducer(), code, int(math.Round(x)), int(math.Round(y)), final))
	case 1015:
		if release {
			code = 3 + modifierCode
		}
		t.onInput(fmt.Sprintf("%s%d;%d;%dM", t.csiIntroducer(), code+32, column, row))
	default:
		if release {
			code = 3 + modifierCode
		}
		values := []int{code + 32, column + 32, row + 32}
		var report strings.Builder
		report.WriteString(t.csiIntroducer())
		report.WriteByte('M')
		for _, value := range values {
			if t.mouseEncoding == 1005 {
				report.WriteRune(rune(value))
			} else {
				report.WriteByte(byte(clampInt(value, 0, 255)))
			}
		}
		t.onInput(report.String())
	}
}

// CopySelection copies the selected terminal cells to the host clipboard.
// It returns false when there is no non-empty selection or clipboard support.
func (t *Terminal) CopySelection() bool {
	if t == nil || !t.selection.active || t.ui == nil || t.ui.Clipboard == nil {
		return false
	}
	startRow, startCol := t.selection.anchorRow, t.selection.anchorCol
	endRow, endCol := t.selection.activeRow, t.selection.activeCol
	if startRow > endRow || startRow == endRow && startCol > endCol {
		startRow, endRow = endRow, startRow
		startCol, endCol = endCol, startCol
	}
	if startRow == endRow && startCol == endCol {
		return false
	}
	var out strings.Builder
	for row := startRow; row <= endRow && row < len(t.lines); row++ {
		if row > startRow {
			out.WriteByte('\n')
		}
		line := t.lines[row]
		from, to := 0, t.columns
		if row == startRow {
			from = startCol
		}
		if row == endRow {
			to = endCol + 1
		}
		for col := from; col < to; col++ {
			if col < len(line) {
				if !line[col].continuation {
					if line[col].text == "" {
						out.WriteByte(' ')
					} else {
						out.WriteString(line[col].text)
					}
				}
			} else {
				out.WriteByte(' ')
			}
		}
	}
	if out.Len() == 0 {
		return false
	}
	return t.ui.Clipboard.WriteText(out.String()) == nil
}

// Root returns the terminal's scroll-area widget for composition and lookup.
func (t *Terminal) Root() *Widget { return t.root }

// SendInput writes bytes to the application's input handler. It is useful for
// forwarding paste, mouse reports or other input that is not a key event.
func (t *Terminal) SendInput(data string) error {
	if err := t.registered(); err != nil {
		return err
	}
	if t.onInput != nil && data != "" {
		t.onInput(data)
	}
	return nil
}

// SendPaste forwards pasted text using bracketed-paste markers when the
// connected application has enabled that terminal mode.
func (t *Terminal) SendPaste(text string) error {
	if err := t.registered(); err != nil {
		return err
	}
	if t.bracketedPaste {
		csi := t.csiIntroducer()
		text = csi + "200~" + text + csi + "201~"
	}
	return t.SendInput(text)
}

// Write consumes UTF-8 text and ANSI control sequences. ISO-2022 ESC %@ and
// ESC % G switch the input encoding between ISO-8859-1 and UTF-8. SGR
// rendition supports standard and bright colours, 256-color and truecolor foreground/background,
// bold, faint, italic, underline, inverse and strike-through. Cursor movement,
// line/screen erasure, insert/delete and scrolling sequences update the buffer.
func (t *Terminal) Write(p []byte) (int, error) {
	if t == nil || t.ui == nil || t.root == nil || t.ui.byID[t.root.ID] != t.root {
		return 0, fmt.Errorf("terminal is no longer registered")
	}
	if len(p) == 0 {
		return 0, nil
	}
	oldTop := t.root.ScrollY
	trimmed := t.trimmed
	t.reading.stale = true
	for _, b := range p {
		t.advanceOutputByte(b)
	}
	t.trimHistory()
	t.updateExtent()
	if t.mainScreen != nil {
		_ = t.ui.ScrollTo(t.root.ID, 0, 0)
	} else if t.follow {
		_ = t.ui.ScrollTo(t.root.ID, t.root.ScrollX, math.Max(0, t.root.ContentHeight-t.ui.scrollViewport(t.root).H))
	} else if t.trimmed > trimmed && t.root.ScrollY > 0 {
		// When the oldest row is evicted, keep the same visible content anchored.
		_ = t.ui.ScrollTo(t.root.ID, t.root.ScrollX, max(0, oldTop-float64(t.trimmed-trimmed)*t.lineH))
	}
	return len(p), nil
}

func (t *Terminal) advanceOutputByte(b byte) {
	if len(t.charsetEscape) > 0 {
		pending := t.charsetEscape
		if len(pending) == 1 && pending[0] == 0x1b {
			if strings.ContainsRune("()*+", rune(b)) {
				t.charsetEscape = append(pending, b)
				return
			}
			t.charsetEscape = nil
			t.advanceParserByte(0x1b)
			t.advanceOutputByte(b)
			return
		}
		if b >= 0x20 && b <= 0x2f && len(pending) < 16 {
			t.charsetEscape = append(pending, b)
			return
		}
		if b >= 0x30 && b <= 0x7e {
			if len(pending) == 2 {
				// The parser handles the common two-byte SCS form and calls esc.
				t.charsetEscape = nil
				for _, pendingByte := range pending {
					t.advanceParserByte(pendingByte)
				}
				t.advanceParserByte(b)
				return
			}
			index := strings.IndexByte("()*+", pending[1])
			designation := string(pending[2:]) + string(b)
			t.charsetEscape = nil
			if index >= 0 {
				t.charsetExtensions[index] = designation
				t.charsets[index] = 0
				return
			}
		}
		// An incomplete or malformed candidate is ordinary escape input. Replay
		// it through the ANSI parser before processing the byte that ended it.
		t.charsetEscape = nil
		for _, pendingByte := range pending {
			t.advanceParserByte(pendingByte)
		}
		t.advanceOutputByte(b)
		return
	}
	if !t.utf8Mode && b >= 0xa0 {
		// ISO 2022's ESC %@ selects the single-byte ISO-8859-1 repertoire.
		// Convert its printable upper half to UTF-8 before handing it to the
		// parser, which otherwise interprets the byte as malformed UTF-8.
		for _, encoded := range []byte(string(rune(b))) {
			t.advanceParserByte(encoded)
		}
		return
	}
	if b == 0x1b && t.parser.StateName() == "GroundState" {
		t.charsetEscape = []byte{b}
		return
	}
	t.advanceParserByte(b)
}

func (t *Terminal) advanceParserByte(b byte) {
	state := t.parser.StateName()
	inString := terminalParserStringState(state)
	if !inString {
		t.stringUTF8Remaining = 0
		t.stringC1Offsets = nil
	}
	if t.conformanceLevel < 62 && b >= 0x80 && b <= 0x9f && state != "Utf8State" && !inString {
		return
	}
	if inString {
		continuation := t.stringUTF8Remaining > 0 && b&0xc0 == 0x80
		if continuation {
			t.stringUTF8Remaining--
		} else {
			t.stringUTF8Remaining = 0
			switch {
			case b >= 0xc2 && b <= 0xdf:
				t.stringUTF8Remaining = 1
			case b >= 0xe0 && b <= 0xef:
				t.stringUTF8Remaining = 2
			case b >= 0xf0 && b <= 0xf4:
				t.stringUTF8Remaining = 3
			}
		}
		if b == 0x9c {
			if continuation {
				if state == "OscStringState" || state == "DcsStringState" {
					t.stringC1Offsets = append(t.stringC1Offsets, len(t.parser.Data()))
				}
				b = 0xff // Keep a UTF-8 continuation byte from terminating an 8-bit string.
			} else if t.conformanceLevel < 62 {
				return // ST is 7-bit-only at this conformance level.
			}
		}
	}
	// x/ansi's parser executes C0 controls without leaving a CSI/ESC state,
	// but its ExecuteAction also replaces the in-progress command byte. That
	// corrupts the sequence's final byte (for example, CSI 2 BS C becomes
	// CSI 2 K). Execute these controls here and leave the parser untouched so
	// it retains its parameters and intermediate bytes until the final arrives.
	if terminalParserExecutesC0InSequence(state, b) {
		t.execute(b)
		return
	}
	t.parser.Advance(b)
	newState := t.parser.StateName()
	if inString != terminalParserStringState(newState) {
		t.stringUTF8Remaining = 0
		t.stringC1Offsets = nil
	}
}

func terminalParserExecutesC0InSequence(state string, b byte) bool {
	if state != "EscapeState" && state != "EscapeIntermediateState" &&
		state != "CsiEntryState" && state != "CsiParamState" && state != "CsiIntermediateState" {
		return false
	}
	return b <= 0x17 || b == 0x19 || b >= 0x1c && b <= 0x1f
}

func (t *Terminal) restoreStringC1Bytes(data []byte) {
	for _, offset := range t.stringC1Offsets {
		if offset < len(data) && data[offset] == 0xff {
			data[offset] = 0x9c
		}
	}
	t.stringC1Offsets = nil
}

// WriteImage inserts an image at the current output position and reserves
// scrollback rows for it, so later text continues below the image.
func (t *Terminal) WriteImage(bitmap *Bitmap) error {
	if err := t.registered(); err != nil {
		return err
	}
	width, height := bitmap.Size()
	if width <= 0 || height <= 0 {
		return fmt.Errorf("terminal image is empty")
	}
	maxWidth := float64(t.columns) * t.cellW
	maxHeight := 480.0
	scale := math.Min(1, math.Min(maxWidth/float64(width), maxHeight/float64(height)))
	if t.cursorX > 0 || t.wrap {
		t.lineFeed()
	}
	image := terminalImage{row: t.cursorY, bitmap: bitmap, width: float64(width) * scale, height: float64(height) * scale}
	t.images = append(t.images, image)
	t.reading.stale = true
	rows := max(1, int(math.Ceil(image.height/t.lineH)))
	for range rows {
		t.lineFeed()
	}
	t.cursorX = 0
	t.trimHistory()
	t.updateExtent()
	if t.follow {
		return t.ui.ScrollTo(t.root.ID, t.root.ScrollX, math.Max(0, t.root.ContentHeight-t.ui.scrollViewport(t.root).H))
	}
	return nil
}

// Clear empties the scrollback and homes the cursor without changing its SGR
// style, matching the common CSI 2J + home terminal sequence.
func (t *Terminal) Clear() error {
	if err := t.registered(); err != nil {
		return err
	}
	t.reading.stale = true
	t.lines = make([][]terminalCell, t.rows)
	t.lineFormats = make([]terminalLineFormat, t.rows)
	t.cursorX, t.cursorY = 0, 0
	t.wrap = false
	t.updateExtent()
	return t.ui.ScrollTo(t.root.ID, 0, 0)
}

// Resize changes the terminal's cell geometry while retaining visible text.
// Columns and rows must be positive and stay within the component's memory cap.
func (t *Terminal) Resize(columns, rows int) error {
	if err := t.registered(); err != nil {
		return err
	}
	if columns < 1 || columns > terminalMaxColumns || rows < 1 || rows > terminalMaxRows || columns*(rows+t.history) > terminalMaxCells {
		return fmt.Errorf("terminal dimensions exceed supported limits")
	}
	// The initial screen is padded to its original height even though it may
	// contain only a prompt on the first row. If that padding survives a
	// shrinking resize, screenTop treats the blank rows as scrollback and moves
	// the cursor down. Interactive shells redraw their prompt after SIGWINCH, so
	// each resize would leave another prompt on the next row. Discard only the
	// blank padding when there is no scrollback; populated history stays intact.
	if rows < t.rows && len(t.lines) <= t.rows {
		for len(t.lines) > rows && terminalLineIsBlank(t.lines[len(t.lines)-1]) {
			t.lines = t.lines[:len(t.lines)-1]
		}
	}
	t.reading.stale = true
	t.ensureLineFormats()
	oldColumns := t.columns
	t.columns, t.rows = columns, rows
	// Keep inactive buffers in the same geometry as the visible buffer. Full
	// screen applications commonly switch buffers immediately after SIGWINCH;
	// leaving the cached buffer at its old width makes the first repaint use a
	// mixture of old and new cell coordinates.
	t.marginTop, t.marginBottom = terminalResizeVerticalMargins(t.marginTop, t.marginBottom, rows)
	t.marginLeft, t.marginRight = terminalResizeMargins(t.marginLeft, t.marginRight, columns, t.leftRightMarginMode)
	if t.mainScreen != nil {
		t.mainScreen.marginLeft, t.mainScreen.marginRight = terminalResizeMargins(
			t.mainScreen.marginLeft, t.mainScreen.marginRight, columns, t.mainScreen.leftRightMarginMode,
		)
	}
	if t.defaultTabStops && columns > oldColumns {
		for column := (oldColumns + 7) / 8 * 8; column < columns; column += 8 {
			t.tabStops[column] = true
			for _, stops := range t.lineTabStops {
				stops[column] = true
			}
		}
	}
	resizeSavedScreen(t.mainScreen, columns, rows, false, t.tabStops, oldColumns, t.defaultTabStops)
	resizeSavedScreen(t.altScreen, columns, rows, true, t.tabStops, oldColumns, t.defaultTabStops)
	t.cursorX = min(t.cursorX, columns-1)
	for len(t.lines) < rows {
		t.lines = append(t.lines, nil)
	}
	t.ensureLineFormats()
	for i := range t.lines {
		t.lines[i] = t.lines[i][:min(len(t.lines[i]), columns)]
		t.repairWideCells(i)
	}
	t.trimHistory()
	t.cursorY = clampInt(t.cursorY, t.screenTop(), t.screenBottom())
	t.savedY = clampInt(t.savedY, t.screenTop(), t.screenBottom())
	t.updateExtent()
	if t.mainScreen != nil {
		return t.ui.ScrollTo(t.root.ID, 0, 0)
	}
	if t.follow {
		return t.ui.ScrollTo(t.root.ID, t.root.ScrollX, math.Max(0, t.root.ContentHeight-t.ui.scrollViewport(t.root).H))
	}
	return t.ui.ScrollTo(t.root.ID, t.root.ScrollX, t.root.ScrollY)
}

func resizeSavedScreen(screen *terminalScreen, columns, rows int, alternate bool, defaultTabStops map[int]bool, oldColumns int, addDefaultTabStops bool) {
	if screen == nil {
		return
	}
	for row := range screen.lines {
		line := screen.lines[row]
		if len(line) > columns {
			line = line[:columns]
		}
		// A resize can cut off one half of a wide character. Clear the
		// orphaned cell so switching back cannot expose a malformed glyph.
		for column := range line {
			if line[column].continuation && (column == 0 || line[column-1].continuation || ansi.StringWidth(line[column-1].text) < 2) {
				line[column] = terminalCell{}
			} else if !line[column].continuation && ansi.StringWidth(line[column].text) > 1 &&
				(column+1 >= len(line) || !line[column+1].continuation) {
				line[column] = terminalCell{}
			}
		}
		screen.lines[row] = line
	}
	for len(screen.lines) < rows {
		screen.lines = append(screen.lines, nil)
	}
	for len(screen.lineFormats) < len(screen.lines) {
		screen.lineFormats = append(screen.lineFormats, terminalLineSingle)
	}
	if len(screen.lineFormats) > len(screen.lines) {
		screen.lineFormats = screen.lineFormats[:len(screen.lines)]
	}
	for len(screen.lineTabStops) < len(screen.lines) {
		screen.lineTabStops = append(screen.lineTabStops, cloneTerminalTabStops(defaultTabStops))
	}
	if len(screen.lineTabStops) > len(screen.lines) {
		screen.lineTabStops = screen.lineTabStops[:len(screen.lines)]
	}
	if addDefaultTabStops && columns > oldColumns {
		for column := (oldColumns + 7) / 8 * 8; column < columns; column += 8 {
			for _, stops := range screen.lineTabStops {
				stops[column] = true
			}
		}
	}
	screen.cursorX = min(screen.cursorX, columns-1)
	screen.savedX = min(screen.savedX, columns-1)
	screen.marginLeft, screen.marginRight = terminalResizeMargins(
		screen.marginLeft, screen.marginRight, columns, screen.leftRightMarginMode,
	)
	screen.marginTop, screen.marginBottom = terminalResizeVerticalMargins(screen.marginTop, screen.marginBottom, rows)
	top := max(0, len(screen.lines)-rows)
	if alternate {
		top = 0
	}
	bottom := min(len(screen.lines)-1, top+rows-1)
	screen.cursorY = clampInt(screen.cursorY, top, bottom)
	screen.savedY = clampInt(screen.savedY, top, bottom)
	if screen.savedCursor != nil {
		screen.savedCursor.x = min(screen.savedCursor.x, columns-1)
		screen.savedCursor.y = clampInt(screen.savedCursor.y, top, bottom)
	}
}

func terminalResizeMargins(left, right, columns int, enabled bool) (int, int) {
	if !enabled || columns < 1 {
		return 0, max(0, columns-1)
	}
	left = clampInt(left, 0, columns-1)
	right = clampInt(right, 0, columns-1)
	if right <= left {
		return 0, columns - 1
	}
	return left, right
}

func terminalResizeVerticalMargins(top, bottom, rows int) (int, int) {
	if bottom <= top {
		return 0, 0
	}
	top = clampInt(top, 0, rows-1)
	bottom = clampInt(bottom, 0, rows-1)
	if bottom <= top {
		return 0, 0
	}
	return top, bottom
}

func terminalLineIsBlank(line []terminalCell) bool {
	for _, cell := range line {
		if cell != (terminalCell{}) {
			return false
		}
	}
	return true
}

// SetFollowOutput controls whether incoming output keeps the view at the tail.
func (t *Terminal) SetFollowOutput(follow bool) error {
	if err := t.registered(); err != nil {
		return err
	}
	if t.mainScreen != nil {
		t.follow = false
		return t.ui.ScrollTo(t.root.ID, 0, 0)
	}
	t.follow = follow
	if follow {
		return t.ui.ScrollTo(t.root.ID, t.root.ScrollX, math.Max(0, t.root.ContentHeight-t.ui.scrollViewport(t.root).H))
	}
	return nil
}

// SetTheme replaces the custom palette. Pass nil to inherit the active UI
// theme. The supplied value is copied, so later caller mutations do not affect
// the terminal.
func (t *Terminal) SetTheme(theme *TerminalTheme) error {
	if err := t.registered(); err != nil {
		return err
	}
	if theme == nil {
		t.theme = nil
	} else {
		copy := *theme
		t.theme = &copy
	}
	return nil
}

func (t *Terminal) registered() error {
	if t == nil || t.ui == nil || t.root == nil || t.ui.byID[t.root.ID] != t.root {
		return fmt.Errorf("terminal is no longer registered")
	}
	return nil
}

func (t *Terminal) scrolled(offset ScrollOffset) {
	if t.mainScreen != nil {
		t.follow = false
		if offset.X != 0 || offset.Y != 0 {
			_ = t.ui.ScrollTo(t.root.ID, 0, 0)
		}
		return
	}
	bottom := math.Max(0, t.root.ContentHeight-t.ui.scrollViewport(t.root).H)
	t.follow = offset.Y >= bottom-math.Max(1, t.lineH/2)
}

func (t *Terminal) textInput(_ *UI, _ *Widget, text string, modifiers Modifiers) {
	if t.onInput == nil || text == "" || t.keyboardActionMode {
		return
	}
	if t.kittyKeyboardFlags == 0 && t.modifyOtherKeysApplies(modifiers) {
		for _, r := range text {
			t.sendModifyOtherKey(int(r), modifiers)
		}
		return
	}
	if t.kittyKeyboardFlags&kittyKeyboardReportAllKeys != 0 {
		for _, r := range text {
			code := int(r)
			sequence := fmt.Sprintf("%s%d;%du", t.csiIntroducer(), code, terminalModifier(modifiers))
			if t.kittyKeyboardFlags&kittyKeyboardReportText != 0 {
				sequence = fmt.Sprintf("%s%d;%d;%du", t.csiIntroducer(), code, terminalModifier(modifiers), code)
			}
			t.onInput(sequence)
		}
		return
	}
	if (modifiers.Alt || modifiers.Meta) && !modifiers.Control {
		if t.metaHighBit && terminalASCII(text) {
			encoded := []byte(text)
			for i := range encoded {
				encoded[i] |= 0x80
			}
			text = string(encoded)
		} else {
			text = "\x1b" + text
		}
	}
	t.onInput(text)
}

func terminalASCII(text string) bool {
	for i := 0; i < len(text); i++ {
		if text[i] >= 0x80 {
			return false
		}
	}
	return true
}

func (t *Terminal) keyInput(key Key, modifiers Modifiers) bool {
	if t.onInput == nil {
		return false
	}
	if t.keyboardActionMode {
		return true
	}
	if t.kittyKeyboardFlags == 0 {
		code := 0
		if key == KeyTab && t.modifyOtherKeysApplies(modifiers) {
			code = '\t'
		} else if modifiers.Control && t.modifyOtherKeys >= 2 {
			if len(key) == 1 {
				code = int(key[0])
			} else if key == KeySpace {
				code = ' '
			}
		}
		if code != 0 {
			t.sendModifyOtherKey(code, modifiers)
			return true
		}
	}
	kittyFunctionalKeys := t.kittyKeyboardFlags&(kittyKeyboardDisambiguate|kittyKeyboardReportAllKeys) != 0
	if kittyFunctionalKeys {
		code := 0
		switch key {
		case KeyEscape:
			code = 27
		case KeyEnter:
			code = 13
		case KeyTab:
			code = 9
		case KeyBackspace:
			code = 127
		}
		if code != 0 {
			modifier := terminalModifier(modifiers)
			if modifier == 1 {
				t.onInput(fmt.Sprintf("%s%du", t.csiIntroducer(), code))
			} else {
				t.onInput(fmt.Sprintf("%s%d;%du", t.csiIntroducer(), code, modifier))
			}
			return true
		}
	}
	if modifiers.Control && !modifiers.Alt {
		if value, ok := terminalControlKey(key); ok {
			if kittyFunctionalKeys {
				code := 0
				if len(key) == 1 {
					code = int(key[0])
				} else if key == KeySpace {
					code = ' '
				}
				if code != 0 {
					t.onInput(fmt.Sprintf("%s%d;%du", t.csiIntroducer(), code, terminalModifier(modifiers)))
					return true
				}
			}
			t.onInput(string([]byte{value}))
			return true
		}
	}
	sequence := ""
	switch key {
	case KeyEnter:
		sequence = "\r"
	case KeyTab:
		if modifiers.Shift {
			sequence = t.csiIntroducer() + "Z"
		} else {
			sequence = "\t"
		}
	case KeyEscape:
		sequence = "\x1b"
	case KeyNumpadEnter:
		if t.appKeypad {
			sequence = t.keypadSequence('M', modifiers)
		} else {
			sequence = "\r"
		}
	case KeyBackspace:
		sequence = "\x7f"
		if t.backarrowSendsBS {
			sequence = "\b"
		}
	case KeyInsert:
		sequence = t.modifierSequence("2", modifiers)
	case KeyDelete:
		sequence = t.modifierSequence("3", modifiers)
	case KeyUp:
		sequence = t.cursorKey('A', modifiers, t.appCursor && !kittyFunctionalKeys)
	case KeyDown:
		sequence = t.cursorKey('B', modifiers, t.appCursor && !kittyFunctionalKeys)
	case KeyRight:
		sequence = t.cursorKey('C', modifiers, t.appCursor && !kittyFunctionalKeys)
	case KeyLeft:
		sequence = t.cursorKey('D', modifiers, t.appCursor && !kittyFunctionalKeys)
	case KeyHome:
		sequence = t.cursorKey('H', modifiers, t.appCursor && !kittyFunctionalKeys)
	case KeyEnd:
		sequence = t.cursorKey('F', modifiers, t.appCursor && !kittyFunctionalKeys)
	case KeyPageUp:
		sequence = t.modifierSequence("5", modifiers)
	case KeyPageDown:
		sequence = t.modifierSequence("6", modifiers)
	case KeyF1, KeyF2, KeyF3, KeyF4:
		final := map[Key]byte{KeyF1: 'P', KeyF2: 'Q', KeyF3: 'R', KeyF4: 'S'}[key]
		sequence = t.cursorKey(final, modifiers, !kittyFunctionalKeys)
	case KeyF5, KeyF6, KeyF7, KeyF8, KeyF9, KeyF10, KeyF11, KeyF12:
		number := map[Key]string{
			KeyF5: "15", KeyF6: "17", KeyF7: "18", KeyF8: "19",
			KeyF9: "20", KeyF10: "21", KeyF11: "23", KeyF12: "24",
		}[key]
		sequence = t.modifierSequence(number, modifiers)
	case KeyNumpad0, KeyNumpad1, KeyNumpad2, KeyNumpad3, KeyNumpad4,
		KeyNumpad5, KeyNumpad6, KeyNumpad7, KeyNumpad8, KeyNumpad9,
		KeyNumpadDecimal, KeyNumpadDivide, KeyNumpadMultiply, KeyNumpadSubtract,
		KeyNumpadAdd, KeyNumpadEqual:
		if t.appKeypad {
			final := map[Key]byte{
				KeyNumpad0: 'p', KeyNumpad1: 'q', KeyNumpad2: 'r', KeyNumpad3: 's',
				KeyNumpad4: 't', KeyNumpad5: 'u', KeyNumpad6: 'v', KeyNumpad7: 'w',
				KeyNumpad8: 'x', KeyNumpad9: 'y', KeyNumpadDecimal: 'n',
				KeyNumpadDivide: 'o', KeyNumpadMultiply: 'j', KeyNumpadSubtract: 'm',
				KeyNumpadAdd: 'k', KeyNumpadEqual: 'X',
			}[key]
			sequence = t.keypadSequence(final, modifiers)
		}
	default:
		return false
	}
	if sequence != "" {
		t.onInput(sequence)
		return true
	}
	return false
}

func (t *Terminal) setSendReceiveMode(enabled bool) {
	if t.sendReceiveMode == enabled {
		return
	}
	t.sendReceiveMode = enabled
	if t.onLocalEchoChanged != nil {
		t.onLocalEchoChanged(!enabled)
	}
}

func (t *Terminal) modifyOtherKeysApplies(modifiers Modifiers) bool {
	switch t.modifyOtherKeys {
	case 1:
		return modifiers.Alt || modifiers.Meta
	case 2:
		return modifiers != (Modifiers{})
	case 3:
		return true
	default:
		return false
	}
}

func (t *Terminal) sendModifyOtherKey(code int, modifiers Modifiers) {
	t.onInput(fmt.Sprintf("%s27;%d;%d~", t.csiIntroducer(), terminalModifier(modifiers), code))
}

func (t *Terminal) cursorKey(final byte, modifiers Modifiers, application bool) string {
	modifier := terminalModifier(modifiers)
	if modifier == 1 {
		if application {
			return t.ss3Introducer() + string(final)
		}
		return t.csiIntroducer() + string(final)
	}
	return fmt.Sprintf("%s1;%d%c", t.csiIntroducer(), modifier, final)
}

func (t *Terminal) keypadSequence(final byte, modifiers Modifiers) string {
	modifier := terminalModifier(modifiers)
	if modifier == 1 {
		return t.ss3Introducer() + string(final)
	}
	return fmt.Sprintf("%s1;%d%c", t.csiIntroducer(), modifier, final)
}

func (t *Terminal) modifierSequence(number string, modifiers Modifiers) string {
	modifier := terminalModifier(modifiers)
	if modifier == 1 {
		return t.csiIntroducer() + number + "~"
	}
	return fmt.Sprintf("%s%s;%d~", t.csiIntroducer(), number, modifier)
}

func (t *Terminal) csiIntroducer() string {
	if t.eightBitControls {
		return "\x9b"
	}
	return "\x1b["
}

func (t *Terminal) ss3Introducer() string {
	if t.eightBitControls {
		return "\x8f"
	}
	return "\x1bO"
}

func (t *Terminal) oscIntroducer() string {
	if t.eightBitControls {
		return "\x9d"
	}
	return "\x1b]"
}

func (t *Terminal) dcsIntroducer() string {
	if t.eightBitControls {
		return "\x90"
	}
	return "\x1bP"
}

func (t *Terminal) stringTerminator() string {
	if t.eightBitControls {
		return "\x9c"
	}
	return "\x1b\\"
}

func terminalModifier(modifiers Modifiers) int {
	value := 1
	if modifiers.Shift {
		value += 1
	}
	if modifiers.Alt {
		value += 2
	}
	if modifiers.Control {
		value += 4
	}
	if modifiers.Meta {
		value += 8
	}
	return value
}

func terminalControlKey(key Key) (byte, bool) {
	if len(key) == 1 && key[0] >= 'a' && key[0] <= 'z' {
		return key[0] - 'a' + 1, true
	}
	switch key {
	case KeySpace:
		return 0, true
	default:
		return 0, false
	}
}

func (t *Terminal) updateExtent() {
	lines := max(t.rows, len(t.lines))
	width := float64(t.columns)*t.cellW + 16
	height := float64(lines)*t.lineH + 16
	t.content.Bounds.W, t.content.Bounds.H = width, height
	t.root.ContentWidth, t.root.ContentHeight = width, height
}

func (t *Terminal) trimHistory() {
	limit := t.rows + t.history
	if len(t.lines) <= limit {
		return
	}
	t.dropRows(len(t.lines) - limit)
}

// dropRows removes rows from the start of the active buffer and keeps every
// row-indexed terminal state aligned with the surviving content.
func (t *Terminal) dropRows(drop int) {
	drop = min(max(drop, 0), len(t.lines))
	if drop == 0 {
		return
	}
	t.ensureLineFormats()
	copy(t.lines, t.lines[drop:])
	t.lines = t.lines[:len(t.lines)-drop]
	copy(t.lineFormats, t.lineFormats[drop:])
	t.lineFormats = t.lineFormats[:len(t.lineFormats)-drop]
	copy(t.lineTabStops, t.lineTabStops[drop:])
	t.lineTabStops = t.lineTabStops[:len(t.lineTabStops)-drop]
	t.trimmed += drop
	t.cursorY = max(0, t.cursorY-drop)
	t.savedY = max(0, t.savedY-drop)
	if t.savedCursor != nil {
		t.savedCursor.y = max(0, t.savedCursor.y-drop)
	}
	images := t.images[:0]
	for _, image := range t.images {
		if image.row >= drop {
			image.row -= drop
			images = append(images, image)
		}
	}
	t.images = images
	if t.selection.active {
		if t.selection.anchorRow < drop || t.selection.activeRow < drop {
			t.selection = terminalSelection{}
		} else {
			t.selection.anchorRow -= drop
			t.selection.activeRow -= drop
		}
	}
}

func (t *Terminal) screenTop() int {
	if t.mainScreen != nil {
		return 0
	}
	return max(0, len(t.lines)-t.rows)
}

func (t *Terminal) screenBottom() int {
	return min(len(t.lines)-1, t.screenTop()+t.rows-1)
}

func (t *Terminal) scrollRegion() (top, bottom int) {
	top, bottom = t.screenTop(), t.screenBottom()
	if t.marginBottom > t.marginTop {
		top = min(bottom, top+t.marginTop)
		bottom = min(bottom, t.screenTop()+t.marginBottom)
	}
	return top, max(top, bottom)
}

func (t *Terminal) scrollRegionTop() int {
	top, _ := t.scrollRegion()
	return top
}

func (t *Terminal) cursorVerticalBounds() (top, bottom int) {
	if t.originMode {
		return t.scrollRegion()
	}
	return t.screenTop(), t.screenBottom()
}

func (t *Terminal) cursorReportPosition() (row, column int) {
	top, left := t.screenTop(), 0
	if t.originMode {
		top = t.scrollRegionTop()
		if t.leftRightMarginMode {
			left = t.marginLeft
		}
	}
	return t.cursorY - top + 1, t.cursorX - left + 1
}

// cursorUpLimit and cursorDownLimit apply VT's cursor-relative margin rules.
// These differ from CUP/VPA: relative motion is constrained by the nearest
// scroll margin even when origin mode is disabled, while motion that starts
// outside that margin is constrained by the physical screen edge.
func (t *Terminal) cursorUpLimit() int {
	top, _ := t.scrollRegion()
	if t.cursorY >= top {
		return top
	}
	return t.screenTop()
}

func (t *Terminal) cursorDownLimit() int {
	_, bottom := t.scrollRegion()
	if t.cursorY <= bottom {
		return bottom
	}
	return t.screenBottom()
}

func (t *Terminal) cursorHorizontalBounds() (left, right int) {
	left, right = 0, t.columns-1
	if t.leftRightMarginMode && t.marginRight > t.marginLeft {
		left, right = t.marginLeft, t.marginRight
	}
	if t.lineFormatAt(t.cursorY) != terminalLineSingle {
		right = min(right, (t.columns+1)/2-1)
	}
	return left, right
}

func (t *Terminal) cursorAddressHorizontalBounds() (left, right int) {
	left, right = 0, t.columns-1
	if t.originMode && t.leftRightMarginMode && t.marginRight > t.marginLeft {
		left, right = t.marginLeft, t.marginRight
	}
	if t.lineFormatAt(t.cursorY) != terminalLineSingle {
		right = min(right, (t.columns+1)/2-1)
	}
	return left, right
}

func (t *Terminal) cursorLeftLimit() int {
	left, _ := t.cursorHorizontalBounds()
	if t.cursorX >= left {
		return left
	}
	return 0
}

func (t *Terminal) cursorRightLimit() int {
	_, right := t.cursorHorizontalBounds()
	if t.lineFormatAt(t.cursorY) != terminalLineSingle {
		return right
	}
	if t.cursorX > right {
		return t.columns - 1
	}
	return right
}

func (t *Terminal) cursorWithinHorizontalMargins() bool {
	if !t.leftRightMarginMode || t.marginRight <= t.marginLeft {
		return true
	}
	return t.cursorX >= t.marginLeft && t.cursorX <= t.marginRight
}

// clearWrap resolves the pending-wrap representation used by printCell. A
// wrapped cursor is stored one cell beyond the right edge; control sequences
// that cancel wrapping must put it back on the rightmost cell before moving or
// printing again.
func (t *Terminal) clearWrap() {
	if t.wrap {
		_, right := t.cursorHorizontalBounds()
		if t.leftRightMarginMode && t.lineFormatAt(t.cursorY) == terminalLineSingle && t.cursorX > right+1 {
			right = t.columns - 1
		}
		t.cursorX = min(t.cursorX, right)
	}
	t.wrap = false
}

func (t *Terminal) ensureRow(row int) {
	for len(t.lines) <= row {
		t.lines = append(t.lines, nil)
	}
	t.ensureLineFormats()
}

func (t *Terminal) ensureLineFormats() {
	for len(t.lineFormats) < len(t.lines) {
		t.lineFormats = append(t.lineFormats, terminalLineSingle)
	}
	if len(t.lineFormats) > len(t.lines) {
		t.lineFormats = t.lineFormats[:len(t.lines)]
	}
	t.ensureLineTabStops()
}

func (t *Terminal) ensureLineTabStops() {
	for len(t.lineTabStops) < len(t.lines) {
		t.lineTabStops = append(t.lineTabStops, cloneTerminalTabStops(t.tabStops))
	}
	if len(t.lineTabStops) > len(t.lines) {
		t.lineTabStops = t.lineTabStops[:len(t.lines)]
	}
	for row := range t.lineTabStops {
		if t.lineTabStops[row] == nil {
			t.lineTabStops[row] = cloneTerminalTabStops(t.tabStops)
		}
	}
}

func (t *Terminal) horizontalTabStop(row, column int) bool {
	t.ensureLineTabStops()
	return row >= 0 && row < len(t.lineTabStops) && t.lineTabStops[row][column]
}

func (t *Terminal) setHorizontalTabStop(column int, enabled bool) {
	t.ensureLineTabStops()
	if t.tabStopModeMultiple {
		if enabled {
			t.tabStops[column] = true
		} else {
			delete(t.tabStops, column)
		}
		for _, stops := range t.lineTabStops {
			if enabled {
				stops[column] = true
			} else {
				delete(stops, column)
			}
		}
		return
	}
	if t.cursorY < 0 || t.cursorY >= len(t.lineTabStops) {
		return
	}
	if enabled {
		t.lineTabStops[t.cursorY][column] = true
	} else {
		delete(t.lineTabStops[t.cursorY], column)
	}
}

func (t *Terminal) clearHorizontalTabStops(row int) {
	t.ensureLineTabStops()
	if t.tabStopModeMultiple {
		clear(t.tabStops)
		for _, stops := range t.lineTabStops {
			clear(stops)
		}
		t.defaultTabStops = false
		return
	}
	if row >= 0 && row < len(t.lineTabStops) {
		clear(t.lineTabStops[row])
	}
}

func (t *Terminal) clearAllHorizontalTabStops() {
	t.ensureLineTabStops()
	clear(t.tabStops)
	for _, stops := range t.lineTabStops {
		clear(stops)
	}
	t.defaultTabStops = false
}

func (t *Terminal) lineFormatAt(row int) terminalLineFormat {
	if row < 0 || row >= len(t.lineFormats) {
		return terminalLineSingle
	}
	return t.lineFormats[row]
}

func lineFormatAtFrame(formats []terminalLineFormat, offset, row int) terminalLineFormat {
	index := row - offset
	if index < 0 || index >= len(formats) {
		return terminalLineSingle
	}
	return formats[index]
}

func (t *Terminal) setLineFormat(row int, format terminalLineFormat) {
	if row < 0 {
		return
	}
	t.ensureRow(row)
	t.lineFormats[row] = format
}

func (t *Terminal) print(r rune) {
	if t.syntaxOn {
		t.syntaxText.WriteRune(r)
		return
	}
	t.printCell(r)
}

func (t *Terminal) printCell(r rune) {
	t.lastGraphicUndo.valid = false
	if r >= 0x20 && r <= 0x7e {
		charset := t.activeGL
		if t.singleShift >= 0 {
			charset, t.singleShift = t.singleShift, -1
		}
		if charset >= 0 && charset < len(t.charsets) {
			designation := string(t.charsets[charset])
			if t.charsetExtensions[charset] != "" {
				designation = t.charsetExtensions[charset]
			}
			if designation == "0" {
				r = terminalDECGraphic(byte(r))
			} else if t.nationalCharsets {
				r = terminalNRCSGraphic(designation, byte(r))
			}
		}
	}
	width := ansi.StringWidth(string(r))
	if width == 0 {
		if t.cursorY >= 0 && t.cursorY < len(t.lines) && t.cursorX > 0 {
			column := min(t.cursorX-1, len(t.lines[t.cursorY])-1)
			if column >= 0 && t.lines[t.cursorY][column].continuation {
				column--
			}
			if column >= 0 {
				undo := t.snapshotGraphicUndo(t.cursorY, column, column+1)
				undo.cursorX, undo.cursorY, undo.wrap, undo.valid = t.cursorX, t.cursorY, t.wrap, true
				t.lastGraphicUndo = undo
				t.lines[t.cursorY][column].text += string(r)
			}
		}
		return
	}
	t.lastGraphic = r
	width = min(2, width)
	left, right := t.cursorHorizontalBounds()
	if t.leftRightMarginMode && t.lineFormatAt(t.cursorY) == terminalLineSingle {
		if t.wrap {
			if t.cursorX > right+1 {
				left, right = 0, t.columns-1
			}
		} else {
			if t.cursorX < left {
				left = 0
			} else if t.cursorX > right {
				right = t.columns - 1
			}
		}
	}
	if t.wrap || t.cursorX+width-1 > right {
		if t.autoWrap {
			t.clearWrap()
			t.cursorX = left
			t.lineFeed()
			left, right = t.cursorHorizontalBounds()
			if t.leftRightMarginMode && t.lineFormatAt(t.cursorY) == terminalLineSingle {
				if t.cursorX < left {
					left = 0
				} else if t.cursorX > right {
					right = t.columns - 1
				}
			}
		} else {
			t.cursorX = max(left, right-width+1)
			t.wrap = false
		}
	}
	t.ensureRow(t.cursorY)
	// Take the cancellation snapshot at the actual insertion point. In
	// particular, a pending wrap may advance or scroll the screen before this
	// graphic is written; CCH must then remove the character from that new row.
	undo := terminalGraphicUndo{}
	if t.insertMode {
		tailStart := max(t.cursorX, right-width+1)
		undo = t.snapshotGraphicUndo(t.cursorY, tailStart, right+1)
		undo.insert, undo.column, undo.insertWidth, undo.insertRight = true, t.cursorX, width, right
	} else {
		start := max(0, t.cursorX-1)
		undo = t.snapshotGraphicUndo(t.cursorY, start, t.cursorX+width+1)
	}
	undo.cursorX, undo.cursorY, undo.wrap, undo.valid = t.cursorX, t.cursorY, t.wrap, true
	line := t.lines[t.cursorY]
	for len(line) < t.cursorX {
		line = append(line, terminalCell{})
	}
	if t.insertMode {
		for len(line) <= right {
			line = append(line, terminalCell{})
		}
		copy(line[t.cursorX+width:right+1], line[t.cursorX:right+1-width])
		for column := t.cursorX; column < t.cursorX+width; column++ {
			line[column] = t.eraseBlankCell()
		}
		t.lines[t.cursorY] = line
		t.repairWideCells(t.cursorY)
	}
	t.lines[t.cursorY] = line
	for column := t.cursorX; column < t.cursorX+width; column++ {
		t.eraseCell(t.cursorY, column)
	}
	line = t.lines[t.cursorY]
	for len(line) < t.cursorX+width {
		line = append(line, terminalCell{})
	}
	line[t.cursorX] = terminalCell{text: string(r), style: t.style, partialLine: t.partialLine, syntaxKind: t.syntaxKind, protected: t.protect, hyperlink: t.hyperlink}
	for i := 1; i < width; i++ {
		line[t.cursorX+i] = terminalCell{style: t.style, partialLine: t.partialLine, continuation: true, syntaxKind: t.syntaxKind, protected: t.protect, hyperlink: t.hyperlink}
	}
	t.lines[t.cursorY] = line
	if t.autoWrap {
		t.cursorX += width
		t.wrap = t.cursorX > right
	} else {
		t.cursorX = min(right, t.cursorX+width)
		t.wrap = false
	}
	if undo.valid {
		t.lastGraphicUndo = undo
	}
}

func (t *Terminal) snapshotGraphicUndo(row, start, end int) terminalGraphicUndo {
	if row < 0 || row >= len(t.lines) {
		return terminalGraphicUndo{}
	}
	line := t.lines[row]
	start = clampInt(start, 0, t.columns)
	end = clampInt(end, start, t.columns)
	visibleEnd := min(end, len(line))
	var oldCells []terminalCell
	if start < visibleEnd {
		oldCells = append([]terminalCell(nil), line[start:visibleEnd]...)
	}
	return terminalGraphicUndo{
		row: row, start: start, oldLen: len(line),
		oldCells: oldCells,
	}
}

func (t *Terminal) cancelLastGraphic() {
	undo := t.lastGraphicUndo
	t.lastGraphicUndo.valid = false
	if !undo.valid || undo.row < 0 || undo.row >= len(t.lines) {
		return
	}
	line := t.lines[undo.row]
	if undo.insert {
		need := undo.insertRight + 1
		for len(line) < need {
			line = append(line, terminalCell{})
		}
		copy(line[undo.column:undo.insertRight-undo.insertWidth+1], line[undo.column+undo.insertWidth:need])
		tailStart := undo.insertRight - undo.insertWidth + 1
		copy(line[tailStart:need], undo.oldCells)
	} else {
		need := undo.start + len(undo.oldCells)
		for len(line) < need {
			line = append(line, terminalCell{})
		}
		copy(line[undo.start:need], undo.oldCells)
	}
	if undo.oldLen < len(line) {
		line = line[:undo.oldLen]
	}
	t.lines[undo.row] = line
	t.cursorX, t.cursorY, t.wrap = undo.cursorX, undo.cursorY, undo.wrap
	t.repairWideCells(undo.row)
}

func (t *Terminal) cancelLastSyntaxGraphic() {
	if !t.syntaxOn {
		t.cancelLastGraphic()
		return
	}
	text := t.syntaxText.String()
	if text == "" {
		t.cancelLastGraphic()
		return
	}
	_, size := utf8.DecodeLastRuneInString(text)
	t.syntaxText.Reset()
	t.syntaxText.WriteString(text[:len(text)-size])
}

func (t *Terminal) execute(b byte) {
	if b >= 0x80 && b <= 0x9f {
		if t.conformanceLevel < 62 {
			return
		}
		if b == 0x94 {
			t.cancelLastSyntaxGraphic()
			return
		}
		if t.syntaxOn {
			t.finishSyntaxCapture()
		}
		t.executeControl(b)
		return
	}
	if t.syntaxOn {
		t.syntaxText.WriteByte(b)
		return
	}
	t.executeControl(b)
}

func (t *Terminal) executeControl(b byte) {
	if b >= 0x80 && b <= 0x9f && t.conformanceLevel < 62 {
		return
	}
	if b == 0x94 { // CCH: cancel the preceding graphic character.
		t.cancelLastGraphic()
		return
	}
	t.lastGraphicUndo.valid = false
	switch b {
	case '\a': // BEL has no visual effect.
	case 0x05: // ENQ: return the configured terminal answerback.
		if t.onResponse != nil && t.answerback != "" {
			t.onResponse(t.answerback)
		}
	case '\b':
		t.clearWrap()
		left := t.cursorLeftLimit()
		if t.cursorX > left {
			t.cursorX--
		} else if t.reverseWrap && t.cursorY > t.screenTop() {
			t.cursorY--
			_, right := t.cursorHorizontalBounds()
			t.cursorX = right
		}
	case '\t':
		t.clearWrap()
		t.cursorX = t.nextTabStop(t.cursorX)
	case '\n':
		t.lineFeed()
	case '\v':
		t.verticalTab(1, true)
	case '\f':
		t.lineFeed()
	case 0x0e: // SO: invoke G1 into GL.
		t.activeGL = 1
	case 0x0f: // SI: invoke G0 into GL.
		t.activeGL = 0
	case 0x84: // IND: index.
		t.index()
	case 0x85: // NEL: next line.
		t.carriageReturn()
		t.index()
	case 0x88: // HTS: set a horizontal tab stop.
		t.setHorizontalTabStop(t.cursorX, true)
	case 0x89: // HTJ: justify the text before the cursor to the next tab stop.
		t.horizontalTabJustify()
	case 0x8a: // VTS: set a vertical tab stop on this line.
		if t.verticalTabStops == nil {
			t.verticalTabStops = make(map[int]bool)
		}
		t.verticalTabStops[t.cursorY] = true
	case 0x8b: // PLD: move to the subscript line; PLD after PLU returns to baseline.
		if t.partialLine < 0 {
			t.partialLine = 0
		} else {
			t.partialLine = 1
		}
	case 0x8c: // PLU: move to the superscript line; PLU after PLD returns to baseline.
		if t.partialLine > 0 {
			t.partialLine = 0
		} else {
			t.partialLine = -1
		}
	case 0x8d: // RI: reverse index.
		t.reverseIndex()
	case 0x8e: // SS2: single shift G2.
		if t.conformanceLevel >= 62 {
			t.singleShift = 2
		}
	case 0x8f: // SS3: single shift G3.
		if t.conformanceLevel >= 62 {
			t.singleShift = 3
		}
	case 0x9a: // SCI is reserved for future standardisation in ECMA-48.
		// Keep the introducer itself inert. DECID uses ESC Z or CSI c; treating
		// the 8-bit SCI byte as a device-attributes request makes arbitrary C1
		// text spuriously emit a reply to the host.
	case 0x96: // SPA: start protected area.
		t.protect = true
	case 0x97: // EPA: end protected area.
		t.protect = false
	case '\r':
		t.carriageReturn()
	}
}

func terminalParserStringState(state string) bool {
	switch state {
	case "DcsStringState", "OscStringState", "SosStringState", "PmStringState", "ApcStringState":
		return true
	default:
		return false
	}
}

func (t *Terminal) carriageReturn() {
	t.clearWrap()
	left, _ := t.cursorHorizontalBounds()
	if t.originMode || !t.leftRightMarginMode || t.cursorX >= left {
		t.cursorX = left
	} else {
		t.cursorX = 0
	}
}

func (t *Terminal) reverseIndex() {
	t.clearWrap()
	top, _ := t.scrollRegion()
	screenTop := t.screenTop()
	if t.cursorY == top && t.cursorWithinHorizontalMargins() {
		t.scrollLines(1, false)
		return
	}
	t.cursorY = max(screenTop, t.cursorY-1)
}

func (t *Terminal) saveDECCursor() {
	t.savedCursor = &terminalCursorState{
		x: t.cursorX, y: t.cursorY, partialLine: t.partialLine, wrap: t.wrap, showCur: t.showCur,
		originMode: t.originMode, autoWrap: t.autoWrap, insertMode: t.insertMode,
		cursorStyle: t.cursorStyle, cursorBlinkOverride: t.cursorBlinkOverride, style: t.style, charsets: t.charsets,
		charsetExtensions: t.charsetExtensions,
		activeGL:          t.activeGL, activeGR: t.activeGR, singleShift: t.singleShift, eightBitControls: t.eightBitControls,
	}
	t.savedX, t.savedY = t.cursorX, t.cursorY
}

func (t *Terminal) restoreDECCursor() {
	state := t.savedCursor
	if state == nil {
		return
	}
	t.originMode, t.autoWrap, t.insertMode = state.originMode, state.autoWrap, state.insertMode
	t.cursorStyle, t.cursorBlinkOverride, t.style = state.cursorStyle, state.cursorBlinkOverride, state.style
	t.charsets, t.charsetExtensions = state.charsets, state.charsetExtensions
	t.activeGL, t.activeGR, t.singleShift = state.activeGL, state.activeGR, state.singleShift
	t.eightBitControls = state.eightBitControls
	t.showCur, t.wrap = state.showCur, state.wrap
	t.partialLine = state.partialLine
	top, bottom := t.cursorVerticalBounds()
	left, right := t.cursorAddressHorizontalBounds()
	t.cursorX, t.cursorY = clampInt(state.x, left, right), clampInt(state.y, top, bottom)
}

// softReset implements DECSTR (CSI ! p). It resets terminal modes and active
// rendition without clearing the screen or moving the current cursor.
func (t *Terminal) softReset() {
	t.style = terminalStyle{}
	t.hyperlink = ""
	t.pressedLink = ""
	t.originMode, t.insertMode, t.keyboardActionMode = false, false, false
	t.attributeExtent = 0
	t.tabStopModeMultiple = true
	t.setSendReceiveMode(true)
	t.autoWrap, t.reverseWrap = true, false
	t.appCursor, t.appKeypad, t.showCur = false, false, true
	t.mouseX10, t.mouseVT200, t.mouseButtonEvent, t.mouseAnyEvent, t.focusReporting, t.metaHighBit = false, false, false, false, false, false
	t.alternateScroll = false
	t.mouseEncoding, t.mouseButtonDown = 0, false
	t.mouseButtonModifiers = Modifiers{}
	t.cursorStyle, t.cursorBlinkOverride, t.protect = 0, 0, false
	t.partialLine = 0
	t.modifyOtherKeys = 0
	t.charsets, t.charsetExtensions = [4]byte{'B', 'B', 'B', 'B'}, [4]string{}
	t.activeGL, t.activeGR, t.singleShift = 0, 1, -1
	t.nationalCharsets = false
	t.marginTop, t.marginBottom = 0, 0
	t.leftRightMarginMode = false
	t.marginLeft, t.marginRight = 0, max(0, t.columns-1)
	t.wrap = false
	t.savedX, t.savedY = 0, t.screenTop()
	t.savedCursor = &terminalCursorState{
		x: 0, y: t.screenTop(), showCur: true, autoWrap: true,
		charsets: [4]byte{'B', 'B', 'B', 'B'}, activeGR: 1, singleShift: -1,
	}
}

// resetTerminal implements RIS (ESC c), returning to a fresh normal screen and
// restoring terminal defaults. Unlike DECSTR, RIS clears both screen buffers
// and all scrollback state.
func (t *Terminal) resetTerminal() {
	if t.columnMode132 {
		t.setPrivateMode(3, false)
	}
	t.mainScreen = nil
	t.altScreen = nil
	t.lines = make([][]terminalCell, t.rows)
	t.lineFormats = make([]terminalLineFormat, t.rows)
	t.style = terminalStyle{}
	t.hyperlink = ""
	t.pressedLink = ""
	t.sgrStack = nil
	t.conformanceLevel = 61
	t.cursorX, t.cursorY, t.savedX, t.savedY = 0, 0, 0, 0
	t.partialLine = 0
	t.trimmed = 0
	t.wrap = false
	t.originMode, t.insertMode, t.keyboardActionMode, t.lineFeedMode = false, false, false, false
	t.setSendReceiveMode(true)
	t.autoWrap, t.reverseWrap, t.reverseVideo = true, false, false
	t.backarrowSendsBS = false
	t.protect = false
	t.showCur = true
	t.blinkSlow, t.blinkRapid = false, false
	t.blinkSlowPhase, t.blinkRapidPhase, t.cursorBlinkPhase, t.blinkPhaseSet = false, false, false, false
	t.cursorStyle, t.cursorBlinkOverride = 0, 0
	t.appCursor, t.appKeypad = false, false
	t.mouseX10, t.mouseVT200, t.mouseButtonEvent, t.mouseAnyEvent, t.focusReporting, t.metaHighBit = false, false, false, false, false, false
	t.alternateScroll = false
	t.mouseEncoding, t.mouseButtonDown = 0, false
	t.mouseButtonModifiers = Modifiers{}
	t.bracketedPaste = false
	t.synchronizedOutput, t.syncFrame = false, nil
	t.charsets, t.charsetExtensions = [4]byte{'B', 'B', 'B', 'B'}, [4]string{}
	t.charsetEscape = nil
	t.activeGL, t.activeGR, t.singleShift = 0, 1, -1
	t.nationalCharsets = false
	t.lastGraphic = 0
	t.kittyKeyboardFlags, t.kittyKeyboardStack = 0, nil
	t.modifyOtherKeys = 0
	t.altKeyboardFlags, t.altKeyboardStack = 0, nil
	t.altSavedCursor = nil
	t.savedPrivateModes = nil
	t.savedCursor = nil
	t.eightBitControls = false
	t.utf8Mode = true
	t.marginTop, t.marginBottom = 0, 0
	t.leftRightMarginMode = false
	t.marginLeft, t.marginRight = 0, max(0, t.columns-1)
	t.tabStops = make(map[int]bool, t.columns/8)
	t.verticalTabStops = make(map[int]bool)
	t.defaultTabStops, t.tabStopModeMultiple = true, true
	for column := 8; column < t.columns; column += 8 {
		t.tabStops[column] = true
	}
	t.lineTabStops = make([]map[int]bool, len(t.lines))
	t.ensureLineTabStops()
	clear(t.paletteOverrideSet[:])
	clear(t.dynamicColorOverrideSet[:])
	t.images = nil
	t.selection = terminalSelection{}
	t.syntaxText.Reset()
	t.syntaxOn, t.syntax = false, syntax.Plain
	t.follow = true
	t.root.ScrollX, t.root.ScrollY = 0, 0
	t.updateExtent()
	_ = t.ui.ScrollTo(t.root.ID, 0, 0)
}

func terminalDECGraphic(code byte) rune {
	switch code {
	case '`':
		return '◆'
	case 'a':
		return '▒'
	case 'b':
		return '␉'
	case 'c':
		return '␌'
	case 'd':
		return '␍'
	case 'e':
		return '␊'
	case 'f':
		return '°'
	case 'g':
		return '±'
	case 'h':
		return '␤'
	case 'i':
		return '␋'
	case 'j':
		return '┘'
	case 'k':
		return '┐'
	case 'l':
		return '┌'
	case 'm':
		return '└'
	case 'n':
		return '┼'
	case 'o':
		return '⎺'
	case 'p':
		return '⎻'
	case 'q':
		return '─'
	case 'r':
		return '⎼'
	case 's':
		return '⎽'
	case 't':
		return '├'
	case 'u':
		return '┤'
	case 'v':
		return '┴'
	case 'w':
		return '┬'
	case 'x':
		return '│'
	case 'y':
		return '≤'
	case 'z':
		return '≥'
	case '{':
		return 'π'
	case '|':
		return '≠'
	case '}':
		return '£'
	case '~':
		return '·'
	default:
		return rune(code)
	}
}

// terminalNRCSGraphic applies an ISO-2022 national replacement character set
// designation. DEC private mode 42 gates these replacements; all unlisted
// graphics retain their ASCII value.
func terminalNRCSGraphic(charset string, code byte) rune {
	if replacement, ok := terminalNRCSReplacements[charset][code]; ok {
		return replacement
	}
	return rune(code)
}

var terminalNRCSReplacements = map[string]map[byte]rune{
	"A":  {'#': '£'},                                                                                                                                                                                                                                                                     // United Kingdom.
	"4":  {'#': '£', '@': '¾', '[': 'ĳ', '\\': '½', ']': '|', '{': '¨', '|': 'ƒ', '}': '¼', '~': '´'},                                                                                                                                                                                    // Dutch.
	"C":  {'[': 'Ä', '\\': 'Ö', ']': 'Å', '^': 'Ü', '`': 'é', '{': 'ä', '|': 'ö', '}': 'å', '~': 'ü'},                                                                                                                                                                                    // Finnish.
	"5":  {'[': 'Ä', '\\': 'Ö', ']': 'Å', '^': 'Ü', '`': 'é', '{': 'ä', '|': 'ö', '}': 'å', '~': 'ü'},                                                                                                                                                                                    // Finnish alias.
	"R":  {'#': '£', '@': 'à', '[': '°', '\\': 'ç', ']': '§', '{': 'é', '|': 'ù', '}': 'è', '~': '¨'},                                                                                                                                                                                    // French.
	"f":  {'#': '£', '@': 'à', '[': '°', '\\': 'ç', ']': '§', '{': 'é', '|': 'ù', '}': 'è', '~': '¨'},                                                                                                                                                                                    // French alias.
	"Q":  {'@': 'à', '[': 'â', '\\': 'ç', ']': 'ê', '^': 'î', '`': 'ô', '{': 'é', '|': 'ù', '}': 'è', '~': 'û'},                                                                                                                                                                          // French Canadian.
	"9":  {'@': 'à', '[': 'â', '\\': 'ç', ']': 'ê', '^': 'î', '`': 'ô', '{': 'é', '|': 'ù', '}': 'è', '~': 'û'},                                                                                                                                                                          // French Canadian alias.
	"K":  {'@': '§', '[': 'Ä', '\\': 'Ö', ']': 'Ü', '{': 'ä', '|': 'ö', '}': 'ü', '~': 'ß'},                                                                                                                                                                                              // German.
	"Y":  {'#': '£', '@': '§', '[': '°', '\\': 'ç', ']': 'é', '`': 'ù', '{': 'à', '|': 'ò', '}': 'è', '~': 'ì'},                                                                                                                                                                          // Italian.
	"E":  {'@': 'Ä', '[': 'Æ', '\\': 'Ø', ']': 'Å', '^': 'Ü', '`': 'ä', '{': 'æ', '|': 'ø', '}': 'å', '~': 'ü'},                                                                                                                                                                          // Norwegian/Danish.
	"6":  {'@': 'Ä', '[': 'Æ', '\\': 'Ø', ']': 'Å', '^': 'Ü', '`': 'ä', '{': 'æ', '|': 'ø', '}': 'å', '~': 'ü'},                                                                                                                                                                          // Norwegian/Danish alias.
	"`":  {'@': 'Ä', '[': 'Æ', '\\': 'Ø', ']': 'Å', '^': 'Ü', '`': 'ä', '{': 'æ', '|': 'ø', '}': 'å', '~': 'ü'},                                                                                                                                                                          // Norwegian/Danish alias.
	"Z":  {'#': '£', '@': '§', '[': '¡', '\\': 'Ñ', ']': '¿', '{': '°', '|': 'ñ', '}': 'ç'},                                                                                                                                                                                              // Spanish.
	"H":  {'@': 'É', '[': 'Ä', '\\': 'Ö', ']': 'Å', '^': 'Ü', '`': 'é', '{': 'ä', '|': 'ö', '}': 'å', '~': 'ü'},                                                                                                                                                                          // Swedish.
	"7":  {'@': 'É', '[': 'Ä', '\\': 'Ö', ']': 'Å', '^': 'Ü', '`': 'é', '{': 'ä', '|': 'ö', '}': 'å', '~': 'ü'},                                                                                                                                                                          // Swedish alias.
	"=":  {'#': 'ù', '@': 'à', '[': 'é', '\\': 'ç', ']': 'ê', '^': 'î', '_': 'è', '`': 'ô', '{': 'ä', '|': 'ö', '}': 'ü', '~': 'û'},                                                                                                                                                      // Swiss.
	"%6": {'[': 'Ã', '\\': 'Ç', ']': 'Õ', '{': 'ã', '|': 'ç', '}': 'õ'},                                                                                                                                                                                                                  // Portuguese.
	"%2": {'&': 'ğ', '@': 'İ', '[': 'Ş', '\\': 'Ö', ']': 'Ç', '^': 'Ü', '`': 'Ğ', '{': 'ş', '|': 'ö', '}': 'ç', '~': 'ü'},                                                                                                                                                                // Turkish.
	"%=": {'`': 'א', 'a': 'ב', 'b': 'ג', 'c': 'ד', 'd': 'ה', 'e': 'ו', 'f': 'ז', 'g': 'ח', 'h': 'ט', 'i': 'י', 'j': 'ך', 'k': 'כ', 'l': 'ל', 'm': 'ם', 'n': 'מ', 'o': 'ן', 'p': 'נ', 'q': 'ס', 'r': 'ע', 's': 'ף', 't': 'פ', 'u': 'ץ', 'v': 'צ', 'w': 'ק', 'x': 'ר', 'y': 'ש', 'z': 'ת'}, // Hebrew.
	`">`: {'a': 'Α', 'b': 'Β', 'c': 'Γ', 'd': 'Δ', 'e': 'Ε', 'f': 'Ζ', 'g': 'Η', 'h': 'Θ', 'i': 'Ι', 'j': 'Κ', 'k': 'Λ', 'l': 'Μ', 'm': 'Ν', 'n': 'Χ', 'o': 'Ο', 'p': 'Π', 'q': 'Ρ', 'r': 'Σ', 's': 'Τ', 't': 'Υ', 'u': 'Φ', 'v': 'Ξ', 'w': 'Ψ', 'x': 'Ω'},                               // Greek.
}

func (t *Terminal) nextTabStop(column int) int {
	t.ensureLineTabStops()
	right := t.cursorRightLimit()
	for next := column + 1; next <= right; next++ {
		if t.horizontalTabStop(t.cursorY, next) {
			return next
		}
	}
	return right
}

func (t *Terminal) previousTabStop(column int) int {
	t.ensureLineTabStops()
	left := 0
	if t.originMode && t.leftRightMarginMode {
		left = t.marginLeft
	}
	for previous := column - 1; previous >= left; previous-- {
		if t.horizontalTabStop(t.cursorY, previous) {
			return previous
		}
	}
	return left
}

func cloneTerminalTabStops(stops map[int]bool) map[int]bool {
	clone := make(map[int]bool, len(stops))
	for stop := range stops {
		clone[stop] = true
	}
	return clone
}

func cloneTerminalTabStopLines(lines []map[int]bool) []map[int]bool {
	clone := make([]map[int]bool, len(lines))
	for row, stops := range lines {
		clone[row] = cloneTerminalTabStops(stops)
	}
	return clone
}

func (t *Terminal) horizontalTabJustify() {
	t.clearWrap()
	previous := t.previousTabStop(t.cursorX)
	next := t.nextTabStop(t.cursorX)
	if next <= t.cursorX {
		return
	}
	delta := next - t.cursorX
	start, end := max(0, previous), min(t.cursorX, t.columns)
	if start < end {
		t.ensureRow(t.cursorY)
		line := t.lines[t.cursorY]
		for len(line) < min(t.columns, end+delta) {
			line = append(line, terminalCell{})
		}
		for source := end - 1; source >= start; source-- {
			destination := source + delta
			if destination < t.columns {
				line[destination] = line[source]
			}
		}
		clearUntil := min(end, start+delta)
		for column := start; column < clearUntil; column++ {
			line[column] = t.eraseBlankCell()
		}
		t.lines[t.cursorY] = line
		t.repairWideCells(t.cursorY)
	}
	t.cursorX = next
}

func (t *Terminal) verticalTab(count int, fallbackOneLine bool) {
	t.clearWrap()
	if count < 1 {
		count = 1
	}
	row := t.cursorY
	initialRow := row
	for range count {
		next := -1
		for stop := range t.verticalTabStops {
			if stop > row && stop <= t.cursorDownLimit() && (next < 0 || stop < next) {
				next = stop
			}
		}
		if next < 0 {
			if row == initialRow && fallbackOneLine {
				// With no vertical stop configured, VT advances one line while
				// preserving the active column.
				t.index()
			} else {
				t.cursorY = row
			}
			return
		}
		row = next
	}
	t.cursorY = row
}

func (t *Terminal) handleOsc(command int, data []byte) {
	if command == 0 || command == 2 {
		if t.onTitle != nil {
			title := strings.Map(func(r rune) rune {
				if r < 0x20 || r == 0x7f {
					return -1
				}
				return r
			}, strings.TrimPrefix(string(data), fmt.Sprintf("%d;", command)))
			t.onTitle(truncateTerminalTitle(title, 1024))
		}
		return
	}
	if command == 8 {
		payload := strings.TrimPrefix(string(data), "8;")
		_, uri, ok := strings.Cut(payload, ";")
		if !ok || strings.ContainsFunc(uri, func(r rune) bool { return r < 0x20 || r == 0x7f }) {
			return
		}
		t.hyperlink = uri
		return
	}
	if command == 4 {
		t.handleOscPalette(strings.TrimPrefix(string(data), "4;"))
		return
	}
	if command == 104 {
		t.resetOscPalette(strings.TrimPrefix(string(data), "104;"))
		return
	}
	if command >= 10 && command <= 12 {
		index := command - 10
		value := strings.TrimPrefix(string(data), fmt.Sprintf("%d;", command))
		if value == "?" {
			if t.onResponse != nil {
				ink := t.activePalette.Foreground
				if index == 1 {
					ink = t.activePalette.Background
				} else if index == 2 {
					ink = t.activePalette.Cursor
				}
				if t.dynamicColorOverrideSet[index] {
					ink = t.dynamicColorOverrides[index]
				}
				t.onResponse(fmt.Sprintf("%s%d;rgb:%04x/%04x/%04x%s", t.oscIntroducer(), command,
					uint16(ink.R)*257, uint16(ink.G)*257, uint16(ink.B)*257, t.stringTerminator()))
			}
		} else if ink, ok := parseTerminalColorSpec(value); ok {
			t.dynamicColorOverrides[index] = ink
			t.dynamicColorOverrideSet[index] = true
		}
		return
	}
	if command >= 110 && command <= 112 {
		t.dynamicColorOverrideSet[command-110] = false
		return
	}
	if command != 777 {
		return
	}
	value := string(data)
	if value == "777;fluidui;end" {
		if t.syntaxOn {
			t.finishSyntaxCapture()
		}
		return
	}
	const prefix = "777;fluidui;cat;"
	if !strings.HasPrefix(value, prefix) {
		return
	}
	language := syntax.Language(strings.TrimPrefix(value, prefix))
	if !language.Valid() || language == syntax.Plain {
		return
	}
	t.syntaxText.Reset()
	t.syntax = language
	t.syntaxOn = true
}

func (t *Terminal) handleOscPalette(payload string) {
	parts := strings.Split(payload, ";")
	for i := 0; i+1 < len(parts); i += 2 {
		index, err := strconv.Atoi(parts[i])
		if err != nil || index < 0 || index >= len(t.paletteOverrides) {
			continue
		}
		spec := parts[i+1]
		if spec == "?" {
			if t.onResponse != nil {
				ink := t.resolveColor(terminalIndexed(index), t.activePalette, false)
				t.onResponse(fmt.Sprintf("%s4;%d;rgb:%04x/%04x/%04x%s", t.oscIntroducer(), index,
					uint16(ink.R)*257, uint16(ink.G)*257, uint16(ink.B)*257, t.stringTerminator()))
			}
			continue
		}
		if ink, ok := parseTerminalColorSpec(spec); ok {
			t.paletteOverrides[index] = ink
			t.paletteOverrideSet[index] = true
		}
	}
}

func (t *Terminal) resetOscPalette(payload string) {
	if payload == "" {
		clear(t.paletteOverrideSet[:])
		return
	}
	for _, part := range strings.Split(payload, ";") {
		index, err := strconv.Atoi(part)
		if err == nil && index >= 0 && index < len(t.paletteOverrideSet) {
			t.paletteOverrideSet[index] = false
		}
	}
}

func parseTerminalColorSpec(spec string) (color.NRGBA, bool) {
	var components []string
	if strings.HasPrefix(spec, "rgb:") {
		components = strings.Split(strings.TrimPrefix(spec, "rgb:"), "/")
	} else if strings.HasPrefix(spec, "#") {
		digits := strings.TrimPrefix(spec, "#")
		if len(digits)%3 != 0 {
			return color.NRGBA{}, false
		}
		width := len(digits) / 3
		if width < 1 || width > 4 {
			return color.NRGBA{}, false
		}
		components = []string{digits[:width], digits[width : 2*width], digits[2*width:]}
	} else {
		return color.NRGBA{}, false
	}
	if len(components) != 3 {
		return color.NRGBA{}, false
	}
	var rgb [3]uint8
	for i, component := range components {
		if len(component) < 1 || len(component) > 4 {
			return color.NRGBA{}, false
		}
		value, err := strconv.ParseUint(component, 16, 16)
		if err != nil {
			return color.NRGBA{}, false
		}
		maxValue := uint64(1<<(4*len(component))) - 1
		rgb[i] = uint8((value*255 + maxValue/2) / maxValue)
	}
	return color.NRGBA{R: rgb[0], G: rgb[1], B: rgb[2], A: 255}, true
}

func truncateTerminalTitle(value string, maxBytes int) string {
	if len(value) <= maxBytes {
		return value
	}
	end := 0
	for _, r := range value {
		n := len(string(r))
		if end+n > maxBytes {
			break
		}
		end += n
	}
	return value[:end]
}

func (t *Terminal) handleDcs(cmd ansi.Cmd, _ ansi.Params, data []byte) {
	if cmd.Intermediate() == '+' && cmd.Final() == 'q' {
		t.handleXTGetTcap(data)
		return
	}
	if cmd.Intermediate() != '$' || cmd.Final() != 'q' || t.onResponse == nil {
		return
	}
	request := string(data)
	var response string
	switch request {
	case "m":
		response = terminalStyleSGR(t.style)
	case "r":
		top, bottom := t.marginTop+1, t.marginBottom+1
		if bottom <= top {
			top, bottom = 1, t.rows
		}
		response = fmt.Sprintf("%d;%dr", top, bottom)
	case " q":
		response = fmt.Sprintf("%d q", t.cursorStyle)
	case `"p`:
		controlMode := 1
		if t.eightBitControls {
			controlMode = 2
		}
		response = fmt.Sprintf("%d;%d\"p", t.conformanceLevel, controlMode)
	case `"q`:
		protected := 0
		if t.protect {
			protected = 1
		}
		response = fmt.Sprintf("%d\"q", protected)
	case "s":
		left, right := t.marginLeft+1, t.marginRight+1
		if !t.leftRightMarginMode || right <= left {
			left, right = 1, t.columns
		}
		response = fmt.Sprintf("%d;%ds", left, right)
	case "t": // DECSLPP: report the current number of screen lines.
		response = fmt.Sprintf("%dt", t.rows)
	case "$|": // DECSCPP: report the current number of screen columns.
		response = fmt.Sprintf("%d$|", t.columns)
	default:
		t.onResponse(t.dcsIntroducer() + "0$r" + t.stringTerminator())
		return
	}
	t.onResponse(t.dcsIntroducer() + "1$r" + response + t.stringTerminator())
}

// handleXTGetTcap answers xterm's XTGETTCAP query for capabilities that the
// terminal actually implements. Key sequences follow the current DEC cursor
// and backarrow modes, matching keyInput's output.
func (t *Terminal) handleXTGetTcap(data []byte) {
	if t.onResponse == nil {
		return
	}
	var capabilities []string
	for _, encodedName := range strings.Split(string(data), ";") {
		nameBytes, err := hex.DecodeString(encodedName)
		if err != nil || len(nameBytes) == 0 || len(nameBytes) > 32 {
			t.onResponse(t.dcsIntroducer() + "0+r" + t.stringTerminator())
			return
		}
		value, ok := t.xtGetTcapValue(string(nameBytes))
		if !ok {
			t.onResponse(t.dcsIntroducer() + "0+r" + t.stringTerminator())
			return
		}
		capabilities = append(capabilities, encodedName+"="+hex.EncodeToString(value))
	}
	if len(capabilities) == 0 {
		t.onResponse(t.dcsIntroducer() + "0+r" + t.stringTerminator())
		return
	}
	t.onResponse(t.dcsIntroducer() + "1+r" + strings.Join(capabilities, ";") + t.stringTerminator())
}

func (t *Terminal) xtGetTcapValue(name string) ([]byte, bool) {
	switch name {
	case "kcuu1":
		return []byte(t.cursorKey('A', Modifiers{}, t.appCursor)), true
	case "kcud1":
		return []byte(t.cursorKey('B', Modifiers{}, t.appCursor)), true
	case "kcuf1":
		return []byte(t.cursorKey('C', Modifiers{}, t.appCursor)), true
	case "kcub1":
		return []byte(t.cursorKey('D', Modifiers{}, t.appCursor)), true
	case "khome":
		return []byte(t.cursorKey('H', Modifiers{}, t.appCursor)), true
	case "kend":
		return []byte(t.cursorKey('F', Modifiers{}, t.appCursor)), true
	case "kpp":
		return []byte(t.modifierSequence("5", Modifiers{})), true
	case "knp":
		return []byte(t.modifierSequence("6", Modifiers{})), true
	case "kich1":
		return []byte(t.modifierSequence("2", Modifiers{})), true
	case "kdch1":
		return []byte(t.modifierSequence("3", Modifiers{})), true
	case "kbs":
		if t.backarrowSendsBS {
			return []byte("\b"), true
		}
		return []byte("\x7f"), true
	case "kent":
		return []byte("\r"), true
	case "kf1", "kf2", "kf3", "kf4":
		final := map[string]byte{"kf1": 'P', "kf2": 'Q', "kf3": 'R', "kf4": 'S'}[name]
		return []byte(t.cursorKey(final, Modifiers{}, true)), true
	case "kf5":
		return []byte(t.modifierSequence("15", Modifiers{})), true
	case "kf6":
		return []byte(t.modifierSequence("17", Modifiers{})), true
	case "kf7":
		return []byte(t.modifierSequence("18", Modifiers{})), true
	case "kf8":
		return []byte(t.modifierSequence("19", Modifiers{})), true
	case "kf9":
		return []byte(t.modifierSequence("20", Modifiers{})), true
	case "kf10":
		return []byte(t.modifierSequence("21", Modifiers{})), true
	case "kf11":
		return []byte(t.modifierSequence("23", Modifiers{})), true
	case "kf12":
		return []byte(t.modifierSequence("24", Modifiers{})), true
	case "Co", "colors":
		return []byte("256"), true
	case "RGB":
		return []byte("8/8/8"), true
	case "TN", "name":
		return []byte("xterm-256color"), true
	default:
		return nil, false
	}
}

func terminalColorSGR(attribute int, value terminalColor) string {
	switch value.mode {
	case terminalColorIndexed:
		return fmt.Sprintf("%d;5;%d", attribute, value.index)
	case terminalRGB:
		return fmt.Sprintf("%d;2;%d;%d;%d", attribute, value.rgb.R, value.rgb.G, value.rgb.B)
	default:
		return ""
	}
}

func terminalStyleSGR(style terminalStyle) string {
	params := make([]string, 0, 16)
	if style.bold {
		params = append(params, "1")
	}
	if style.faint {
		params = append(params, "2")
	}
	if style.italic {
		params = append(params, "3")
	}
	if style.fraktur {
		params = append(params, "20")
	}
	if style.rapidBlink {
		params = append(params, "6")
	} else if style.blink {
		params = append(params, "5")
	}
	if style.underline {
		if style.underlineStyle > 1 {
			params = append(params, fmt.Sprintf("4:%d", style.underlineStyle))
		} else {
			params = append(params, "4")
		}
	}
	if style.inverse {
		params = append(params, "7")
	}
	if style.conceal {
		params = append(params, "8")
	}
	if style.strike {
		params = append(params, "9")
	}
	if style.framed {
		params = append(params, "51")
	}
	if style.encircled {
		params = append(params, "52")
	}
	if style.overline {
		params = append(params, "53")
	}
	if style.ideogram != 0 {
		params = append(params, strconv.Itoa(style.ideogram))
	}
	if style.superscript {
		params = append(params, "73")
	}
	if style.subscript {
		params = append(params, "74")
	}
	if value := terminalColorSGR(38, style.foreground); value != "" {
		params = append(params, value)
	}
	if value := terminalColorSGR(48, style.background); value != "" {
		params = append(params, value)
	}
	if value := terminalColorSGR(58, style.underlineColor); value != "" {
		params = append(params, value)
	}
	if len(params) == 0 {
		return "0m"
	}
	return strings.Join(params, ";") + "m"
}

func (t *Terminal) finishSyntaxCapture() {
	text := t.syntaxText.String()
	language := t.syntax
	t.syntaxText.Reset()
	t.syntaxOn = false
	t.syntax = syntax.Plain
	if text == "" || language == syntax.Plain {
		return
	}
	t.syntaxDoc.SetText(text, language)
	spans := t.syntaxDoc.AppendSpans(nil, 0, len(text))
	spanIndex := 0
	for offset, r := range text {
		for spanIndex < len(spans) && spans[spanIndex].End <= offset {
			spanIndex++
		}
		kind := syntax.Kind(0)
		if spanIndex < len(spans) && spans[spanIndex].Start <= offset && offset < spans[spanIndex].End {
			kind = spans[spanIndex].Kind
		}
		if r < 0x20 || r == 0x7f {
			t.executeControl(byte(r))
			continue
		}
		t.syntaxKind = kind
		t.printCell(r)
		t.syntaxKind = 0
	}
}

func (t *Terminal) lineFeed() {
	if t.lineFeedMode {
		t.carriageReturn()
	}
	t.index()
}

func (t *Terminal) index() {
	t.clearWrap()
	top, bottom := t.scrollRegion()
	screenBottom := t.screenBottom()
	fullVerticalRegion := top == t.screenTop() && bottom == screenBottom
	if t.cursorY == bottom && t.cursorWithinHorizontalMargins() &&
		(t.mainScreen != nil || !fullVerticalRegion) {
		t.scrollLines(1, true)
		t.cursorY = bottom
		t.wrap = false
		return
	}
	// At the physical bottom of an unbounded main-screen viewport, grow the
	// scrollback. In a bounded scrolling region, cursor motion outside the
	// region must not turn into a scroll (or a scrollback append).
	if t.cursorY == screenBottom {
		if t.mainScreen == nil && fullVerticalRegion && t.cursorWithinHorizontalMargins() {
			t.cursorY++
			t.ensureRow(t.cursorY)
			if t.cursorY >= t.rows+t.history {
				t.trimHistory()
			}
		} else if t.mainScreen != nil && fullVerticalRegion && t.cursorWithinHorizontalMargins() {
			t.scrollLines(1, true)
		} else {
			t.cursorY = screenBottom
		}
	} else {
		t.cursorY = min(screenBottom, t.cursorY+1)
	}
	t.wrap = false
}

func (t *Terminal) setANSIConformanceLevel(level int) {
	t.conformanceLevel = level
	if level == 61 {
		// ANSI level 1 is the VT100 subset: C1 controls are sent in 7-bit
		// form, and G2/G3 locking and single shifts are unavailable.
		t.eightBitControls = false
		t.activeGL = 0
		t.singleShift = -1
	}
}

func (t *Terminal) esc(cmd ansi.Cmd) {
	if cmd.Intermediate() == 0 && cmd.Final() == 'T' { // CCH: cancel the preceding graphic character.
		t.cancelLastSyntaxGraphic()
		return
	}
	t.lastGraphicUndo.valid = false
	if intermediate := cmd.Intermediate(); intermediate != 0 {
		if intermediate == '%' {
			switch cmd.Final() {
			case '@': // ISO 2022: select the default single-byte repertoire.
				t.utf8Mode = false
			case 'G': // ISO 2022: select UTF-8.
				t.utf8Mode = true
			}
			return
		}
		if intermediate == ' ' {
			switch cmd.Final() {
			case 'F': // S7C1T: use 7-bit control representations.
				t.eightBitControls = false
			case 'G': // S8C1T: use 8-bit control representations.
				t.eightBitControls = true
			case 'L', 'M', 'N': // ANSI conformance levels 1, 2, and 3 (ECMA-43).
				t.setANSIConformanceLevel(61 + int(cmd.Final()-'L'))
			}
			return
		}
		if intermediate == '#' {
			switch cmd.Final() {
			case '3':
				t.setLineFormat(t.cursorY, terminalLineDoubleHeightTop)
			case '4':
				t.setLineFormat(t.cursorY, terminalLineDoubleHeightBottom)
			case '5':
				t.setLineFormat(t.cursorY, terminalLineSingle)
			case '6':
				t.setLineFormat(t.cursorY, terminalLineDoubleWidth)
			case '8': // DECALN: screen alignment test.
				t.ensureLineFormats()
				for row := t.screenTop(); row <= t.screenBottom(); row++ {
					line := make([]terminalCell, t.columns)
					for column := range line {
						line[column] = terminalCell{text: "E"}
					}
					t.lines[row] = line
					t.lineFormats[row] = terminalLineSingle
				}
				t.cursorX, t.cursorY, t.wrap = 0, t.screenTop(), false
				return
			default:
				return
			}
			t.wrap = false
			_, right := t.cursorHorizontalBounds()
			t.cursorX = min(t.cursorX, right)
			return
		}
		index := -1
		switch intermediate {
		case '(':
			index = 0
		case ')':
			index = 1
		case '*':
			index = 2
		case '+':
			index = 3
		}
		if index >= 0 {
			t.charsets[index] = cmd.Final()
			t.charsetExtensions[index] = ""
		}
		return
	}
	switch cmd.Final() {
	case 'H':
		t.setHorizontalTabStop(t.cursorX, true)
	case 'I': // HTJ: horizontal tabulation with justification.
		t.horizontalTabJustify()
	case 'J': // VTS: set a vertical tab stop.
		if t.verticalTabStops == nil {
			t.verticalTabStops = make(map[int]bool)
		}
		t.verticalTabStops[t.cursorY] = true
	case 'K': // PLD: partial line down.
		if t.partialLine < 0 {
			t.partialLine = 0
		} else {
			t.partialLine = 1
		}
	case 'L': // PLU: partial line up.
		if t.partialLine > 0 {
			t.partialLine = 0
		} else {
			t.partialLine = -1
		}
	case 'n': // LS2: locking shift G2 into GL.
		if t.conformanceLevel >= 62 {
			t.activeGL = 2
		}
	case 'o': // LS3: locking shift G3 into GL.
		if t.conformanceLevel >= 62 {
			t.activeGL = 3
		}
	case 'N': // SS2: single shift G2.
		if t.conformanceLevel >= 62 {
			t.singleShift = 2
		}
	case 'O': // SS3: single shift G3.
		if t.conformanceLevel >= 62 {
			t.singleShift = 3
		}
	case 'V': // SPA: start protected area.
		t.protect = true
	case 'W': // EPA: end protected area.
		t.protect = false
	case '~': // LS1R: invoke G1 into GR.
		t.activeGR = 1
	case '}': // LS2R: invoke G2 into GR.
		t.activeGR = 2
	case '|': // LS3R: invoke G3 into GR.
		t.activeGR = 3
	case '7':
		t.saveDECCursor()
	case '8':
		t.restoreDECCursor()
	case '6': // DECBI: back index, shifting the margins right at the left edge.
		t.clearWrap()
		left, _ := t.cursorHorizontalBounds()
		if t.cursorX > left {
			t.cursorX--
		} else {
			t.scrollColumns(1, false)
		}
	case '9': // DECFI: forward index, shifting the margins left at the right edge.
		t.clearWrap()
		_, right := t.cursorHorizontalBounds()
		if t.cursorX < right {
			t.cursorX++
		} else {
			t.scrollColumns(1, true)
		}
	case 'Z': // DECID: identify as a VT100-compatible terminal.
		t.deviceAttributes()
	case '=': // DECKPAM: application keypad.
		t.appKeypad = true
	case '>': // DECKPNM: normal keypad.
		t.appKeypad = false
	case 'D':
		t.index()
	case 'E':
		t.carriageReturn()
		t.index()
	case 'M':
		t.reverseIndex()
	case 'c':
		t.resetTerminal()
	}
}

func (t *Terminal) deviceAttributes() {
	if t.onResponse != nil {
		t.onResponse(t.csiIntroducer() + "?1;0c")
	}
}

func (t *Terminal) csi(cmd ansi.Cmd, params ansi.Params) {
	t.lastGraphicUndo.valid = false
	prefix := cmd.Prefix()
	final := cmd.Final()
	intermediate := cmd.Intermediate()
	param := func(i, fallback int) int {
		if i >= len(params) {
			return fallback
		}
		value, _, ok := params.Param(i, fallback)
		if !ok || value <= 0 {
			return fallback
		}
		return min(value, terminalMaxCSIParameter)
	}
	switch final {
	case 'm':
		switch prefix {
		case 0:
			if intermediate == 0 {
				t.sgr(params)
			}
		case '>': // XTMODKEYS: set/reset modifyOtherKeys.
			if intermediate != 0 {
				break
			}
			for i := range params {
				resource, _, _ := params.Param(i, 0)
				if resource != 4 {
					continue
				}
				value, _, provided := params.Param(i+1, 0)
				if !provided {
					value = 0 // An omitted value restores the initial setting.
				}
				if value >= 0 && value <= 3 {
					t.modifyOtherKeys = value
				}
			}
		case '?': // XTQMODKEYS: report keyboard modifier options.
			// The reply is the bare control that restores the state. Wrapped in the
			// DCS of a DECRQSS reply, Vim takes it for typed keys.
			if intermediate == 0 && t.onResponse != nil {
				for i := range params {
					resource, _, _ := params.Param(i, 0)
					if resource != 4 {
						continue
					}
					var control string
					if t.modifyOtherKeys < 0 {
						control = fmt.Sprintf("%s>4n", t.csiIntroducer())
					} else if t.modifyOtherKeys == 0 {
						control = fmt.Sprintf("%s>4m", t.csiIntroducer())
					} else {
						control = fmt.Sprintf("%s>4;%dm", t.csiIntroducer(), t.modifyOtherKeys)
					}
					t.onResponse(control)
				}
			}
		}
	case 'c': // Primary device attributes.
		if intermediate == 0 && (prefix == 0 || prefix == '?' || prefix == '>' || prefix == '=') && t.onResponse != nil {
			switch prefix {
			case '>':
				t.onResponse(t.csiIntroducer() + ">0;0;0c") // Secondary device attributes.
			case '=':
				t.onResponse(t.dcsIntroducer() + "!|00000000" + t.stringTerminator()) // Tertiary device attributes.
			default:
				t.onResponse(t.csiIntroducer() + "?1;0c")
			}
		}
	case 'n': // Device status and cursor-position reports.
		if intermediate != 0 || (prefix != 0 && prefix != '?' && prefix != '>') {
			break
		}
		if prefix == '>' {
			for i := range params {
				resource, _, _ := params.Param(i, 0)
				if resource == 4 {
					t.modifyOtherKeys = -1
				}
			}
		} else if t.onResponse != nil {
			request := param(0, 0)
			if prefix == '?' {
				switch request {
				case 6:
					row, column := t.cursorReportPosition()
					t.onResponse(fmt.Sprintf("%s?%d;%dR", t.csiIntroducer(), row, column))
				case 15:
					t.onResponse(t.csiIntroducer() + "?11n") // No printer is attached.
				case 25:
					t.onResponse(t.csiIntroducer() + "?20n") // User-defined keys are unlocked.
				case 26:
					t.onResponse(t.csiIntroducer() + "?27;1;0;0n") // North American keyboard, ready.
				case 55:
					t.onResponse(t.csiIntroducer() + "?53n") // No locator is available.
				case 56:
					t.onResponse(t.csiIntroducer() + "?57;0n") // Locator type is unknown.
				case 75:
					t.onResponse(t.csiIntroducer() + "?70n") // Ready with no data-integrity errors.
				case 85:
					t.onResponse(t.csiIntroducer() + "?83n") // Multiple sessions are not configured.
				}
			} else {
				switch request {
				case 5:
					t.onResponse(t.csiIntroducer() + "0n")
				case 6:
					row, column := t.cursorReportPosition()
					t.onResponse(fmt.Sprintf("%s%d;%dR", t.csiIntroducer(), row, column))
				}
			}
		}
	case 'x': // DECREQTPARM: report the VT100-compatible fixed serial parameters.
		if prefix == 0 && intermediate == '$' { // DECFRA: fill a rectangular area.
			t.fillRectangularArea(params)
		} else if prefix == 0 && intermediate == '*' { // DECSACE: select rendition-change extent.
			if extent, _, ok := params.Param(0, 0); ok && extent >= 0 && extent <= 2 {
				t.attributeExtent = extent
			}
		} else {
			request := param(0, 0)
			if prefix == 0 && intermediate == 0 && request >= 0 && request <= 1 && t.onResponse != nil {
				t.onResponse(fmt.Sprintf("%s%d;1;1;128;128;1;0x", t.csiIntroducer(), request+2))
			}
		}
	case 'A':
		if prefix == 0 && intermediate == ' ' { // SR: scroll right.
			t.scrollColumns(param(0, 1), false)
			break
		}
		if prefix != 0 || intermediate != 0 {
			break
		}
		t.clearWrap()
		t.cursorY = max(t.cursorUpLimit(), t.cursorY-param(0, 1))
	case 'B':
		if prefix != 0 || intermediate != 0 {
			break
		}
		t.clearWrap()
		t.cursorY = min(t.cursorDownLimit(), t.cursorY+param(0, 1))
	case 'C':
		if prefix != 0 || intermediate != 0 {
			break
		}
		t.clearWrap()
		right := t.cursorRightLimit()
		t.cursorX = min(right, t.cursorX+param(0, 1))
	case 'D':
		if prefix != 0 || intermediate != 0 {
			break
		}
		t.clearWrap()
		left := t.cursorLeftLimit()
		t.cursorX = max(left, t.cursorX-param(0, 1))
	case 'a': // HPR: horizontal position relative.
		if prefix != 0 || intermediate != 0 {
			break
		}
		t.clearWrap()
		right := t.cursorRightLimit()
		t.cursorX = min(right, t.cursorX+param(0, 1))
	case 'e': // VPR: vertical position relative.
		if prefix != 0 || intermediate != 0 {
			break
		}
		t.clearWrap()
		t.cursorY = min(t.cursorDownLimit(), t.cursorY+param(0, 1))
	case 'j': // HPB: horizontal position backward.
		if prefix != 0 || intermediate != 0 {
			break
		}
		t.clearWrap()
		t.cursorX = max(t.cursorLeftLimit(), t.cursorX-param(0, 1))
	case 'k': // VPB: vertical position backward.
		if prefix != 0 || intermediate != 0 {
			break
		}
		t.clearWrap()
		t.cursorY = max(t.cursorUpLimit(), t.cursorY-param(0, 1))
	case 'b': // REP: repeat the last graphic character.
		if prefix != 0 || intermediate != 0 {
			break
		}
		if t.lastGraphic != 0 {
			for range param(0, 1) {
				t.printCell(t.lastGraphic)
			}
		}
	case 'E':
		if prefix != 0 || intermediate != 0 {
			break
		}
		t.clearWrap()
		t.cursorY = min(t.cursorDownLimit(), t.cursorY+param(0, 1))
		t.carriageReturn()
	case 'F':
		if prefix != 0 || intermediate != 0 {
			break
		}
		t.clearWrap()
		t.cursorY = max(t.cursorUpLimit(), t.cursorY-param(0, 1))
		t.carriageReturn()
	case 'G', '`':
		if prefix != 0 || intermediate != 0 {
			break
		}
		left, right := t.cursorAddressHorizontalBounds()
		x := param(0, 1) - 1
		if t.originMode && t.leftRightMarginMode {
			x += left
		}
		t.cursorX = clampInt(x, left, right)
		t.wrap = false
	case 'I': // CHT: forward tabulation.
		if prefix != 0 || intermediate != 0 {
			break
		}
		t.clearWrap()
		for range param(0, 1) {
			next := t.nextTabStop(t.cursorX)
			if next == t.cursorX {
				break
			}
			t.cursorX = next
		}
	case 'Z': // CBT: backward tabulation.
		if prefix != 0 || intermediate != 0 {
			break
		}
		t.clearWrap()
		for range param(0, 1) {
			previous := t.previousTabStop(t.cursorX)
			if previous == t.cursorX {
				break
			}
			t.cursorX = previous
		}
	case 'Y': // CVT: move to the n-th following vertical tabulation stop.
		if prefix != 0 || intermediate != 0 {
			break
		}
		t.verticalTab(param(0, 1), false)
	case 'g': // TBC: clear the current tab stop or all stops.
		if prefix != 0 || intermediate != 0 {
			break
		}
		switch param(0, 0) {
		case 0:
			t.setHorizontalTabStop(t.cursorX, false)
		case 1:
			delete(t.verticalTabStops, t.cursorY)
		case 2:
			t.clearHorizontalTabStops(t.cursorY)
		case 3:
			t.clearAllHorizontalTabStops()
		case 4:
			clear(t.verticalTabStops)
		case 5:
			t.clearAllHorizontalTabStops()
			clear(t.verticalTabStops)
		}
	case 'W': // CTC: set or clear tabulation stops.
		if prefix != 0 || intermediate != 0 {
			break
		}
		if len(params) == 0 {
			t.setHorizontalTabStop(t.cursorX, true)
			break
		}
		for i := range params {
			operation, _, _ := params.Param(i, 0)
			switch operation {
			case 0:
				t.setHorizontalTabStop(t.cursorX, true)
			case 1:
				if t.verticalTabStops == nil {
					t.verticalTabStops = make(map[int]bool)
				}
				t.verticalTabStops[t.cursorY] = true
			case 2:
				t.setHorizontalTabStop(t.cursorX, false)
			case 3:
				delete(t.verticalTabStops, t.cursorY)
			case 4:
				t.clearHorizontalTabStops(t.cursorY)
			case 5:
				t.clearAllHorizontalTabStops()
			case 6:
				clear(t.verticalTabStops)
			}
		}
	case 'd':
		if prefix != 0 || intermediate != 0 {
			break
		}
		t.clearWrap()
		top, bottom := t.cursorVerticalBounds()
		row := param(0, 1) - 1
		if t.originMode {
			row += top
		} else {
			row += t.screenTop()
		}
		t.cursorY = clampInt(row, top, bottom)
	case 'H', 'f':
		if prefix != 0 || intermediate != 0 {
			break
		}
		top, bottom := t.cursorVerticalBounds()
		row := param(0, 1) - 1
		if t.originMode {
			row += top
		} else {
			row += t.screenTop()
		}
		t.cursorY = clampInt(row, top, bottom)
		left, right := t.cursorAddressHorizontalBounds()
		x := param(1, 1) - 1
		if t.originMode && t.leftRightMarginMode {
			x += left
		}
		t.cursorX = clampInt(x, left, right)
		t.wrap = false
	case 'J':
		if intermediate != 0 || (prefix != 0 && prefix != '?') {
			break
		}
		mode := param(0, 0)
		if mode >= 0 && mode <= 2 {
			t.clearWrap()
		}
		if prefix == '?' {
			t.eraseDisplaySelective(mode)
		} else {
			t.eraseDisplay(mode)
		}
	case 'K':
		if intermediate != 0 || (prefix != 0 && prefix != '?') {
			break
		}
		mode := param(0, 0)
		if mode >= 0 && mode <= 2 {
			t.clearWrap()
		}
		if prefix == '?' {
			t.eraseLineSelective(mode)
		} else {
			t.eraseLine(mode)
		}
	case 's':
		if intermediate != 0 || (prefix != 0 && prefix != '?') {
			break
		}
		if prefix == 0 && intermediate == 0 && t.leftRightMarginMode {
			leftValue, _, hasLeft := params.Param(0, 1)
			if !hasLeft {
				leftValue = 1
			}
			rightValue, _, hasRight := params.Param(1, t.columns)
			if !hasRight {
				rightValue = t.columns
			}
			if leftValue == 0 || rightValue == 0 {
				t.marginLeft, t.marginRight = 0, t.columns-1
			} else if leftValue >= 1 && leftValue < rightValue && rightValue <= t.columns {
				t.marginLeft, t.marginRight = leftValue-1, rightValue-1
			} else {
				break
			}
			t.cursorX = 0
			t.cursorY = t.screenTop()
			if t.originMode {
				t.cursorX = t.marginLeft
				t.cursorY = t.scrollRegionTop()
			}
			t.wrap = false
			break
		}
		if prefix != '?' {
			t.savedX, t.savedY = t.cursorX, t.cursorY
			break
		}
		if t.savedPrivateModes == nil {
			t.savedPrivateModes = make(map[int]bool)
		}
		modes := []int{1, 3, 5, 6, 7, 9, 12, 25, 42, 45, 47, 66, 67, 69, 1000, 1002, 1003, 1004, 1005, 1006, 1007, 1015, 1016, 1034, 1047, 1049, 2004, 2026}
		if len(params) != 0 {
			modes = modes[:0]
			for i := range params {
				mode, _, _ := params.Param(i, 0)
				modes = append(modes, mode)
			}
		}
		for _, mode := range modes {
			t.savedPrivateModes[mode] = t.privateModeEnabled(mode)
		}
	case 'u':
		if intermediate != 0 {
			break
		}
		switch prefix {
		case '?': // Kitty keyboard protocol: report the active enhancement flags.
			if t.onResponse != nil {
				t.onResponse(fmt.Sprintf("%s?%du", t.csiIntroducer(), t.kittyKeyboardFlags))
			}
		case '>': // Push the current Kitty keyboard flags, then set the new flags.
			flags := 0
			if len(params) > 0 {
				flags, _, _ = params.Param(0, 0)
			}
			t.pushKittyKeyboardFlags(flags)
		case '<': // Pop Kitty keyboard flags. An empty stack resets all flags.
			count := 1
			if len(params) > 0 {
				count, _, _ = params.Param(0, 1)
				if count == 0 {
					count = 1
				}
			}
			t.popKittyKeyboardFlags(count)
		case '=': // Set, add, or remove progressive-enhancement flags.
			flags, mode := 0, 1
			if len(params) > 0 {
				flags, _, _ = params.Param(0, 0)
			}
			if len(params) > 1 {
				mode, _, _ = params.Param(1, 1)
			}
			t.setKittyKeyboardFlags(flags, mode)
		case 0:
			top, bottom := t.cursorVerticalBounds()
			left, right := t.cursorAddressHorizontalBounds()
			t.cursorX, t.cursorY = clampInt(t.savedX, left, right), clampInt(t.savedY, top, bottom)
			t.wrap = false
		}
	case 'h', 'l':
		if intermediate != 0 || (prefix != 0 && prefix != '?') {
			break
		}
		if prefix == '?' {
			for i := range params {
				mode, _, _ := params.Param(i, 0)
				t.setPrivateMode(mode, final == 'h')
			}
		} else if prefix == 0 {
			for i := range params {
				mode, _, _ := params.Param(i, 0)
				switch mode {
				case 2:
					t.keyboardActionMode = final == 'h'
				case 4:
					t.insertMode = final == 'h'
				case 12: // SRM: set disables local echo; reset enables it.
					t.setSendReceiveMode(final == 'h')
				case 20:
					t.lineFeedMode = final == 'h'
				case 18: // TSM: set uses multiple lines; reset affects the active line only.
					t.tabStopModeMultiple = final == 'h'
				}
			}
		}
	case 'r': // DECSTBM: set scrolling margins in 1-based screen rows.
		if prefix == 0 && intermediate == '$' { // DECCARA: change rendition in a rectangular area.
			t.changeRectangularAreaAttributes(params, false)
			break
		}
		if intermediate != 0 || (prefix != 0 && prefix != '?') {
			break
		}
		if prefix == '?' {
			if len(params) == 0 {
				for _, mode := range []int{1, 3, 5, 6, 7, 9, 12, 25, 42, 45, 47, 66, 67, 69, 1000, 1002, 1003, 1004, 1005, 1006, 1007, 1015, 1016, 1034, 1047, 1049, 2004, 2026} {
					if enabled, ok := t.savedPrivateModes[mode]; ok {
						t.setPrivateMode(mode, enabled)
					}
				}
			} else {
				for i := range params {
					mode, _, _ := params.Param(i, 0)
					if enabled, ok := t.savedPrivateModes[mode]; ok {
						t.setPrivateMode(mode, enabled)
					}
				}
			}
			break
		}
		base := t.screenTop()
		top, bottom := param(0, 1)-1, param(1, t.rows)-1
		if top < 0 || bottom >= t.rows || top >= bottom {
			break
		}
		t.marginTop, t.marginBottom = top, bottom
		t.cursorX = 0
		if t.originMode {
			if t.leftRightMarginMode {
				t.cursorX = t.marginLeft
			}
			t.cursorY = base + t.marginTop
		} else {
			t.cursorY = base
		}
		t.wrap = false
	case 'q':
		if prefix == 0 && intermediate == '#' { // XTPOPSGR.
			t.popSGR()
		} else if prefix == '>' && intermediate == 0 && param(0, 0) == 0 && t.onResponse != nil { // XTVERSION.
			t.onResponse(t.dcsIntroducer() + ">|fluidui terminal" + t.stringTerminator())
		} else if prefix == 0 && intermediate == ' ' { // DECSCUSR.
			style := param(0, 0)
			switch {
			case style == 0:
				t.cursorStyle = 1 // Blinking block.
			case style == 7:
				t.cursorStyle = 0 // Restore the configured initial style.
			case style >= 1 && style <= 6:
				t.cursorStyle = style
			}
		} else if prefix == 0 && intermediate == '"' { // DECSCA: select character protection attribute.
			t.protect = param(0, 0) == 1
		}
	case 'z': // DECERA: erase a rectangular area.
		if prefix == 0 && intermediate == '$' {
			t.eraseRectangularArea(params, false)
		}
	case 't': // Xterm window reports used by terminal capability probes.
		if prefix == 0 && intermediate == '$' { // DECRARA: reverse rendition in a rectangular area.
			t.changeRectangularAreaAttributes(params, true)
		} else if prefix == 0 && intermediate == 0 && t.onResponse != nil {
			switch param(0, 0) {
			case 14: // Report window size in pixels.
				t.onResponse(fmt.Sprintf("%s4;%d;%dt", t.csiIntroducer(), int(math.Round(t.root.Bounds.H)), int(math.Round(t.root.Bounds.W))))
			case 16: // Report cell size in pixels.
				t.onResponse(fmt.Sprintf("%s6;%d;%dt", t.csiIntroducer(), int(math.Round(t.lineH)), int(math.Round(t.cellW))))
			case 18, 19:
				t.onResponse(fmt.Sprintf("%s8;%d;%dt", t.csiIntroducer(), t.rows, t.columns))
			}
		}
	case 'p': // DECRQM: report supported private mode state.
		if prefix == 0 && intermediate == '#' { // XTPUSHSGR.
			t.pushSGR(params)
		}
		if prefix == '?' && intermediate == '$' && t.onResponse != nil {
			for i := range params {
				mode, _, _ := params.Param(i, 0)
				state, known := t.privateModeState(mode)
				if known {
					state = 2 // Mode is supported and reset.
					if t.privateModeEnabled(mode) {
						state = 1
					}
				}
				t.onResponse(fmt.Sprintf("%s?%d;%d$y", t.csiIntroducer(), mode, state))
			}
		}
		if prefix == 0 && intermediate == '$' && t.onResponse != nil {
			for i := range params {
				mode, _, _ := params.Param(i, 0)
				state := 0 // Unsupported ANSI modes are reported as not recognised.
				switch mode {
				case 2:
					state = 2
					if t.keyboardActionMode {
						state = 1
					}
				case 12:
					state = 2
					if t.sendReceiveMode {
						state = 1
					}
				case 4:
					state = 2
					if t.insertMode {
						state = 1
					}
				case 20:
					state = 2
					if t.lineFeedMode {
						state = 1
					}
				}
				t.onResponse(fmt.Sprintf("%s%d;%d$y", t.csiIntroducer(), mode, state))
			}
		}
		if prefix == 0 && intermediate == '!' { // DECSTR: soft terminal reset.
			t.softReset()
		} else if prefix == 0 && intermediate == '"' { // DECSCL: select VT conformance and C1 encoding.
			level, _, haveLevel := params.Param(0, 61)
			if !haveLevel {
				level = 61
			}
			if level < 61 || level > 65 {
				break
			}
			controlMode, _, haveControlMode := params.Param(1, 1)
			if !haveControlMode {
				controlMode = 1
			}
			if level == 61 {
				controlMode = 1 // VT100 conformance always uses 7-bit controls.
			}
			if controlMode < 0 || controlMode > 2 {
				break
			}
			// DECSCL performs a soft reset while changing conformance and C1 mode.
			t.softReset()
			t.setANSIConformanceLevel(level)
			if level != 61 {
				t.eightBitControls = controlMode != 1
			}
		}
	case 'S':
		if prefix != 0 || intermediate != 0 {
			break
		}
		t.scrollLines(param(0, 1), true)
	case 'T':
		if prefix != 0 || intermediate != 0 {
			break
		}
		t.scrollLines(param(0, 1), false)
	case '^': // XTerm SD extension: scroll down, like DEC/ANSI CSI T.
		if prefix != 0 || intermediate != 0 {
			break
		}
		t.scrollLines(param(0, 1), false)
	case '{': // XTPUSHSGR.
		if prefix == 0 && intermediate == '#' {
			t.pushSGR(params)
		} else if prefix == 0 && intermediate == '$' { // DECSERA: selectively erase a rectangular area.
			t.eraseRectangularArea(params, true)
		}
	case '@':
		if prefix == 0 && intermediate == ' ' { // SL: scroll left.
			t.scrollColumns(param(0, 1), true)
			break
		}
		if prefix != 0 || intermediate != 0 {
			break
		}
		t.insertChars(param(0, 1))
	case 'P':
		if prefix != 0 || intermediate != 0 {
			break
		}
		t.deleteChars(param(0, 1))
	case 'X':
		if prefix != 0 || intermediate != 0 {
			break
		}
		t.eraseChars(param(0, 1))
	case 'L':
		if prefix != 0 || intermediate != 0 {
			break
		}
		t.insertLines(param(0, 1))
	case 'M':
		if prefix != 0 || intermediate != 0 {
			break
		}
		t.deleteLines(param(0, 1))
	case '}', '~':
		if prefix == 0 && intermediate == '#' && final == '}' {
			t.popSGR()
		} else if prefix == 0 && intermediate == '\'' {
			if final == '}' {
				t.insertColumns(param(0, 1))
			} else {
				t.deleteColumns(param(0, 1))
			}
		}
	}
}

const (
	kittyKeyboardDisambiguate = 1 << iota
	kittyKeyboardReportEvents
	kittyKeyboardReportAlternateKeys
	kittyKeyboardReportAllKeys
	kittyKeyboardReportText
	kittyKeyboardStackLimit = 64
)

func (t *Terminal) setKittyKeyboardFlags(flags, mode int) {
	flags &= kittyKeyboardDisambiguate | kittyKeyboardReportEvents | kittyKeyboardReportAlternateKeys | kittyKeyboardReportAllKeys | kittyKeyboardReportText
	switch mode {
	case 1:
		t.kittyKeyboardFlags = flags
	case 2:
		t.kittyKeyboardFlags |= flags
	case 3:
		t.kittyKeyboardFlags &^= flags
	}
}

func (t *Terminal) pushKittyKeyboardFlags(flags int) {
	if len(t.kittyKeyboardStack) == kittyKeyboardStackLimit {
		copy(t.kittyKeyboardStack, t.kittyKeyboardStack[1:])
		t.kittyKeyboardStack = t.kittyKeyboardStack[:len(t.kittyKeyboardStack)-1]
	}
	t.kittyKeyboardStack = append(t.kittyKeyboardStack, t.kittyKeyboardFlags)
	t.setKittyKeyboardFlags(flags, 1)
}

func (t *Terminal) popKittyKeyboardFlags(count int) {
	count = max(1, count)
	if count >= len(t.kittyKeyboardStack) {
		t.kittyKeyboardStack = nil
		t.kittyKeyboardFlags = 0
		return
	}
	t.kittyKeyboardStack = t.kittyKeyboardStack[:len(t.kittyKeyboardStack)-count]
	t.kittyKeyboardFlags = t.kittyKeyboardStack[len(t.kittyKeyboardStack)-1]
}

func (t *Terminal) privateModeState(mode int) (int, bool) {
	switch mode {
	case 1, 3, 5, 6, 7, 9, 12, 25, 42, 45, 47, 66, 67, 69, 1000, 1002, 1003, 1004, 1005, 1006, 1007, 1015, 1016, 1034, 1047, 1049, 2004, 2026:
		return 0, true
	default:
		return 0, false
	}
}

func (t *Terminal) privateModeEnabled(mode int) bool {
	switch mode {
	case 1:
		return t.appCursor
	case 3:
		return t.columnMode132
	case 5:
		return t.reverseVideo
	case 45:
		return t.reverseWrap
	case 66:
		return t.appKeypad
	case 67:
		return t.backarrowSendsBS
	case 9:
		return t.mouseX10
	case 12:
		return t.cursorBlinkOverride == 1
	case 1000:
		return t.mouseVT200
	case 1002:
		return t.mouseButtonEvent
	case 1003:
		return t.mouseAnyEvent
	case 1004:
		return t.focusReporting
	case 1034:
		return t.metaHighBit
	case 1007:
		return t.alternateScroll
	case 1005, 1006, 1015, 1016:
		return t.mouseEncoding == mode
	case 69:
		return t.leftRightMarginMode
	case 6:
		return t.originMode
	case 7:
		return t.autoWrap
	case 25:
		return t.showCur
	case 42:
		return t.nationalCharsets
	case 47, 1047, 1049:
		return t.mainScreen != nil
	case 2004:
		return t.bracketedPaste
	case 2026:
		return t.synchronizedOutput
	default:
		return false
	}
}

func (t *Terminal) captureFrame() *terminalFrame {
	if t.lineH <= 0 || t.cellW <= 0 {
		return nil
	}
	scrollY, viewportHeight := t.root.ScrollY, t.root.Bounds.H
	start := max(0, int(math.Floor((scrollY-8)/t.lineH)))
	end := min(len(t.lines), int(math.Ceil((scrollY+viewportHeight)/t.lineH)))
	if end < start {
		end = start
	}
	lines := make([][]terminalCell, end-start)
	lineFormats := make([]terminalLineFormat, end-start)
	for row := start; row < end; row++ {
		lines[row-start] = append([]terminalCell(nil), t.lines[row]...)
		lineFormats[row-start] = t.lineFormatAt(row)
	}
	return &terminalFrame{
		lines: lines, lineFormats: lineFormats, lineStart: start, cursorX: t.cursorX, cursorY: t.cursorY, partialLine: t.partialLine,
		columns: t.columns, showCursor: t.showCur, cursorStyle: t.cursorStyle, cursorBlinkOverride: t.cursorBlinkOverride,
		reverseVideo: t.reverseVideo, scrollY: scrollY, lineHeight: t.lineH,
		cellWidth: t.cellW, viewportHeight: viewportHeight,
		images: append([]terminalImage(nil), t.images...), theme: t.activePalette,
	}
}

func (t *Terminal) setPrivateMode(mode int, enabled bool) {
	activeMouseMode := t.activeMouseTrackingMode()
	switch mode {
	case 1:
		t.appCursor = enabled
	case 3: // DECCOLM: switch between 80 and 132 columns and clear the screen.
		columns := 80
		if enabled {
			columns = 132
		}
		if columns == t.columns {
			t.columnMode132 = enabled
			break
		}
		if err := t.Resize(columns, t.rows); err != nil {
			break
		}
		t.columnMode132 = enabled
		_ = t.Clear()
		if t.onResize != nil {
			t.onResize(columns, t.rows)
		}
	case 5:
		t.reverseVideo = enabled
	case 66: // DECNKM: application keypad.
		t.appKeypad = enabled
	case 6: // DECOM makes absolute cursor addressing relative to the scroll region.
		t.originMode = enabled
		if enabled {
			t.cursorY = t.scrollRegionTop()
			if t.leftRightMarginMode {
				t.cursorX = t.marginLeft
			} else {
				t.cursorX = 0
			}
		} else {
			t.cursorY = t.screenTop()
			t.cursorX = 0
		}
		t.wrap = false
	case 7: // DECAWM
		t.autoWrap = enabled
		if !enabled {
			t.clearWrap()
		}
	case 25:
		t.showCur = enabled
	case 12: // Cursor blink mode; keep cursor shape under DECSCUSR control.
		if enabled {
			t.cursorBlinkOverride = 1
		} else {
			t.cursorBlinkOverride = -1
		}
	case 42: // DECNRCM: enable national replacement character sets.
		t.nationalCharsets = enabled
	case 45: // XTREVWRAP: Backspace wraps to the previous row's right edge.
		t.reverseWrap = enabled
	case 67: // DECBKM: Backspace sends BS rather than DEL.
		t.backarrowSendsBS = enabled
	case 9: // X10 mouse button-press tracking.
		t.mouseX10 = enabled
		if !enabled && activeMouseMode == mode {
			t.mouseButtonDown = false
			t.mouseButtonModifiers = Modifiers{}
		}
	case 1000: // VT200 mouse button press/release tracking.
		t.mouseVT200 = enabled
		if !enabled && activeMouseMode == mode {
			t.mouseButtonDown = false
			t.mouseButtonModifiers = Modifiers{}
		}
	case 1002: // Button-event mouse tracking, including drag motion.
		t.mouseButtonEvent = enabled
		if !enabled && activeMouseMode == mode {
			t.mouseButtonDown = false
			t.mouseButtonModifiers = Modifiers{}
		}
	case 1003: // Any-event mouse tracking, including hover motion.
		t.mouseAnyEvent = enabled
		if !enabled && activeMouseMode == mode {
			t.mouseButtonDown = false
			t.mouseButtonModifiers = Modifiers{}
		}
	case 1004: // Focus reporting (xterm).
		t.focusReporting = enabled
	case 1034: // Eight-bit Alt/Meta input (xterm).
		t.metaHighBit = enabled
	case 1007: // Alternate scroll translates wheel input to cursor keys on the alternate screen.
		t.alternateScroll = enabled
	case 1005, 1006, 1015, 1016: // Mouse coordinate encoding.
		if enabled {
			t.mouseEncoding = mode
		} else if t.mouseEncoding == mode {
			t.mouseEncoding = 0
		}
	case 69: // DECLRMM: enable left/right margins.
		t.leftRightMarginMode = enabled
		t.marginLeft, t.marginRight = 0, t.columns-1
		t.cursorX, t.wrap = t.marginLeft, false
	case 1048: // DECSC/DECRC without switching screen buffers.
		if enabled {
			t.saveDECCursor()
		} else {
			t.restoreDECCursor()
		}
	case 47:
		t.setAlternateScreen(enabled)
	case 1047:
		if enabled {
			t.setAlternateScreen(true)
		} else {
			t.setAlternateScreen(false)
			t.clearAlternateScreen()
		}
	case 1049:
		if enabled {
			t.saveDECCursor()
			t.clearAlternateScreen()
			t.setAlternateScreen(true)
		} else {
			t.setAlternateScreen(false)
			t.restoreDECCursor()
		}
	case 2004:
		t.bracketedPaste = enabled
	case 2026:
		if enabled && !t.synchronizedOutput {
			t.syncFrame = t.captureFrame()
		}
		t.synchronizedOutput = enabled
		if !enabled {
			t.syncFrame = nil
		}
	}
}

func (t *Terminal) clearAlternateScreen() {
	t.altScreen = nil
}

func (t *Terminal) setAlternateScreen(enabled bool) {
	if enabled == (t.mainScreen != nil) {
		return
	}
	t.ensureLineFormats()
	follow := t.follow
	if enabled {
		main := make([][]terminalCell, len(t.lines))
		for i := range t.lines {
			main[i] = append([]terminalCell(nil), t.lines[i]...)
		}
		t.mainScreen = &terminalScreen{
			lines: main, lineFormats: append([]terminalLineFormat(nil), t.lineFormats...), cursorX: t.cursorX, cursorY: t.cursorY, partialLine: t.partialLine, savedX: t.savedX, savedY: t.savedY,
			marginTop: t.marginTop, marginBottom: t.marginBottom, marginLeft: t.marginLeft,
			marginRight: t.marginRight, leftRightMarginMode: t.leftRightMarginMode,
			wrap: t.wrap, showCur: t.showCur, scrollX: t.root.ScrollX, scrollY: t.root.ScrollY, follow: t.follow,
			savedCursor:        t.savedCursor,
			lineTabStops:       cloneTerminalTabStopLines(t.lineTabStops),
			verticalTabStops:   cloneTerminalTabStops(t.verticalTabStops),
			kittyKeyboardFlags: t.kittyKeyboardFlags, kittyKeyboardStack: t.kittyKeyboardStack,
		}
		if alt := t.altScreen; alt != nil {
			t.lines = alt.lines
			t.lineFormats = append(t.lineFormats[:0], alt.lineFormats...)
			t.lineTabStops = cloneTerminalTabStopLines(alt.lineTabStops)
			t.cursorX, t.cursorY, t.savedX, t.savedY = alt.cursorX, alt.cursorY, alt.savedX, alt.savedY
			t.partialLine = alt.partialLine
			t.savedCursor = alt.savedCursor
			t.verticalTabStops = cloneTerminalTabStops(alt.verticalTabStops)
			t.marginTop, t.marginBottom = alt.marginTop, alt.marginBottom
			t.marginLeft, t.marginRight = alt.marginLeft, alt.marginRight
			t.leftRightMarginMode = alt.leftRightMarginMode
			t.wrap, t.showCur = alt.wrap, alt.showCur
			t.kittyKeyboardFlags, t.kittyKeyboardStack = alt.kittyKeyboardFlags, alt.kittyKeyboardStack
			t.root.ScrollX, t.root.ScrollY = alt.scrollX, alt.scrollY
		} else {
			t.lines = make([][]terminalCell, t.rows)
			t.lineFormats = make([]terminalLineFormat, t.rows)
			t.lineTabStops = make([]map[int]bool, t.rows)
			t.ensureLineTabStops()
			t.cursorX, t.cursorY, t.savedX, t.savedY = 0, 0, 0, 0
			t.partialLine = 0
			t.verticalTabStops = make(map[int]bool)
			t.savedCursor = t.altSavedCursor
			t.marginTop, t.marginBottom = 0, 0
			t.marginLeft, t.marginRight = 0, max(0, t.columns-1)
			t.leftRightMarginMode = false
			t.wrap, t.showCur = false, true
			t.kittyKeyboardFlags, t.kittyKeyboardStack = t.altKeyboardFlags, t.altKeyboardStack
		}
		t.follow = false
		follow = false
		if t.altScreen == nil {
			t.root.ScrollX, t.root.ScrollY = 0, 0
		}
	} else if main := t.mainScreen; main != nil {
		t.altScreen = &terminalScreen{
			lines: t.lines, lineFormats: append([]terminalLineFormat(nil), t.lineFormats...), cursorX: t.cursorX, cursorY: t.cursorY, partialLine: t.partialLine, savedX: t.savedX, savedY: t.savedY,
			marginTop: t.marginTop, marginBottom: t.marginBottom, marginLeft: t.marginLeft,
			marginRight: t.marginRight, leftRightMarginMode: t.leftRightMarginMode,
			wrap: t.wrap, showCur: t.showCur, scrollX: t.root.ScrollX, scrollY: t.root.ScrollY,
			savedCursor: t.savedCursor, kittyKeyboardFlags: t.kittyKeyboardFlags,
			kittyKeyboardStack: t.kittyKeyboardStack,
			lineTabStops:       cloneTerminalTabStopLines(t.lineTabStops),
			verticalTabStops:   cloneTerminalTabStops(t.verticalTabStops),
		}
		t.altSavedCursor = t.savedCursor
		t.savedCursor = main.savedCursor
		t.altKeyboardFlags, t.altKeyboardStack = t.kittyKeyboardFlags, t.kittyKeyboardStack
		t.kittyKeyboardFlags, t.kittyKeyboardStack = main.kittyKeyboardFlags, main.kittyKeyboardStack
		t.lines = main.lines
		t.lineFormats = append(t.lineFormats[:0], main.lineFormats...)
		t.lineTabStops = cloneTerminalTabStopLines(main.lineTabStops)
		t.cursorX, t.cursorY = main.cursorX, main.cursorY
		t.partialLine = main.partialLine
		t.savedX, t.savedY = main.savedX, main.savedY
		t.verticalTabStops = cloneTerminalTabStops(main.verticalTabStops)
		t.marginTop, t.marginBottom = main.marginTop, main.marginBottom
		t.marginLeft, t.marginRight = main.marginLeft, main.marginRight
		t.leftRightMarginMode = main.leftRightMarginMode
		t.wrap, t.showCur = main.wrap, main.showCur
		t.follow = main.follow
		follow = main.follow
		t.root.ScrollX, t.root.ScrollY = main.scrollX, main.scrollY
		t.mainScreen = nil
	}
	t.trimHistory()
	t.updateExtent()
	_ = t.ui.ScrollTo(t.root.ID, t.root.ScrollX, t.root.ScrollY)
	t.follow = follow
}

func (t *Terminal) sgr(params ansi.Params) {
	if len(params) == 0 {
		t.style = terminalStyle{}
		return
	}
	for i := 0; i < len(params); i++ {
		code, hasMore, _ := params.Param(i, 0)
		switch {
		case code == 0:
			t.style = terminalStyle{}
		case code == 1:
			t.style.bold = true
		case code == 2:
			t.style.faint = true
		case code == 3:
			t.style.italic = true
		case code == 20:
			t.style.fraktur = true
		case code == 5:
			t.style.blink, t.style.rapidBlink = true, false
		case code == 6:
			t.style.blink, t.style.rapidBlink = false, true
		case code == 4:
			style := 1
			if hasMore && i+1 < len(params) {
				style, _, _ = params.Param(i+1, 1)
				i++
			}
			t.style.underline = style > 0
			t.style.underlineStyle = clampInt(style, 0, 5)
		case code == 21:
			t.style.underline, t.style.underlineStyle = true, 2
		case code == 8:
			t.style.conceal = true
		case code == 7:
			t.style.inverse = true
		case code == 9:
			t.style.strike = true
		case code >= 60 && code <= 64:
			t.style.ideogram = code
		case code == 65:
			t.style.ideogram = 0
		case code == 51:
			t.style.framed, t.style.encircled = true, false
		case code == 52:
			t.style.framed, t.style.encircled = false, true
		case code == 54:
			t.style.framed, t.style.encircled = false, false
		case code == 73:
			t.style.superscript, t.style.subscript = true, false
		case code == 74:
			t.style.superscript, t.style.subscript = false, true
		case code == 75:
			t.style.superscript, t.style.subscript = false, false
		case code == 22:
			t.style.bold, t.style.faint = false, false
		case code == 23:
			t.style.italic, t.style.fraktur = false, false
		case code == 25:
			t.style.blink, t.style.rapidBlink = false, false
		case code == 24:
			t.style.underline, t.style.underlineStyle = false, 0
		case code == 28:
			t.style.conceal = false
		case code == 27:
			t.style.inverse = false
		case code == 29:
			t.style.strike = false
		case code == 53:
			t.style.overline = true
		case code == 55:
			t.style.overline = false
		case code == 39:
			t.style.foreground = terminalColor{}
		case code == 49:
			t.style.background = terminalColor{}
		case code == 59:
			t.style.underlineColor = terminalColor{}
		case code >= 30 && code <= 37:
			t.style.foreground = terminalIndexed(code - 30)
		case code >= 90 && code <= 97:
			t.style.foreground = terminalIndexed(code - 90 + 8)
		case code >= 40 && code <= 47:
			t.style.background = terminalIndexed(code - 40)
		case code >= 100 && code <= 107:
			t.style.background = terminalIndexed(code - 100 + 8)
		case code == 38 || code == 48 || code == 58:
			ink, consumed, ok := terminalExtendedColor(params, i)
			if ok {
				if code == 38 {
					t.style.foreground = ink
				} else if code == 48 {
					t.style.background = ink
				} else {
					t.style.underlineColor = ink
				}
				i += consumed
			}
		}
	}
}

func terminalExtendedColor(params ansi.Params, start int) (terminalColor, int, bool) {
	if start+2 >= len(params) {
		return terminalColor{}, 0, false
	}
	mode, _, _ := params.Param(start+1, -1)
	colon := params[start].HasMore()
	colonCount := 0
	if colon {
		end := start
		for end < len(params) {
			colonCount++
			if !params[end].HasMore() {
				break
			}
			end++
		}
	}
	switch mode {
	case 5:
		value, _, _ := params.Param(start+2, -1)
		if value < 0 || colon && colonCount != 3 {
			return terminalColor{}, 0, false
		}
		return terminalIndexed(clampInt(value, 0, 255)), 2, true
	case 2:
		component := start + 2
		consumed := 4
		if colon {
			// ISO colour syntax carries an optional color-space slot between
			// mode and RGB; TUIs commonly leave it empty (38:2::R:G:B).
			switch colonCount {
			case 5: // 38:2:R:G:B (no color-space slot)
			case 6: // 38:2:<color-space>:R:G:B
				component++
				consumed++
			default:
				return terminalColor{}, 0, false
			}
		}
		if component+2 >= len(params) {
			return terminalColor{}, 0, false
		}
		r, _, okR := params.Param(component, -1)
		g, _, okG := params.Param(component+1, -1)
		b, _, okB := params.Param(component+2, -1)
		if !okR || !okG || !okB || r < 0 || g < 0 || b < 0 {
			return terminalColor{}, 0, false
		}
		return terminalColor{mode: terminalRGB, rgb: color.NRGBA{R: uint8(clampInt(r, 0, 255)), G: uint8(clampInt(g, 0, 255)), B: uint8(clampInt(b, 0, 255)), A: 255}}, consumed, true
	}
	return terminalColor{}, 0, false
}

func (t *Terminal) eraseLine(mode int) {
	t.ensureRow(t.cursorY)
	line := t.lines[t.cursorY]
	switch mode {
	case 0:
		if t.style.background.mode == 0 {
			line = line[:min(len(line), t.cursorX)]
			t.lines[t.cursorY] = line
			t.repairWideCells(t.cursorY)
		} else {
			for x := t.cursorX; x < t.columns; x++ {
				t.setCell(t.cursorY, x, t.eraseBlankCell())
			}
			t.repairWideCells(t.cursorY)
		}
	case 1:
		for x := 0; x <= min(t.cursorX, t.columns-1); x++ {
			t.eraseCell(t.cursorY, x)
		}
		return
	case 2:
		for x := 0; x < t.columns; x++ {
			t.setCell(t.cursorY, x, t.eraseBlankCell())
		}
		t.repairWideCells(t.cursorY)
		return
	}
	t.lines[t.cursorY] = line
}

func (t *Terminal) eraseDisplay(mode int) {
	switch mode {
	case 0:
		t.eraseLine(0)
		for row := t.cursorY + 1; row <= t.screenBottom(); row++ {
			t.eraseRow(row)
		}
	case 1:
		for y := t.screenTop(); y < t.cursorY; y++ {
			t.eraseRow(y)
		}
		t.eraseLine(1)
	case 2:
		for y := t.screenTop(); y <= t.screenBottom(); y++ {
			t.eraseRow(y)
		}
	case 3:
		t.dropRows(t.screenTop())
	}
}

func (t *Terminal) eraseLineSelective(mode int) {
	start, end := 0, t.columns-1
	switch mode {
	case 0:
		start = t.cursorX
	case 1:
		end = t.cursorX
	case 2:
	default:
		return
	}
	for column := start; column <= end; column++ {
		t.eraseCellSelective(t.cursorY, column)
	}
}

func (t *Terminal) eraseDisplaySelective(mode int) {
	top, bottom := t.screenTop(), t.screenBottom()
	switch mode {
	case 0:
		t.eraseLineSelective(0)
		for row := t.cursorY + 1; row <= bottom; row++ {
			t.eraseRowSelective(row)
		}
	case 1:
		for row := top; row < t.cursorY; row++ {
			t.eraseRowSelective(row)
		}
		t.eraseLineSelective(1)
	case 2:
		for row := top; row <= bottom; row++ {
			t.eraseRowSelective(row)
		}
	case 3:
		// DECSED mode 3 erases saved lines selectively. Keep the history rows
		// themselves so cursor, selection, image, and viewport row indexes stay
		// stable; only erasable characters are cleared.
		for row := 0; row < top; row++ {
			t.eraseRowSelective(row)
		}
	}
}

func (t *Terminal) eraseRowSelective(row int) {
	for column := 0; column < t.columns; column++ {
		t.eraseCellSelective(row, column)
	}
}

func (t *Terminal) eraseCellSelective(row, column int) {
	if row >= 0 && row < len(t.lines) && column >= 0 && column < len(t.lines[row]) && t.lines[row][column].protected {
		return
	}
	t.eraseCell(row, column)
}

// rectangularAreaBounds converts the VT420 rectangle coordinates to the
// active screen and clips them to the visible grid. Origin mode shifts the
// rectangle origin to the scrolling region (and to the left/right margins
// when DECLRMM is active).
func (t *Terminal) rectangularAreaBounds(params ansi.Params, offset int) (top, left, bottom, right int, ok bool) {
	if len(params) < offset+4 {
		return 0, 0, 0, 0, false
	}
	coordinate := func(index int) int {
		value, _, provided := params.Param(index, 1)
		if !provided || value <= 0 {
			return 1
		}
		return min(value, terminalMaxCSIParameter)
	}
	top, left = coordinate(offset), coordinate(offset+1)
	bottom, right = coordinate(offset+2), coordinate(offset+3)
	if top > bottom || left > right {
		return 0, 0, 0, 0, false
	}
	rowOrigin, columnOrigin := t.screenTop(), 0
	if t.originMode {
		rowOrigin = t.scrollRegionTop()
		if t.leftRightMarginMode {
			columnOrigin = t.marginLeft
		}
	}
	top, bottom = rowOrigin+top-1, rowOrigin+bottom-1
	left, right = columnOrigin+left-1, columnOrigin+right-1
	top, bottom = max(top, t.screenTop()), min(bottom, t.screenBottom())
	left, right = max(left, 0), min(right, t.columns-1)
	return top, left, bottom, right, top <= bottom && left <= right
}

func (t *Terminal) fillRectangularArea(params ansi.Params) {
	if len(params) < 5 {
		return
	}
	value, _, provided := params.Param(0, ' ')
	if !provided {
		value = ' '
	}
	r := rune(value)
	if !utf8.ValidRune(r) || ansi.StringWidth(string(r)) != 1 {
		return
	}
	top, left, bottom, right, ok := t.rectangularAreaBounds(params, 1)
	if !ok {
		return
	}
	t.clearWrap()
	cell := terminalCell{text: string(r), hyperlink: t.hyperlink, style: t.style, protected: t.protect}
	for row := top; row <= bottom; row++ {
		for column := left; column <= right; column++ {
			t.setCell(row, column, cell)
		}
		t.repairWideCells(row)
	}
}

func (t *Terminal) eraseRectangularArea(params ansi.Params, selective bool) {
	top, left, bottom, right, ok := t.rectangularAreaBounds(params, 0)
	if !ok {
		return
	}
	t.clearWrap()
	for row := top; row <= bottom; row++ {
		for column := left; column <= right; column++ {
			if selective {
				t.eraseCellSelective(row, column)
			} else {
				t.eraseCell(row, column)
			}
		}
		t.repairWideCells(row)
	}
}

func (t *Terminal) changeRectangularAreaAttributes(params ansi.Params, reverse bool) {
	if len(params) < 5 {
		return
	}
	top, left, bottom, right, ok := t.rectangularAreaBounds(params, 0)
	if !ok {
		return
	}
	codes := params[4:]
	t.clearWrap()
	apply := func(row, column int) {
		if row < 0 || row >= len(t.lines) || column < 0 || column >= len(t.lines[row]) {
			if t.attributeExtent != 2 {
				return
			}
		}
		var cell terminalCell
		if row < len(t.lines) && column < len(t.lines[row]) {
			cell = t.lines[row][column]
		}
		if t.attributeExtent != 2 && cell.text == "" && !cell.continuation {
			return
		}
		if t.attributeExtent == 2 && cell.text == "" && !cell.continuation {
			cell.text = " "
		}
		applyTerminalRectangleSGR(&cell.style, codes, reverse)
		t.setCell(row, column, cell)
	}
	if t.attributeExtent == 2 {
		for row := top; row <= bottom; row++ {
			for column := left; column <= right; column++ {
				apply(row, column)
			}
			t.repairWideCells(row)
		}
		return
	}
	start := (top-t.screenTop())*t.columns + left
	end := (bottom-t.screenTop())*t.columns + right
	for position := start; position <= end; position++ {
		row := t.screenTop() + position/t.columns
		column := position % t.columns
		apply(row, column)
	}
}

func applyTerminalRectangleSGR(style *terminalStyle, codes ansi.Params, reverse bool) {
	setOrToggle := func(code int) {
		if reverse {
			switch code {
			case 1:
				style.bold = !style.bold
			case 4:
				style.underline = !style.underline
				if style.underline {
					style.underlineStyle = 1
				} else {
					style.underlineStyle = 0
				}
			case 5:
				style.blink = !style.blink
				style.rapidBlink = false
			case 7:
				style.inverse = !style.inverse
			case 8:
				style.conceal = !style.conceal
			}
			return
		}
		switch code {
		case 0:
			style.bold = false
			style.underline, style.underlineStyle = false, 0
			style.blink, style.rapidBlink = false, false
			style.inverse = false
		case 1:
			style.bold = true
		case 4:
			style.underline, style.underlineStyle = true, 1
		case 5:
			style.blink, style.rapidBlink = true, false
		case 7:
			style.inverse = true
		case 8:
			style.conceal = true
		}
	}
	for i := range codes {
		code, _, _ := codes.Param(i, 0)
		if code == 0 && reverse {
			for _, attribute := range [...]int{1, 4, 5, 7} {
				setOrToggle(attribute)
			}
			continue
		}
		setOrToggle(code)
	}
}

func (t *Terminal) setCell(y, x int, cell terminalCell) {
	if y < 0 || x < 0 || x >= t.columns {
		return
	}
	t.ensureRow(y)
	line := t.lines[y]
	for len(line) <= x {
		line = append(line, terminalCell{})
	}
	line[x] = cell
	t.lines[y] = line
}

func (t *Terminal) eraseCell(y, x int) {
	if y < 0 || x < 0 || x >= t.columns {
		return
	}
	t.ensureRow(y)
	line := t.lines[y]
	for len(line) <= x {
		line = append(line, terminalCell{})
	}
	if line[x].continuation {
		if x > 0 {
			line[x-1] = t.eraseBlankCell()
		}
		line[x] = t.eraseBlankCell()
		t.lines[y] = line
		return
	}
	line[x] = t.eraseBlankCell()
	if x+1 < len(line) && line[x+1].continuation {
		line[x+1] = t.eraseBlankCell()
	}
	t.lines[y] = line
}

func (t *Terminal) eraseBlankCell() terminalCell {
	return terminalCell{style: terminalStyle{background: t.style.background}}
}

func (t *Terminal) eraseRow(y int) {
	if t.style.background.mode == 0 {
		t.lines[y] = nil
		return
	}
	line := make([]terminalCell, t.columns)
	blank := t.eraseBlankCell()
	for i := range line {
		line[i] = blank
	}
	t.lines[y] = line
}

func (t *Terminal) repairWideCells(row int) {
	if row < 0 || row >= len(t.lines) {
		return
	}
	line := t.lines[row]
	for x := 0; x < len(line); x++ {
		if line[x].continuation {
			if x == 0 || line[x-1].continuation || ansi.StringWidth(line[x-1].text) < 2 {
				line[x] = t.eraseBlankCell()
			}
			continue
		}
		if ansi.StringWidth(line[x].text) > 1 && (x+1 >= len(line) || !line[x+1].continuation) {
			line[x] = t.eraseBlankCell()
		}
	}
}

func (t *Terminal) eraseChars(count int) {
	// ECH always addresses the physical remainder of the row; DECSLRM does
	// not constrain it.
	right := t.columns - 1
	t.clearWrap()
	for i := 0; i < count && t.cursorX+i <= right; i++ {
		t.setCell(t.cursorY, t.cursorX+i, t.eraseBlankCell())
		t.repairWideCells(t.cursorY)
	}
}

func (t *Terminal) insertChars(count int) {
	top, bottom := t.scrollRegion()
	left, right := t.cursorHorizontalBounds()
	t.clearWrap()
	if count <= 0 || t.cursorY < top || t.cursorY > bottom || t.cursorX < left || t.cursorX > right {
		return
	}
	t.ensureRow(t.cursorY)
	line := t.lines[t.cursorY]
	count = min(count, right-t.cursorX+1)
	for len(line) <= right {
		line = append(line, terminalCell{})
	}
	copy(line[t.cursorX+count:right+1], line[t.cursorX:right+1-count])
	for column := t.cursorX; column < t.cursorX+count; column++ {
		line[column] = t.eraseBlankCell()
	}
	t.lines[t.cursorY] = line
	t.repairWideCells(t.cursorY)
}

func (t *Terminal) deleteChars(count int) {
	if t.wrap {
		t.clearWrap()
	}
	top, bottom := t.scrollRegion()
	left, right := t.cursorHorizontalBounds()
	if t.cursorY < top || t.cursorY > bottom || t.cursorX < left || t.cursorX > right {
		return
	}
	t.clearWrap()
	if t.cursorY >= len(t.lines) || t.cursorX >= len(t.lines[t.cursorY]) {
		return
	}
	line := t.lines[t.cursorY]
	for len(line) <= right {
		line = append(line, terminalCell{})
	}
	count = min(count, right-t.cursorX+1)
	copy(line[t.cursorX:right+1-count], line[t.cursorX+count:right+1])
	for i := right - count + 1; i <= right; i++ {
		line[i] = t.eraseBlankCell()
	}
	t.lines[t.cursorY] = line
	t.repairWideCells(t.cursorY)
}

func (t *Terminal) insertLines(count int) {
	top, bottom := t.scrollRegion()
	t.clearWrap()
	left, right := 0, t.columns-1
	if t.leftRightMarginMode {
		left, right = t.cursorHorizontalBounds()
	}
	if count <= 0 || t.cursorY < top || t.cursorY > bottom || t.cursorX < left || t.cursorX > right {
		return
	}
	count = min(count, bottom-t.cursorY+1)
	for row := bottom; row >= t.cursorY+count; row-- {
		t.copyHorizontalCells(row, row-count, left, right, true)
	}
	for row := t.cursorY; row < t.cursorY+count; row++ {
		t.eraseHorizontalCells(row, left, right, true)
	}
	t.cursorX, t.wrap = left, false
}

func (t *Terminal) deleteLines(count int) {
	top, bottom := t.scrollRegion()
	t.clearWrap()
	left, right := 0, t.columns-1
	if t.leftRightMarginMode {
		left, right = t.cursorHorizontalBounds()
	}
	if count <= 0 || t.cursorY < top || t.cursorY > bottom || t.cursorX < left || t.cursorX > right {
		return
	}
	count = min(count, bottom-t.cursorY+1)
	for row := t.cursorY; row <= bottom-count; row++ {
		t.copyHorizontalCells(row, row+count, left, right, true)
	}
	for row := bottom - count + 1; row <= bottom; row++ {
		t.eraseHorizontalCells(row, left, right, true)
	}
	t.cursorX, t.wrap = left, false
}

func (t *Terminal) insertColumns(count int) {
	top, bottom := t.scrollRegion()
	left, right := t.cursorHorizontalBounds()
	if count <= 0 || t.cursorY < top || t.cursorY > bottom || t.cursorX < left || t.cursorX > right {
		return
	}
	count = min(count, right-t.cursorX+1)
	for row := top; row <= bottom; row++ {
		t.ensureRow(row)
		line := t.lines[row]
		for len(line) <= right {
			line = append(line, terminalCell{})
		}
		copy(line[t.cursorX+count:right+1], line[t.cursorX:right+1-count])
		for column := t.cursorX; column < t.cursorX+count; column++ {
			line[column] = t.eraseBlankCell()
		}
		t.lines[row] = line
		t.repairWideCells(row)
	}
}

func (t *Terminal) deleteColumns(count int) {
	top, bottom := t.scrollRegion()
	left, right := t.cursorHorizontalBounds()
	if count <= 0 || t.cursorY < top || t.cursorY > bottom || t.cursorX < left || t.cursorX > right {
		return
	}
	count = min(count, right-t.cursorX+1)
	for row := top; row <= bottom; row++ {
		t.ensureRow(row)
		line := t.lines[row]
		for len(line) <= right {
			line = append(line, terminalCell{})
		}
		copy(line[t.cursorX:right+1-count], line[t.cursorX+count:right+1])
		for column := right - count + 1; column <= right; column++ {
			line[column] = t.eraseBlankCell()
		}
		t.lines[row] = line
		t.repairWideCells(row)
	}
}

func (t *Terminal) scrollLines(count int, up bool) {
	top, bottom := t.scrollRegion()
	count = min(max(count, 1), bottom-top+1)
	left, right := 0, t.columns-1
	if t.leftRightMarginMode {
		left, right = t.cursorHorizontalBounds()
	}
	if up {
		for row := top; row <= bottom-count; row++ {
			t.copyHorizontalCells(row, row+count, left, right, false)
		}
		for row := bottom - count + 1; row <= bottom; row++ {
			t.eraseHorizontalCells(row, left, right, false)
		}
	} else {
		for row := bottom; row >= top+count; row-- {
			t.copyHorizontalCells(row, row-count, left, right, false)
		}
		for row := top; row < top+count; row++ {
			t.eraseHorizontalCells(row, left, right, false)
		}
	}
}

func (t *Terminal) scrollColumns(count int, leftward bool) {
	top, bottom := t.scrollRegion()
	left, right := t.cursorHorizontalBounds()
	if t.cursorY < top || t.cursorY > bottom || t.cursorX < left || t.cursorX > right {
		return
	}
	count = min(max(count, 1), right-left+1)
	for row := top; row <= bottom; row++ {
		t.ensureRow(row)
		line := t.lines[row]
		for len(line) <= right {
			line = append(line, terminalCell{})
		}
		if leftward {
			copy(line[left:right+1-count], line[left+count:right+1])
			for column := right - count + 1; column <= right; column++ {
				line[column] = t.eraseBlankCell()
			}
		} else {
			copy(line[left+count:right+1], line[left:right+1-count])
			for column := left; column < left+count; column++ {
				line[column] = t.eraseBlankCell()
			}
		}
		t.lines[row] = line
		t.repairWideCells(row)
	}
}

func (t *Terminal) copyHorizontalCells(destination, source, left, right int, moveTabStops bool) {
	t.ensureRow(destination)
	t.ensureRow(source)
	if left == 0 && right == t.columns-1 {
		t.lineFormats[destination] = t.lineFormats[source]
	}
	if moveTabStops {
		t.lineTabStops[destination] = cloneTerminalTabStops(t.lineTabStops[source])
	}
	dst, src := t.lines[destination], t.lines[source]
	for len(dst) <= right {
		dst = append(dst, terminalCell{})
	}
	blank := t.eraseBlankCell()
	for column := left; column <= right; column++ {
		if column < len(src) {
			dst[column] = src[column]
		} else {
			dst[column] = blank
		}
	}
	t.lines[destination] = dst
	t.repairWideCells(destination)
}

func (t *Terminal) eraseHorizontalCells(row, left, right int, resetTabStops bool) {
	t.ensureRow(row)
	if left == 0 && right == t.columns-1 {
		t.lineFormats[row] = terminalLineSingle
	}
	if resetTabStops && left == 0 && right == t.columns-1 {
		if t.tabStopModeMultiple {
			t.lineTabStops[row] = cloneTerminalTabStops(t.tabStops)
		} else {
			t.lineTabStops[row] = make(map[int]bool)
		}
	}
	line := t.lines[row]
	for len(line) <= right {
		line = append(line, terminalCell{})
	}
	blank := t.eraseBlankCell()
	for column := left; column <= right; column++ {
		line[column] = blank
	}
	t.lines[row] = line
	t.repairWideCells(row)
}

func (t *Terminal) paint(r *Renderer, bounds Rect) {
	palette := t.palette(r.Theme)
	t.activePalette = palette
	lines, lineFormats, images := t.lines, t.lineFormats, t.images
	lineOffset, columns := 0, t.columns
	cursorX, cursorY, showCursor, cursorStyle, cursorBlinkOverride := t.cursorX, t.cursorY, t.showCur, t.cursorStyle, t.cursorBlinkOverride
	cursorPartialLine := t.partialLine
	reverseVideo, scrollY := t.reverseVideo, t.root.ScrollY
	lineHeight, cellWidth, viewportHeight := t.lineH, t.cellW, t.root.Bounds.H
	if frame := t.syncFrame; frame != nil {
		lines, lineFormats, images, lineOffset = frame.lines, frame.lineFormats, frame.images, frame.lineStart
		columns, cursorX, cursorY, cursorPartialLine = frame.columns, frame.cursorX, frame.cursorY, frame.partialLine
		showCursor, cursorStyle, cursorBlinkOverride, reverseVideo = frame.showCursor, frame.cursorStyle, frame.cursorBlinkOverride, frame.reverseVideo
		scrollY, lineHeight, cellWidth, viewportHeight = frame.scrollY, frame.lineHeight, frame.cellWidth, frame.viewportHeight
		palette = frame.theme
	}
	palette = terminalDisplayPalette(palette, reverseVideo)
	t.blinkSlow, t.blinkRapid = false, false
	r.Fill(bounds, 0, palette.Background)
	start := max(lineOffset, int(math.Floor((scrollY-8)/lineHeight)))
	end := min(lineOffset+len(lines), int(math.Ceil((scrollY+viewportHeight)/lineHeight)))
	for row := start; row < end; row++ {
		y := bounds.Y + 8 + float64(row)*lineHeight
		line := lines[row-lineOffset]
		format := terminalLineSingle
		if index := row - lineOffset; index >= 0 && index < len(lineFormats) {
			format = lineFormats[index]
		}
		cellScaleX := 1.0
		if format != terminalLineSingle {
			cellScaleX = 2
		}
		selectedFrom, selectedTo, selected := t.selectionColumns(row)
		if selected {
			r.Fill(Rect{X: bounds.X + 8 + float64(selectedFrom)*cellWidth*cellScaleX, Y: y, W: float64(selectedTo-selectedFrom) * cellWidth * cellScaleX, H: lineHeight}, 0, color.NRGBA{R: 70, G: 112, B: 184, A: 150})
		}
		for x := 0; x < len(line); {
			cell := line[x]
			hyperlink := cell.hyperlink
			style := cell.style
			if cell.text != "" && !style.conceal {
				if style.blink {
					t.blinkSlow = true
				}
				if style.rapidBlink {
					t.blinkRapid = true
				}
			}
			terminalInvert(&style, palette)
			syntaxKind := cell.syntaxKind
			partialLine := cell.partialLine
			stop := x + 1
			for stop < len(line) {
				next := line[stop].style
				terminalInvert(&next, palette)
				if next != style || line[stop].syntaxKind != syntaxKind || line[stop].partialLine != partialLine || line[stop].hyperlink != hyperlink {
					break
				}
				stop++
			}
			if style.framed || style.encircled {
				stop = x + 1
				for stop < len(line) && line[stop].continuation {
					stop++
				}
			}
			area := Rect{X: bounds.X + 8 + float64(x)*cellWidth*cellScaleX, Y: y, W: float64(stop-x) * cellWidth * cellScaleX, H: lineHeight}
			glyphArea, glyphLineHeight := area, lineHeight
			if format == terminalLineDoubleHeightTop {
				glyphArea.H = lineHeight * 2
				glyphLineHeight = lineHeight * 2
			} else if format == terminalLineDoubleHeightBottom {
				glyphArea.Y -= lineHeight
				glyphArea.H = lineHeight * 2
				glyphLineHeight = lineHeight * 2
			}
			withLineClip := func(draw func()) {
				if format == terminalLineDoubleHeightTop || format == terminalLineDoubleHeightBottom {
					r.clip(Rect{X: area.X, Y: y, W: area.W, H: lineHeight}, 0, draw)
				} else {
					draw()
				}
			}
			background := t.resolveColor(style.background, palette, true)
			if style.background.mode != 0 && background.A > 0 {
				r.Fill(area, 0, background)
			}
			if selected {
				from, to := max(x, selectedFrom), min(stop, selectedTo)
				if to > from {
					r.Fill(Rect{X: bounds.X + 8 + float64(from)*cellWidth*cellScaleX, Y: y, W: float64(to-from) * cellWidth * cellScaleX, H: lineHeight}, 0, color.NRGBA{R: 70, G: 112, B: 184, A: 150})
				}
			}
			foreground := t.resolveColor(style.foreground, palette, false)
			blinkVisible := terminalBlinkVisible(style, t.ui.AnimationTime)
			if (style.framed || style.encircled) && blinkVisible {
				withLineClip(func() { paintTerminalOutline(r, glyphArea, foreground, style.encircled) })
			}
			if value := terminalCellsText(line[x:stop]); value != "" && !style.conceal && blinkVisible {
				if style.fraktur {
					value = terminalFrakturText(value)
				}
				if syntaxKind != 0 {
					foreground = syntaxColor(syntaxKind, r.Theme)
				}
				weight := 400
				if style.bold {
					weight = 600
				}
				if style.faint {
					foreground.A = foreground.A * 2 / 3
				}
				textArea, fontSize := glyphArea, t.font
				if format == terminalLineDoubleHeightTop {
					fontSize *= 2
				} else if format == terminalLineDoubleHeightBottom {
					fontSize *= 2
				}
				if style.superscript || style.subscript || partialLine != 0 {
					fontSize *= 0.75
					if style.superscript || (!style.subscript && partialLine < 0) {
						textArea.Y += glyphLineHeight * 0.08
					} else {
						textArea.Y += glyphLineHeight * 0.22
					}
				}
				drawText := func() {
					draw := func() {
						r.WithFontFamily(MonospaceFont, func() {
							if format == terminalLineDoubleWidth {
								for column := x; column < stop; column++ {
									if line[column].continuation {
										continue
									}
									glyph := line[column].text
									if glyph == "" {
										glyph = " "
									}
									glyphArea := Rect{X: bounds.X + 8 + float64(column)*cellWidth*2, Y: textArea.Y, W: cellWidth * 2, H: textArea.H}
									r.Text(glyphArea, glyph, fontSize, weight, foreground, false)
								}
							} else {
								r.Text(textArea, value, fontSize, weight, foreground, false)
							}
						})
					}
					withLineClip(draw)
				}
				r.WithItalic(style.italic, drawText)
				if style.underline || hyperlink != "" || style.strike || style.overline || style.ideogram != 0 {
					withLineClip(func() {
						if style.overline {
							r.Fill(Rect{glyphArea.X, glyphArea.Y + 2, glyphArea.W, 1}, 0, foreground)
						}
						if style.underline || hyperlink != "" {
							underlineInk := foreground
							if style.underlineColor.mode != 0 {
								underlineInk = t.resolveColor(style.underlineColor, palette, false)
							}
							paintTerminalUnderline(r, glyphArea, glyphLineHeight, underlineInk, style.underlineStyle)
						}
						if style.strike {
							r.Fill(Rect{glyphArea.X, glyphArea.Y + glyphLineHeight/2, glyphArea.W, 1}, 0, foreground)
						}
						paintTerminalIdeogram(r, glyphArea, glyphLineHeight, foreground, style.ideogram)
					})
				}
			}
			x = stop
		}
	}
	for _, image := range images {
		y := bounds.Y + 8 + float64(image.row)*lineHeight
		if y+image.height <= bounds.Y || y >= bounds.Y+bounds.H {
			continue
		}
		_ = r.DrawBitmap(Rect{X: bounds.X + 8, Y: y, W: image.width, H: image.height}, image.bitmap, ImageContain, 0)
	}
	if showCursor && cursorY >= start && cursorY < end && terminalCursorBlinkVisible(cursorStyle, cursorBlinkOverride, t.ui.AnimationTime) {
		x := min(cursorX, columns-1)
		y := bounds.Y + 8 + float64(cursorY)*lineHeight
		if cursorPartialLine < 0 {
			y += lineHeight * 0.08
		} else if cursorPartialLine > 0 {
			y += lineHeight * 0.22
		}
		cursorScaleX := 1.0
		if lineFormatAtFrame(lineFormats, lineOffset, cursorY) != terminalLineSingle {
			cursorScaleX = 2
		}
		cursor := Rect{X: bounds.X + 8 + float64(x)*cellWidth*cursorScaleX, Y: y + 3, W: 2, H: lineHeight - 6}
		switch cursorStyle {
		case 1, 2:
			cursor = Rect{X: bounds.X + 8 + float64(x)*cellWidth*cursorScaleX, Y: y + 2, W: cellWidth * cursorScaleX, H: lineHeight - 4}
		case 3, 4:
			cursor = Rect{X: bounds.X + 8 + float64(x)*cellWidth*cursorScaleX, Y: y + lineHeight - 3, W: cellWidth * cursorScaleX, H: 2}
		}
		r.Fill(cursor, 1, palette.Cursor)
	}
}

func paintTerminalOutline(r *Renderer, area Rect, ink color.NRGBA, ellipse bool) {
	if area.W <= 0 || area.H <= 0 {
		return
	}
	if !ellipse {
		r.Fill(Rect{X: area.X, Y: area.Y, W: area.W, H: 1}, 0, ink)
		r.Fill(Rect{X: area.X, Y: area.Y + area.H - 1, W: area.W, H: 1}, 0, ink)
		r.Fill(Rect{X: area.X, Y: area.Y, W: 1, H: area.H}, 0, ink)
		r.Fill(Rect{X: area.X + area.W - 1, Y: area.Y, W: 1, H: area.H}, 0, ink)
		return
	}
	rx, ry := area.W/2, area.H/2
	for y := 0.0; y < area.H; y++ {
		dy := (y + 0.5 - ry) / ry
		if math.Abs(dy) > 1 {
			continue
		}
		xoff := rx * math.Sqrt(1-dy*dy)
		left, right := area.X+rx-xoff, area.X+rx+xoff-1
		r.Fill(Rect{X: left, Y: area.Y + y, W: 1, H: 1}, 0, ink)
		r.Fill(Rect{X: right, Y: area.Y + y, W: 1, H: 1}, 0, ink)
	}
}

func paintTerminalUnderline(r *Renderer, area Rect, lineHeight float64, ink color.NRGBA, style int) {
	switch style {
	case 2:
		r.Fill(Rect{X: area.X, Y: area.Y + lineHeight - 2, W: area.W, H: 1}, 0, ink)
		r.Fill(Rect{X: area.X, Y: area.Y + lineHeight - 4, W: area.W, H: 1}, 0, ink)
	case 3: // Curly underline, approximated as a repeating GPU-drawn wave.
		for at, i := area.X, 0; at < area.X+area.W; at, i = at+2, i+1 {
			y := area.Y + lineHeight - 2
			if i%2 != 0 {
				y--
			}
			r.Fill(Rect{X: at, Y: y, W: min(2.0, area.X+area.W-at), H: 1}, 0, ink)
		}
	case 4: // Dotted underline.
		for at := area.X; at < area.X+area.W; at += 3 {
			r.Fill(Rect{X: at, Y: area.Y + lineHeight - 2, W: min(1.0, area.X+area.W-at), H: 1}, 0, ink)
		}
	case 5: // Dashed underline.
		for at := area.X; at < area.X+area.W; at += 4 {
			r.Fill(Rect{X: at, Y: area.Y + lineHeight - 2, W: min(2.0, area.X+area.W-at), H: 1}, 0, ink)
		}
	default:
		r.Fill(Rect{X: area.X, Y: area.Y + lineHeight - 2, W: area.W, H: 1}, 0, ink)
	}
}

func paintTerminalIdeogram(r *Renderer, area Rect, lineHeight float64, ink color.NRGBA, style int) {
	switch style {
	case 60:
		r.Fill(Rect{X: area.X, Y: area.Y + lineHeight - 2, W: area.W, H: 1}, 0, ink)
	case 61:
		r.Fill(Rect{X: area.X, Y: area.Y + lineHeight - 2, W: area.W, H: 1}, 0, ink)
		r.Fill(Rect{X: area.X, Y: area.Y + lineHeight - 4, W: area.W, H: 1}, 0, ink)
	case 62:
		r.Fill(Rect{X: area.X, Y: area.Y + 2, W: area.W, H: 1}, 0, ink)
	case 63:
		r.Fill(Rect{X: area.X, Y: area.Y + 2, W: area.W, H: 1}, 0, ink)
		r.Fill(Rect{X: area.X, Y: area.Y + 4, W: area.W, H: 1}, 0, ink)
	case 64:
		for at := area.X; at < area.X+area.W; at += 3 {
			r.Fill(Rect{X: at, Y: area.Y + 1, W: min(1.0, area.X+area.W-at), H: 1}, 0, ink)
		}
	}
}

func terminalFrakturText(value string) string {
	var result strings.Builder
	result.Grow(len(value))
	for _, r := range value {
		switch {
		case r >= 'A' && r <= 'Z':
			result.WriteRune(terminalFrakturUpper[r-'A'])
		case r >= 'a' && r <= 'z':
			result.WriteRune(terminalFrakturLower[r-'a'])
		default:
			result.WriteRune(r)
		}
	}
	return result.String()
}

var terminalFrakturUpper = []rune("𝔄𝔅ℭ𝔇𝔈𝔉𝔊ℌℑ𝔍𝔎𝔏𝔐𝔑𝔒𝔓𝔔ℜ𝔖𝔗𝔘𝔙𝔚𝔛𝔜ℨ")
var terminalFrakturLower = []rune("𝔞𝔟𝔠𝔡𝔢𝔣𝔤𝔥𝔦𝔧𝔨𝔩𝔪𝔫𝔬𝔭𝔮𝔯𝔰𝔱𝔲𝔳𝔴𝔵𝔶𝔷")

func (t *Terminal) selectionColumns(row int) (int, int, bool) {
	s := t.selection
	if !s.active {
		return 0, 0, false
	}
	startRow, startCol := s.anchorRow, s.anchorCol
	endRow, endCol := s.activeRow, s.activeCol
	if startRow > endRow || startRow == endRow && startCol > endCol {
		startRow, endRow = endRow, startRow
		startCol, endCol = endCol, startCol
	}
	if row < startRow || row > endRow {
		return 0, 0, false
	}
	from, to := 0, t.columns
	if row == startRow {
		from = startCol
	}
	if row == endRow {
		to = endCol + 1
	}
	return from, to, to > from
}

func (t *Terminal) palette(inherited Theme) TerminalTheme {
	var palette TerminalTheme
	if t.theme != nil {
		palette = *t.theme
	} else {
		palette = terminalTheme(inherited.Background, inherited.Foreground, inherited.Primary)
		if !inherited.Dark {
			palette.ANSI = [16]color.NRGBA{
				RGB(0x282c34), RGB(0xb8323e), RGB(0x267449), RGB(0x8a5b00), RGB(0x315eaa), RGB(0x80519c), RGB(0x26777d), RGB(0x70757e),
				RGB(0x5c616a), RGB(0xd43b48), RGB(0x318454), RGB(0xa36b00), RGB(0x4777c1), RGB(0x9567b1), RGB(0x398d92), RGB(0x252932),
			}
		}
	}
	for index := 0; index < len(palette.ANSI); index++ {
		if t.paletteOverrideSet[index] {
			palette.ANSI[index] = t.paletteOverrides[index]
		}
	}
	if t.dynamicColorOverrideSet[0] {
		palette.Foreground = t.dynamicColorOverrides[0]
	}
	if t.dynamicColorOverrideSet[1] {
		palette.Background = t.dynamicColorOverrides[1]
	}
	if t.dynamicColorOverrideSet[2] {
		palette.Cursor = t.dynamicColorOverrides[2]
	}
	return palette
}

func (t *Terminal) resolveColor(value terminalColor, palette TerminalTheme, background bool) color.NRGBA {
	if value.mode == terminalColorIndexed && int(value.index) < len(t.paletteOverrideSet) && t.paletteOverrideSet[value.index] {
		return t.paletteOverrides[value.index]
	}
	return terminalResolve(value, palette, background)
}

func terminalDisplayPalette(palette TerminalTheme, reverse bool) TerminalTheme {
	if reverse {
		palette.Background, palette.Foreground = palette.Foreground, palette.Background
	}
	return palette
}

type terminalLineFormat uint8

const (
	terminalLineSingle terminalLineFormat = iota
	terminalLineDoubleHeightTop
	terminalLineDoubleHeightBottom
	terminalLineDoubleWidth
)

type terminalCell struct {
	text         string
	hyperlink    string
	style        terminalStyle
	partialLine  int8
	continuation bool
	protected    bool
	syntaxKind   syntax.Kind
}

type terminalGraphicUndo struct {
	valid              bool
	row, start, oldLen int
	cursorX, cursorY   int
	oldCells           []terminalCell
	wrap               bool
	insert             bool
	column             int
	insertWidth        int
	insertRight        int
}

func terminalCellsText(cells []terminalCell) string {
	var text strings.Builder
	for _, cell := range cells {
		if cell.continuation {
			continue
		}
		if cell.text == "" {
			text.WriteByte(' ')
		} else {
			text.WriteString(cell.text)
		}
	}
	return text.String()
}

type terminalStyle struct {
	foreground, background                          terminalColor
	bold, faint, italic, underline, inverse, strike bool
	blink, rapidBlink                               bool
	conceal, overline                               bool
	framed, encircled, superscript, subscript       bool
	fraktur                                         bool
	ideogram                                        int
	underlineColor                                  terminalColor
	underlineStyle                                  int
}

type terminalSGRState struct {
	style terminalStyle
	mask  uint16
}

const (
	terminalSGRBold uint16 = 1 << iota
	terminalSGRFaint
	terminalSGRItalic
	terminalSGRUnderline
	terminalSGRBlink
	terminalSGRInverse
	terminalSGRConceal
	terminalSGRStrike
	terminalSGRForeground
	terminalSGRBackground
	terminalSGRAll = (1 << iota) - 1
)

func (t *Terminal) pushSGR(params ansi.Params) {
	var mask uint16 = terminalSGRAll
	if len(params) != 0 {
		mask = 0
		for i := range params {
			code, _, _ := params.Param(i, 0)
			switch code {
			case 1:
				mask |= terminalSGRBold
			case 2:
				mask |= terminalSGRFaint
			case 3:
				mask |= terminalSGRItalic
			case 4, 21:
				mask |= terminalSGRUnderline
			case 5:
				mask |= terminalSGRBlink
			case 7:
				mask |= terminalSGRInverse
			case 8:
				mask |= terminalSGRConceal
			case 9:
				mask |= terminalSGRStrike
			case 30:
				mask |= terminalSGRForeground
			case 31:
				mask |= terminalSGRBackground
			}
		}
		if mask == 0 {
			return
		}
	}
	const stackLimit = 10
	if len(t.sgrStack) == stackLimit {
		copy(t.sgrStack, t.sgrStack[1:])
		t.sgrStack = t.sgrStack[:stackLimit-1]
	}
	t.sgrStack = append(t.sgrStack, terminalSGRState{style: t.style, mask: mask})
}

func (t *Terminal) popSGR() {
	if len(t.sgrStack) == 0 {
		return
	}
	state := t.sgrStack[len(t.sgrStack)-1]
	t.sgrStack = t.sgrStack[:len(t.sgrStack)-1]
	if state.mask&terminalSGRBold != 0 {
		t.style.bold = state.style.bold
	}
	if state.mask&terminalSGRFaint != 0 {
		t.style.faint = state.style.faint
	}
	if state.mask&terminalSGRItalic != 0 {
		t.style.italic = state.style.italic
	}
	if state.mask&terminalSGRUnderline != 0 {
		t.style.underline, t.style.underlineStyle = state.style.underline, state.style.underlineStyle
	}
	if state.mask&terminalSGRBlink != 0 {
		t.style.blink, t.style.rapidBlink = state.style.blink, state.style.rapidBlink
	}
	if state.mask&terminalSGRInverse != 0 {
		t.style.inverse = state.style.inverse
	}
	if state.mask&terminalSGRConceal != 0 {
		t.style.conceal = state.style.conceal
	}
	if state.mask&terminalSGRStrike != 0 {
		t.style.strike = state.style.strike
	}
	if state.mask&terminalSGRForeground != 0 {
		t.style.foreground = state.style.foreground
	}
	if state.mask&terminalSGRBackground != 0 {
		t.style.background = state.style.background
	}
}

func terminalBlinkVisible(style terminalStyle, elapsed float64) bool {
	if style.rapidBlink {
		return int(math.Floor(elapsed*8))%2 == 0
	}
	if style.blink {
		return int(math.Floor(elapsed*2))%2 == 0
	}
	return true
}

func terminalCursorIsBlinking(style int, override int8) bool {
	if override > 0 {
		return true
	}
	if override < 0 {
		return false
	}
	return style == 1 || style == 3 || style == 5
}

func terminalCursorBlinkVisible(style int, override int8, elapsed float64) bool {
	if !terminalCursorIsBlinking(style, override) {
		return true
	}
	return int(math.Floor(elapsed*2))%2 == 0
}

func (t *Terminal) blinkPending(ui *UI, w *Widget) bool {
	return (t.blinkSlow || t.blinkRapid || t.showCur && terminalCursorIsBlinking(t.cursorStyle, t.cursorBlinkOverride)) && ui.effectOnscreen(w)
}

func (t *Terminal) stepBlink(ui *UI, _ *Widget) bool {
	cursorBlink := t.showCur && terminalCursorIsBlinking(t.cursorStyle, t.cursorBlinkOverride)
	if !t.blinkSlow && !t.blinkRapid && !cursorBlink {
		return false
	}
	slow := int(math.Floor(ui.AnimationTime*2))%2 == 0
	rapid := int(math.Floor(ui.AnimationTime*8))%2 == 0
	if !t.blinkPhaseSet {
		t.blinkSlowPhase, t.blinkRapidPhase, t.blinkPhaseSet = slow, rapid, true
		t.cursorBlinkPhase = slow
		return false
	}
	changed := t.blinkSlow && slow != t.blinkSlowPhase || t.blinkRapid && rapid != t.blinkRapidPhase || cursorBlink && slow != t.cursorBlinkPhase
	t.blinkSlowPhase, t.blinkRapidPhase = slow, rapid
	t.cursorBlinkPhase = slow
	return changed
}

type terminalColor struct {
	mode  uint8
	index uint8
	rgb   color.NRGBA
}

const (
	terminalColorIndexed           uint8 = 1
	terminalRGB                    uint8 = 2
	terminalColorDefaultForeground uint8 = 3
	terminalColorDefaultBackground uint8 = 4
)

func terminalIndexed(index int) terminalColor {
	return terminalColor{mode: terminalColorIndexed, index: uint8(index)}
}

func terminalResolve(value terminalColor, theme TerminalTheme, background bool) color.NRGBA {
	switch value.mode {
	case terminalColorIndexed:
		if value.index < 16 {
			return theme.ANSI[value.index]
		}
		return terminal256(int(value.index))
	case terminalRGB:
		return value.rgb
	case terminalColorDefaultForeground:
		return theme.Foreground
	case terminalColorDefaultBackground:
		return theme.Background
	default:
		if background {
			return theme.Background
		}
		return theme.Foreground
	}
}

func terminalInvert(style *terminalStyle, palette TerminalTheme) {
	if !style.inverse {
		return
	}
	if style.foreground.mode == 0 {
		style.foreground.mode = terminalColorDefaultForeground
	}
	if style.background.mode == 0 {
		style.background.mode = terminalColorDefaultBackground
	}
	style.foreground, style.background = style.background, style.foreground
	// Overlays can intentionally have a transparent terminal background. In
	// that case use a readable dark foreground over the default foreground for
	// reverse-video text instead of making the glyphs themselves transparent.
	if style.foreground.mode == terminalColorDefaultBackground && palette.Background.A == 0 {
		style.foreground = terminalColor{mode: terminalRGB, rgb: color.NRGBA{R: 10, G: 14, B: 22, A: 255}}
		style.background = terminalColor{mode: terminalRGB, rgb: palette.Foreground}
	}
	style.inverse = false
}

func terminal256(index int) color.NRGBA {
	if index < 16 {
		return terminalTheme(color.NRGBA{}, color.NRGBA{}, color.NRGBA{}).ANSI[index]
	}
	if index < 232 {
		v := index - 16
		level := func(n int) uint8 {
			if n == 0 {
				return 0
			}
			return uint8(55 + n*40)
		}
		return color.NRGBA{R: level(v / 36), G: level(v / 6 % 6), B: level(v % 6), A: 255}
	}
	gray := uint8(8 + (index-232)*10)
	return color.NRGBA{R: gray, G: gray, B: gray, A: 255}
}

func clampInt(value, low, high int) int { return min(high, max(low, value)) }
