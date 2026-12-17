package fluidui

import (
	"bufio"
	"encoding/json"
	"image/color"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

type terminalRecordingGPU struct {
	*recordingGPU
	labels    []string
	textAreas []Rect
	fontSizes []float64
	clipRects []Rect
}

func (g *terminalRecordingGPU) Text(area Rect, label string, fontSize float64, _ int, _ color.Color, _ bool, _ float64) {
	g.labels = append(g.labels, label)
	g.textAreas = append(g.textAreas, area)
	g.fontSizes = append(g.fontSizes, fontSize)
}

func (g *terminalRecordingGPU) Clip(bounds Rect, _ float64, draw func()) {
	g.clipRects = append(g.clipRects, bounds)
	draw()
}

func terminalFixedRowText(line []terminalCell, columns int) string {
	var text strings.Builder
	for column := 0; column < columns; column++ {
		if column >= len(line) || line[column].text == "" {
			text.WriteByte(' ')
		} else if !line[column].continuation {
			text.WriteString(line[column].text)
		}
	}
	return text.String()
}

func TestTerminalClaudeMascotGlyphsAndTruecolor(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "claude", Bounds: Rect{W: 640, H: 160}, Columns: 48, Rows: 5})
	if err != nil {
		t.Fatal(err)
	}
	const mascot = "▐▛███▛█"
	if _, err := term.Write([]byte("\x1b[>4m\x1b[38;2;215;119;87m" + mascot + "\x1b[0m")); err != nil {
		t.Fatal(err)
	}
	if got := terminalRowText(term.lines[0]); got != mascot {
		t.Fatalf("mascot text = %q, want %q", got, mascot)
	}
	for column := 0; column < 7; column++ {
		got := term.lines[0][column].style.foreground
		want := terminalColor{mode: terminalRGB, rgb: color.NRGBA{R: 215, G: 119, B: 87, A: 255}}
		if got != want {
			t.Fatalf("mascot color at column %d = %#v, want %#v", column, got, want)
		}
		if term.lines[0][column].style.underline {
			t.Fatalf("modifyOtherKeys sequence incorrectly underlined mascot at column %d", column)
		}
	}
}

func TestTerminalModifyOtherKeysModesAndQuery(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "modify-other-keys", Columns: 24, Rows: 3})
	if err != nil {
		t.Fatal(err)
	}
	var input, responses []string
	term.onInput = func(value string) { input = append(input, value) }
	term.onResponse = func(value string) { responses = append(responses, value) }

	if _, err := term.Write([]byte("\x1b[>4;1m")); err != nil {
		t.Fatal(err)
	}
	if !term.keyInput(KeyTab, Modifiers{Alt: true}) {
		t.Fatal("Alt+Tab was not handled")
	}
	if !term.keyInput(KeyA, Modifiers{Control: true}) {
		t.Fatal("legacy control key was not handled")
	}
	if want := []string{"\x1b[27;3;9~", "\x01"}; !reflect.DeepEqual(input, want) {
		t.Fatalf("modifyOtherKeys level 1 input = %#v, want %#v", input, want)
	}

	if _, err := term.Write([]byte("\x1b[>4;2m")); err != nil {
		t.Fatal(err)
	}
	if !term.keyInput(KeyTab, Modifiers{Shift: true}) || !term.keyInput(KeyC, Modifiers{Control: true}) {
		t.Fatal("modified keys were not handled")
	}
	if want := []string{"\x1b[27;3;9~", "\x01", "\x1b[27;2;9~", "\x1b[27;5;99~"}; !reflect.DeepEqual(input, want) {
		t.Fatalf("modifyOtherKeys level 2 input = %#v, want %#v", input, want)
	}

	if _, err := term.Write([]byte("\x1b[>4;3m")); err != nil {
		t.Fatal(err)
	}
	term.textInput(nil, nil, "x", Modifiers{})
	if want := "\x1b[27;1;120~"; input[len(input)-1] != want {
		t.Fatalf("modifyOtherKeys level 3 input = %q, want %q", input[len(input)-1], want)
	}
	if _, err := term.Write([]byte("\x1b[?4m")); err != nil {
		t.Fatal(err)
	}
	if want := []string{"\x1bP1$r\x1b[>4;3m\x1b\\"}; !reflect.DeepEqual(responses, want) {
		t.Fatalf("XTQMODKEYS response = %#v, want %#v", responses, want)
	}

	if _, err := term.Write([]byte("\x1b[>4n")); err != nil {
		t.Fatal(err)
	}
	term.textInput(nil, nil, "y", Modifiers{})
	if want := "y"; input[len(input)-1] != want {
		t.Fatalf("disabled modifyOtherKeys input = %q, want %q", input[len(input)-1], want)
	}
	if _, err := term.Write([]byte("\x1b[?4m")); err != nil {
		t.Fatal(err)
	}
	if want := "\x1bP1$r\x1b[>4n\x1b\\"; responses[len(responses)-1] != want {
		t.Fatalf("disabled XTQMODKEYS response = %q, want %q", responses[len(responses)-1], want)
	}
}

func TestTerminalColonSeparatedTruecolor(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "colon-color", Bounds: Rect{W: 640, H: 160}, Columns: 48, Rows: 5})
	if err != nil {
		t.Fatal(err)
	}
	_, err = term.Write([]byte("\x1b[38:2::215:119:87;48:2::10:20:30mA"))
	if err != nil {
		t.Fatal(err)
	}
	cell := term.lines[0][0]
	if want := (terminalColor{mode: terminalRGB, rgb: color.NRGBA{R: 215, G: 119, B: 87, A: 255}}); cell.style.foreground != want {
		t.Errorf("colon truecolor foreground = %#v, want %#v", cell.style.foreground, want)
	}
	if want := (terminalColor{mode: terminalRGB, rgb: color.NRGBA{R: 10, G: 20, B: 30, A: 255}}); cell.style.background != want {
		t.Errorf("colon truecolor background = %#v, want %#v", cell.style.background, want)
	}
}

func TestTerminalColonTruecolorWithoutColorSpaceSlot(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "colon-color-compact", Bounds: Rect{W: 640, H: 160}, Columns: 48, Rows: 5})
	if err != nil {
		t.Fatal(err)
	}
	_, err = term.Write([]byte("\x1b[38:2:215:119:87;1mA"))
	if err != nil {
		t.Fatal(err)
	}
	cell := term.lines[0][0]
	if want := (terminalColor{mode: terminalRGB, rgb: color.NRGBA{R: 215, G: 119, B: 87, A: 255}}); cell.style.foreground != want {
		t.Errorf("compact colon truecolor foreground = %#v, want %#v", cell.style.foreground, want)
	}
	if !cell.style.bold {
		t.Error("SGR after colon truecolor was consumed as a colour component")
	}
}

func TestTerminalColonUnderlineStyleAndColor(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "underline-sgr", Columns: 24, Rows: 3})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("\x1b[4:2;58:2::215:119:87mA\x1b[59;24mB")); err != nil {
		t.Fatal(err)
	}
	first, second := term.lines[0][0].style, term.lines[0][1].style
	if !first.underline || first.underlineStyle != 2 {
		t.Fatalf("double underline style = %+v", first)
	}
	if want := (terminalColor{mode: terminalRGB, rgb: color.NRGBA{R: 215, G: 119, B: 87, A: 255}}); first.underlineColor != want {
		t.Fatalf("underline color = %#v, want %#v", first.underlineColor, want)
	}
	if second.underline || second.underlineStyle != 0 || second.underlineColor.mode != 0 {
		t.Fatalf("underline reset left style active: %+v", second)
	}
}

func TestTerminalSGRIntensityVisibilityAndOverlineResets(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "sgr-resets", Columns: 24, Rows: 2})
	if err != nil {
		t.Fatal(err)
	}
	sequence := "\x1b[1;2mA\x1b[22mB" +
		"\x1b[7mC\x1b[27mD" +
		"\x1b[8mE\x1b[28mF" +
		"\x1b[9mG\x1b[29mH" +
		"\x1b[53mI\x1b[55mJ"
	if _, err := term.Write([]byte(sequence)); err != nil {
		t.Fatal(err)
	}
	styles := make([]terminalStyle, 10)
	for i := range styles {
		styles[i] = term.lines[0][i].style
	}
	if !styles[0].bold || !styles[0].faint || styles[1].bold || styles[1].faint {
		t.Fatalf("SGR 22 intensity reset: before=%+v after=%+v", styles[0], styles[1])
	}
	if !styles[2].inverse || styles[3].inverse {
		t.Fatalf("SGR 27 inverse reset: before=%+v after=%+v", styles[2], styles[3])
	}
	if !styles[4].conceal || styles[5].conceal {
		t.Fatalf("SGR 28 conceal reset: before=%+v after=%+v", styles[4], styles[5])
	}
	if !styles[6].strike || styles[7].strike {
		t.Fatalf("SGR 29 strike reset: before=%+v after=%+v", styles[6], styles[7])
	}
	if !styles[8].overline || styles[9].overline {
		t.Fatalf("SGR 55 overline reset: before=%+v after=%+v", styles[8], styles[9])
	}
}

func TestTerminalSGRBrightForegroundAndBackgroundPalette(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "sgr-bright-palette", Columns: 20, Rows: 2})
	if err != nil {
		t.Fatal(err)
	}
	for index := 0; index < 8; index++ {
		foreground := 90 + index
		background := 100 + index
		if _, err := term.Write([]byte("\x1b[" + strconv.Itoa(foreground) + "mF" + "\x1b[" + strconv.Itoa(background) + "mB")); err != nil {
			t.Fatal(err)
		}
		foregroundCell := term.lines[0][index*2]
		backgroundCell := term.lines[0][index*2+1]
		if got, want := foregroundCell.style.foreground, terminalIndexed(index+8); got != want {
			t.Errorf("SGR %d foreground = %#v, want %#v", foreground, got, want)
		}
		if got, want := backgroundCell.style.background, terminalIndexed(index+8); got != want {
			t.Errorf("SGR %d background = %#v, want %#v", background, got, want)
		}
	}
}

func TestTerminalSGRDefaultColorsEmptyResetAndDoubleUnderline(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "sgr-defaults", Columns: 24, Rows: 2})
	if err != nil {
		t.Fatal(err)
	}
	sequence := "\x1b[38;5;196;48;5;22mA" +
		"\x1b[39mB" +
		"\x1b[49mC" +
		"\x1b[1;3;4mD" +
		"\x1b[21mE" +
		"\x1b[mF"
	if _, err := term.Write([]byte(sequence)); err != nil {
		t.Fatal(err)
	}
	cells := term.lines[0]
	if got, want := cells[0].style.foreground, terminalIndexed(196); got != want {
		t.Fatalf("initial foreground = %#v, want %#v", got, want)
	}
	if got, want := cells[0].style.background, terminalIndexed(22); got != want {
		t.Fatalf("initial background = %#v, want %#v", got, want)
	}
	if got := cells[1].style; got.foreground.mode != 0 || got.background != terminalIndexed(22) {
		t.Fatalf("SGR 39 reset style = %+v, want default foreground and retained background", got)
	}
	if got := cells[2].style; got.foreground.mode != 0 || got.background.mode != 0 {
		t.Fatalf("SGR 49 reset style = %+v, want default foreground and background", got)
	}
	if got := cells[3].style; !got.bold || !got.italic || !got.underline || got.underlineStyle != 1 {
		t.Fatalf("SGR 4 style = %+v, want bold, italic and single underline", got)
	}
	if got := cells[4].style; !got.bold || !got.italic || !got.underline || got.underlineStyle != 2 {
		t.Fatalf("SGR 21 style = %+v, want preserved bold/italic and double underline", got)
	}
	if got := cells[5].style; got != (terminalStyle{}) {
		t.Fatalf("empty SGR reset = %+v, want default rendition", got)
	}
}

func TestTerminalFramedAndScriptSGRAttributes(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "extended-sgr", Columns: 24, Rows: 3})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("\x1b[51mA\x1b[52mB\x1b[54mC\x1b[73mD\x1b[74mE\x1b[75mF")); err != nil {
		t.Fatal(err)
	}
	styles := []terminalStyle{term.lines[0][0].style, term.lines[0][1].style, term.lines[0][2].style, term.lines[0][3].style, term.lines[0][4].style, term.lines[0][5].style}
	if !styles[0].framed || styles[0].encircled || styles[1].framed || !styles[1].encircled || styles[2].framed || styles[2].encircled {
		t.Fatalf("frame/encircle rendition states = %#v", styles[:3])
	}
	if !styles[3].superscript || styles[3].subscript || styles[4].superscript || !styles[4].subscript || styles[5].superscript || styles[5].subscript {
		t.Fatalf("script rendition states = %#v", styles[3:])
	}
}

func TestTerminalXTPushPopSGRFullAndSelectedAttributes(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "sgr-stack", Columns: 24, Rows: 3})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("\x1b[1;3;31mA\x1b[#p\x1b[0mB\x1b[#qC\x1b[1;4;31mD\x1b[1#{\x1b[0mE\x1b[#}F")); err != nil {
		t.Fatal(err)
	}
	if !term.lines[0][0].style.bold || !term.lines[0][0].style.italic || term.lines[0][0].style.foreground != terminalIndexed(1) {
		t.Fatalf("initial rendition was not applied: %+v", term.lines[0][0].style)
	}
	if term.lines[0][1].style != (terminalStyle{}) {
		t.Fatalf("reset rendition was not applied: %+v", term.lines[0][1].style)
	}
	if got := term.lines[0][2].style; !got.bold || !got.italic || got.foreground != terminalIndexed(1) {
		t.Fatalf("full XTPUSHSGR/XTPOPSGR round trip = %+v", got)
	}
	if got := term.lines[0][5].style; !got.bold || got.underline || got.foreground.mode != 0 {
		t.Fatalf("selected XTPUSHSGR attributes restored unrelated rendition: %+v", got)
	}
}

func TestTerminalXTPushPopSGRSelectedColorsAndDoubleUnderline(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "sgr-stack-selected", Columns: 12, Rows: 2})
	if err != nil {
		t.Fatal(err)
	}
	sequence := "\x1b[1;31;42;21mA" +
		"\x1b[30;31;21#p" + // Save foreground, background and underline only.
		"\x1b[0mB" +
		"\x1b[#qC"
	if _, err := term.Write([]byte(sequence)); err != nil {
		t.Fatal(err)
	}
	if got := term.lines[0][1].style; got != (terminalStyle{}) {
		t.Fatalf("reset rendition before selected pop = %+v, want default", got)
	}
	got := term.lines[0][2].style
	if got.foreground != terminalIndexed(1) || got.background != terminalIndexed(2) || !got.underline || got.underlineStyle != 2 {
		t.Fatalf("selected XTPUSHSGR rendition = %+v, want foreground, background and double underline", got)
	}
	if got.bold || got.italic || got.inverse {
		t.Fatalf("selected XTPUSHSGR restored attributes outside its mask: %+v", got)
	}
}

func TestTerminalBlinkSGRAndUpdatePhases(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "blink-sgr", Columns: 24, Rows: 3})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("\x1b[5mA\x1b[6mB\x1b[25mC")); err != nil {
		t.Fatal(err)
	}
	if style := term.lines[0][0].style; !style.blink || style.rapidBlink {
		t.Fatalf("SGR 5 style = %+v", style)
	}
	if style := term.lines[0][1].style; style.blink || !style.rapidBlink {
		t.Fatalf("SGR 6 style = %+v", style)
	}
	if style := term.lines[0][2].style; style.blink || style.rapidBlink {
		t.Fatalf("SGR 25 did not reset blink: %+v", style)
	}

	if !terminalBlinkVisible(terminalStyle{blink: true}, 0) || terminalBlinkVisible(terminalStyle{blink: true}, .5) {
		t.Fatal("slow blink should switch off every half second")
	}
	if !terminalBlinkVisible(terminalStyle{rapidBlink: true}, 0) || terminalBlinkVisible(terminalStyle{rapidBlink: true}, .125) {
		t.Fatal("rapid blink should switch off every 125 milliseconds")
	}

	term.blinkSlow = true
	ui.AnimationTime = 0
	if term.stepBlink(ui, term.root) {
		t.Fatal("first update should establish the blink phase without requesting a repaint")
	}
	ui.AnimationTime = 499 * time.Millisecond.Seconds()
	if term.stepBlink(ui, term.root) {
		t.Fatal("slow blink should not repaint before its phase changes")
	}
	ui.AnimationTime = 500 * time.Millisecond.Seconds()
	if !term.stepBlink(ui, term.root) {
		t.Fatal("slow blink phase change should request a repaint")
	}
}

func TestTerminalIdeogramSGRAttributes(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "ideogram-sgr", Columns: 12, Rows: 2})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("\x1b[60mA\x1b[61mB\x1b[62mC\x1b[63mD\x1b[64mE\x1b[65mF")); err != nil {
		t.Fatal(err)
	}
	for i, want := range []int{60, 61, 62, 63, 64, 0} {
		if got := term.lines[0][i].style.ideogram; got != want {
			t.Fatalf("SGR ideogram rendition at cell %d = %d, want %d", i, got, want)
		}
	}
	if got := terminalStyleSGR(terminalStyle{ideogram: 63}); got != "63m" {
		t.Fatalf("DECRQSS ideogram rendition = %q, want 63m", got)
	}
}

func TestTerminalFrakturSGRRendering(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "fraktur-sgr", Columns: 12, Rows: 2})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("\x1b[3;20mAza\x1b[23mB")); err != nil {
		t.Fatal(err)
	}
	if style := term.lines[0][0].style; !style.italic || !style.fraktur {
		t.Fatalf("SGR 20 did not preserve the active italic style: %+v", style)
	}
	if style := term.lines[0][3].style; style.italic || style.fraktur {
		t.Fatalf("SGR 23 did not clear italic and fraktur: %+v", style)
	}
	if got, want := terminalFrakturText("Abc XYZ 123"), "𝔄𝔟𝔠 𝔛𝔜ℨ 123"; got != want {
		t.Fatalf("Fraktur presentation = %q, want %q", got, want)
	}
	if got := terminalStyleSGR(terminalStyle{fraktur: true}); got != "20m" {
		t.Fatalf("DECRQSS Fraktur rendition = %q, want 20m", got)
	}
}

func TestTerminalCombiningMarkAttachesToWideGlyph(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "combining-wide", Columns: 12, Rows: 3})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("界\u0301X")); err != nil {
		t.Fatal(err)
	}
	if got, want := term.lines[0][0].text, "界\u0301"; got != want {
		t.Fatalf("combined wide glyph = %q, want %q", got, want)
	}
	if term.lines[0][1].text != "" || !term.lines[0][1].continuation || term.lines[0][2].text != "X" {
		t.Fatalf("wide glyph continuation/cursor state = %#v", term.lines[0][:3])
	}
}

func TestTerminalEraseAndOverwriteKeepWideCellsPaired(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "wide-erase", Columns: 6, Rows: 3})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("界A\x1b[1;2HB")); err != nil {
		t.Fatal(err)
	}
	if term.lines[0][0].text != "" || term.lines[0][1].text != "B" || term.lines[0][1].continuation || term.lines[0][2].text != "A" {
		t.Fatalf("overwriting wide glyph left a split cell: %#v", term.lines[0][:3])
	}
	if _, err := term.Write([]byte("\x1b[1;3H界\x1b[1;4H\x1b[X")); err != nil {
		t.Fatal(err)
	}
	if term.lines[0][2].text != "" || term.lines[0][3].text != "" || term.lines[0][3].continuation {
		t.Fatalf("ECH left a split wide glyph: %#v", term.lines[0][2:4])
	}
	if _, err := term.Write([]byte("\x1b[1;2H界")); err != nil {
		t.Fatal(err)
	}
	if err := term.Resize(2, 3); err != nil {
		t.Fatal(err)
	}
	if term.lines[0][1].text != "" || term.lines[0][1].continuation {
		t.Fatalf("resize left an orphaned wide glyph: %#v", term.lines[0])
	}
}

func TestTerminalEraseDisplayThreeKeepsRowStateAligned(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{
		ID: "erase-scrollback", Bounds: Rect{W: 96, H: 32}, Columns: 12, Rows: 3, Scrollback: 20,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 96, H: 32}); err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("0\r\n1\r\n2\r\n3\r\n4\r\n5\r\n6\r\n7")); err != nil {
		t.Fatal(err)
	}
	if err := term.SetFollowOutput(false); err != nil {
		t.Fatal(err)
	}
	if err := ui.ScrollTo(term.Root().ID, 0, term.lineH); err != nil {
		t.Fatal(err)
	}
	if term.root.ScrollY <= 0 {
		t.Fatal("test setup did not scroll into history")
	}
	term.saveDECCursor()
	term.images = []terminalImage{{row: 0}, {row: 4}, {row: 5}, {row: 7}}
	term.selection = terminalSelection{anchorRow: 5, activeRow: 7, selecting: true, active: true}

	if _, err := term.Write([]byte("\x1b[3J")); err != nil {
		t.Fatal(err)
	}
	if len(term.lines) != 3 || term.screenTop() != 0 || term.cursorY != 2 || term.savedY != 2 {
		t.Fatalf("ED 3 did not leave only the visible screen: lines=%d top=%d cursor=%d saved=%d", len(term.lines), term.screenTop(), term.cursorY, term.savedY)
	}
	if term.savedCursor == nil || term.savedCursor.y != 2 {
		t.Fatalf("ED 3 left saved DECSC cursor at row %v, want 2", term.savedCursor)
	}
	for row, want := range []string{"5", "6", "7"} {
		if got := terminalRowText(term.lines[row]); got != want {
			t.Fatalf("ED 3 changed visible row %d: got %q, want %q", row, got, want)
		}
	}
	if len(term.images) != 2 || term.images[0].row != 0 || term.images[1].row != 2 {
		t.Fatalf("ED 3 image rows = %#v, want surviving rows 0 and 2", term.images)
	}
	if !term.selection.active || term.selection.anchorRow != 0 || term.selection.activeRow != 2 {
		t.Fatalf("ED 3 selection rows = %+v, want surviving rows 0..2", term.selection)
	}
	if term.trimmed != 5 {
		t.Fatalf("ED 3 dropped %d rows from history, want 5", term.trimmed)
	}
	if term.root.ScrollY != 0 {
		t.Fatalf("ED 3 left scroll offset at %g after dropping all history, want 0", term.root.ScrollY)
	}
}

func TestTerminalPendingWrapClearsBeforeVerticalMovementAndErase(t *testing.T) {
	for _, test := range []struct {
		name, prefix string
		wantRows     []string
	}{
		{name: "cursor up", prefix: "\x1b[2;4Hx\x1b[1A", wantRows: []string{"   Z", "   x", "    "}},
		{name: "cursor down", prefix: "\x1b[4Gx\x1b[1B", wantRows: []string{"   x", "   Z", "    "}},
		{name: "insert character", prefix: "\x1b[4Gx\x1b[@", wantRows: []string{"   Z", "    ", "    "}},
		{name: "delete character", prefix: "\x1b[4Gx\x1b[P", wantRows: []string{"   Z", "    ", "    "}},
		{name: "erase character", prefix: "\x1b[4Gx\x1b[X", wantRows: []string{"   Z", "    ", "    "}},
		{name: "erase line", prefix: "\x1b[4Gx\x1b[K", wantRows: []string{"   Z", "    ", "    "}},
		{name: "erase display", prefix: "\x1b[4Gx\x1b[J", wantRows: []string{"   Z", "    ", "    "}},
	} {
		t.Run(test.name, func(t *testing.T) {
			ui := NewUI()
			term, err := ui.AddTerminal(TerminalOptions{ID: "pending-wrap", Columns: 4, Rows: 3})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := term.Write([]byte(test.prefix + "Z")); err != nil {
				t.Fatal(err)
			}
			for row, want := range test.wantRows {
				if got := terminalFixedRowText(term.lines[row], term.columns); got != want {
					t.Errorf("row %d = %q, want %q", row, got, want)
				}
			}
		})
	}
}

func TestTerminalLineFeedAndIndexClearPendingWrapAtRightEdge(t *testing.T) {
	for _, tc := range []struct {
		name string
		move string
	}{
		{name: "LF", move: "\n"},
		{name: "IND", move: "\x1bD"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ui := NewUI()
			term, err := ui.AddTerminal(TerminalOptions{ID: "index-pending-wrap", Columns: 3, Rows: 2})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := term.Write([]byte("ABC")); err != nil {
				t.Fatal(err)
			}
			if !term.wrap || term.cursorX != 3 {
				t.Fatalf("setup did not create pending wrap: x=%d wrap=%t", term.cursorX, term.wrap)
			}
			if _, err := term.Write([]byte(tc.move)); err != nil {
				t.Fatal(err)
			}
			if term.cursorX != 2 || term.cursorY != 1 || term.wrap {
				t.Fatalf("index from pending wrap = cursor %d,%d wrap=%t, want 2,1,false", term.cursorX, term.cursorY, term.wrap)
			}
		})
	}

	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "auto-wrap-after-pending", Columns: 3, Rows: 2})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("ABCD")); err != nil {
		t.Fatal(err)
	}
	if got := terminalFixedRowText(term.lines[1], term.columns); got != "D  " {
		t.Fatalf("automatic wrap after right-edge print = %q, want %q", got, "D  ")
	}
}

func TestTerminalEraseCharacterIgnoresLeftRightMargins(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "ech-margins", Columns: 8, Rows: 2})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("ABCDEFGH\x1b[?69h\x1b[3;5s\x1b[1;5H\x1b[3X")); err != nil {
		t.Fatal(err)
	}
	if got, want := terminalFixedRowText(term.lines[0], term.columns), "ABCD   H"; got != want {
		t.Fatalf("ECH with left/right margins = %q, want %q", got, want)
	}
}

func TestTerminalEraseUsesCurrentBackgroundColor(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "bce", Columns: 8, Rows: 2})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("\x1b[44mtext\x1b[1;3H\x1b[2K")); err != nil {
		t.Fatal(err)
	}
	if len(term.lines[0]) != term.columns {
		t.Fatalf("BCE erase row length = %d, want %d cells", len(term.lines[0]), term.columns)
	}
	for column, cell := range term.lines[0] {
		if cell.text != "" || cell.style.background != terminalIndexed(4) {
			t.Fatalf("erased cell %d = %#v, want blank with blue background", column, cell)
		}
	}
}

func TestTerminalCellWidthMatchesBundledGoMonoAdvance(t *testing.T) {
	if got, want := TerminalCellWidth(14), 8.4; got != want {
		t.Fatalf("14px terminal cell width = %v, want %v", got, want)
	}
}

func TestTerminalClaudeAbsoluteCursorKeepsWordSpacing(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "claude-spacing", Bounds: Rect{W: 640, H: 160}, Columns: 48, Rows: 5})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("\x1b[1;1HAccessing\x1b[11Gworkspace:")); err != nil {
		t.Fatal(err)
	}
	if term.lines[0][9].text != "" || term.lines[0][10].text != "w" {
		t.Fatalf("cursor positioning lost separator cell: cells[9:11] = %#v", term.lines[0][9:11])
	}
	if got, want := terminalCellsText(term.lines[0]), "Accessing workspace:"; got != want {
		t.Fatalf("painted cursor-positioned text = %q, want %q", got, want)
	}
	clipboard := &terminalSyntaxClipboard{}
	ui.Clipboard = clipboard
	term.selection = terminalSelection{anchorRow: 0, anchorCol: 0, activeRow: 0, activeCol: 19, active: true}
	if !term.CopySelection() {
		t.Fatal("copying positioned text failed")
	}
	if got, want := clipboard.text, "Accessing workspace:"; got != want {
		t.Fatalf("copied positioned text = %q, want %q", got, want)
	}
}

func TestTerminalScrollingMarginsAndClaudeQueries(t *testing.T) {
	var responses []string
	ui := NewUI()
	theme := TerminalDarkTheme()
	term, err := ui.AddTerminal(TerminalOptions{
		ID: "claude-protocol", Bounds: Rect{W: 640, H: 160}, Columns: 48, Rows: 5,
		OnResponse: func(value string) { responses = append(responses, value) }, Theme: &theme,
	})
	if err != nil {
		t.Fatal(err)
	}
	_, _ = term.Write([]byte("\x1b[?1049h"))
	for row, value := range []string{"top", "one", "two", "three", "bottom"} {
		term.lines[row] = []terminalCell{{text: string(value[0])}}
	}
	_, _ = term.Write([]byte("\x1b[2;4r\x1b[4;1H\n"))
	gotRows := make([]string, len(term.lines))
	for i := range term.lines {
		gotRows[i] = terminalRowText(term.lines[i])
	}
	wantRows := []string{"t", "t", "t", "", "b"}
	if !reflect.DeepEqual(gotRows, wantRows) {
		t.Fatalf("scroll-region rows = %#v, want %#v", gotRows, wantRows)
	}

	_, _ = term.Write([]byte("\x1b[c\x1b[5n\x1b[6n\x1b[?u\x1b]11;?\a"))
	for _, want := range []string{"\x1b[?1;0c", "\x1b[0n", "\x1b[4;1R", "\x1b[?0u", "\x1b]11;rgb:1010/1414/1c1c\x1b\\"} {
		found := false
		for _, got := range responses {
			if got == want {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("terminal response list %#v does not contain %q", responses, want)
		}
	}
}

func TestTerminalDSRPositionIsRelativeToOriginAndMargins(t *testing.T) {
	var responses []string
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{
		ID: "dsr-origin-margins", Columns: 10, Rows: 5,
		OnResponse: func(value string) { responses = append(responses, value) },
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("\x1b[?69h\x1b[3;6s\x1b[2;4r\x1b[?6h\x1b[2;3H\x1b[6n\x1b[?6n")); err != nil {
		t.Fatal(err)
	}
	if want := []string{"\x1b[2;3R", "\x1b[?2;3R"}; !reflect.DeepEqual(responses, want) {
		t.Fatalf("origin-relative DSR responses = %#v, want %#v", responses, want)
	}
}

func TestTerminalBracketedPasteMode(t *testing.T) {
	var sent []string
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{
		ID: "claude-paste", Bounds: Rect{W: 640, H: 160}, Columns: 48, Rows: 5,
		OnInput: func(value string) { sent = append(sent, value) },
	})
	if err != nil {
		t.Fatal(err)
	}
	_, _ = term.Write([]byte("\x1b[?2004h"))
	if err := term.SendPaste("first\nsecond"); err != nil {
		t.Fatal(err)
	}
	if got, want := sent, []string{"\x1b[200~first\nsecond\x1b[201~"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("bracketed paste = %#v, want %#v", got, want)
	}
}

func TestTerminalArrowKeysSendXtermAndApplicationSequences(t *testing.T) {
	var sent []string
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{
		ID: "arrow-input", Bounds: Rect{W: 640, H: 160}, Columns: 48, Rows: 5,
		OnInput: func(value string) { sent = append(sent, value) },
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 640, H: 160}); err != nil {
		t.Fatal(err)
	}
	if !ui.FocusWidget(term.Root().ID) {
		t.Fatal("could not focus terminal")
	}
	for _, key := range []Key{KeyUp, KeyDown} {
		if err := ui.KeyDownWithModifiers(key, Modifiers{}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := term.Write([]byte("\x1b[?1h")); err != nil {
		t.Fatal(err)
	}
	for _, key := range []Key{KeyUp, KeyDown} {
		if err := ui.KeyDownWithModifiers(key, Modifiers{}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := term.Write([]byte("\x1b[?1049h\x1b[?1049l")); err != nil {
		t.Fatal(err)
	}
	if err := ui.KeyDownWithModifiers(KeyUp, Modifiers{}); err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("\x1b[?1l")); err != nil {
		t.Fatal(err)
	}
	if err := ui.KeyDownWithModifiers(KeyDown, Modifiers{}); err != nil {
		t.Fatal(err)
	}
	want := []string{"\x1b[A", "\x1b[B", "\x1bOA", "\x1bOB", "\x1bOA", "\x1b[B"}
	if !reflect.DeepEqual(sent, want) {
		t.Fatalf("arrow input sequences = %#v, want %#v", sent, want)
	}
}

func TestTerminalArrowKeysReachApplicationWithoutScrollingViewport(t *testing.T) {
	var sent []string
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{
		ID: "arrow-input-keeps-viewport", Bounds: Rect{W: 320, H: 100}, Columns: 32, Rows: 20, Scrollback: 40,
		OnInput: func(value string) { sent = append(sent, value) },
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 320, H: 100}); err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("one\r\ntwo\r\nthree\r\nfour\r\nfive\r\nsix\r\nseven\r\neight\r\nnine\r\nten")); err != nil {
		t.Fatal(err)
	}
	if err := ui.ScrollTo(term.Root().ID, 0, 36); err != nil {
		t.Fatal(err)
	}
	if !ui.FocusWidget(term.Root().ID) {
		t.Fatal("could not focus terminal")
	}
	viewportOffset := term.Root().ScrollY
	for _, key := range []Key{KeyUp, KeyDown, KeyUp, KeyDown} {
		if err := ui.KeyDownWithModifiers(key, Modifiers{}); err != nil {
			t.Fatal(err)
		}
		if term.Root().ScrollY != viewportOffset {
			t.Fatalf("%q moved the terminal viewport from %.1f to %.1f", key, viewportOffset, term.Root().ScrollY)
		}
	}
	if want := []string{"\x1b[A", "\x1b[B", "\x1b[A", "\x1b[B"}; !reflect.DeepEqual(sent, want) {
		t.Fatalf("navigation input = %#v, want %#v", sent, want)
	}
}

func TestTerminalModifiedArrowKeysUseXtermCSIParameters(t *testing.T) {
	var sent []string
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{
		ID: "modified-arrows", Bounds: Rect{W: 320, H: 100}, Columns: 32, Rows: 5,
		OnInput: func(value string) { sent = append(sent, value) },
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 320, H: 100}); err != nil {
		t.Fatal(err)
	}
	if !ui.FocusWidget(term.Root().ID) {
		t.Fatal("could not focus terminal")
	}
	for _, input := range []struct {
		key       Key
		modifiers Modifiers
	}{
		{KeyUp, Modifiers{}},
		{KeyDown, Modifiers{Control: true}},
		{KeyRight, Modifiers{Alt: true}},
		{KeyLeft, Modifiers{Meta: true}},
	} {
		if err := ui.KeyDownWithModifiers(input.key, input.modifiers); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := term.Write([]byte("\x1b[?1h")); err != nil {
		t.Fatal(err)
	}
	for _, input := range []struct {
		key       Key
		modifiers Modifiers
	}{
		{KeyUp, Modifiers{}},
		{KeyDown, Modifiers{Shift: true}},
		{KeyLeft, Modifiers{Alt: true}},
		{KeyRight, Modifiers{Control: true, Meta: true}},
	} {
		if err := ui.KeyDownWithModifiers(input.key, input.modifiers); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := term.Write([]byte("\x1b G")); err != nil {
		t.Fatal(err)
	}
	if err := ui.KeyDownWithModifiers(KeyDown, Modifiers{Control: true}); err != nil {
		t.Fatal(err)
	}
	want := []string{
		"\x1b[A", "\x1b[1;5B", "\x1b[1;3C", "\x1b[1;9D",
		"\x1bOA", "\x1b[1;2B", "\x1b[1;3D", "\x1b[1;13C",
		"\x9b1;5B",
	}
	if !reflect.DeepEqual(sent, want) {
		t.Fatalf("modified arrow sequences = %#v, want %#v", sent, want)
	}
}

func TestTerminalFunctionAndInsertKeysSendXtermSequences(t *testing.T) {
	var sent []string
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{
		ID: "function-key-input", Bounds: Rect{W: 640, H: 160}, Columns: 48, Rows: 5,
		OnInput: func(value string) { sent = append(sent, value) },
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 640, H: 160}); err != nil {
		t.Fatal(err)
	}
	if !ui.FocusWidget(term.Root().ID) {
		t.Fatal("could not focus terminal")
	}
	for _, key := range []Key{
		KeyF1, KeyF2, KeyF3, KeyF4, KeyF5, KeyF6, KeyF7, KeyF8,
		KeyF9, KeyF10, KeyF11, KeyF12, KeyInsert, KeyDelete,
	} {
		if err := ui.KeyDownWithModifiers(key, Modifiers{}); err != nil {
			t.Fatal(err)
		}
	}
	for _, input := range []struct {
		key       Key
		modifiers Modifiers
	}{
		{KeyF1, Modifiers{Shift: true}},
		{KeyF5, Modifiers{Control: true}},
		{KeyInsert, Modifiers{Alt: true}},
		{KeyDelete, Modifiers{Shift: true}},
	} {
		if err := ui.KeyDownWithModifiers(input.key, input.modifiers); err != nil {
			t.Fatal(err)
		}
	}
	want := []string{
		"\x1bOP", "\x1bOQ", "\x1bOR", "\x1bOS",
		"\x1b[15~", "\x1b[17~", "\x1b[18~", "\x1b[19~",
		"\x1b[20~", "\x1b[21~", "\x1b[23~", "\x1b[24~",
		"\x1b[2~", "\x1b[3~",
		"\x1b[1;2P", "\x1b[15;5~", "\x1b[2;3~", "\x1b[3;2~",
	}
	if !reflect.DeepEqual(sent, want) {
		t.Fatalf("function/edit key sequences = %#v, want %#v", sent, want)
	}
}

func TestTerminalLineFeedBackspaceAndReverseVideoModes(t *testing.T) {
	var sent, responses []string
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{
		ID: "ansi-modes", Columns: 8, Rows: 3,
		OnInput:    func(value string) { sent = append(sent, value) },
		OnResponse: func(value string) { responses = append(responses, value) },
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 640, H: 180}); err != nil {
		t.Fatal(err)
	}
	if !ui.FocusWidget(term.Root().ID) {
		t.Fatal("could not focus terminal")
	}
	if _, err := term.Write([]byte("abc\x1b[20h\nX")); err != nil {
		t.Fatal(err)
	}
	if got := term.lines[1][0].text; got != "X" {
		t.Fatalf("LNM line-feed column = %q, want X at column zero", got)
	}
	if _, err := term.Write([]byte("\x1b[?67h")); err != nil {
		t.Fatal(err)
	}
	if err := ui.KeyDownWithModifiers(KeyBackspace, Modifiers{}); err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("\x1b[?67l")); err != nil {
		t.Fatal(err)
	}
	if err := ui.KeyDownWithModifiers(KeyBackspace, Modifiers{}); err != nil {
		t.Fatal(err)
	}
	if want := []string{"\b", "\x7f"}; !reflect.DeepEqual(sent, want) {
		t.Fatalf("DECBKM backspace sequences = %#v, want %#v", sent, want)
	}
	if _, err := term.Write([]byte("\x1b[?5h\x1b[?5$p\x1b[?5l\x1b[?5$p")); err != nil {
		t.Fatal(err)
	}
	if want := []string{"\x1b[?5;1$y", "\x1b[?5;2$y"}; !reflect.DeepEqual(responses, want) {
		t.Fatalf("DECSCNM mode reports = %#v, want %#v", responses, want)
	}
	palette := term.palette(Theme{Dark: true})
	displayed := terminalDisplayPalette(palette, true)
	if displayed.Background != palette.Foreground || displayed.Foreground != palette.Background {
		t.Fatalf("DECSCNM displayed palette = %#v, want foreground/background swapped", displayed)
	}
	if _, err := term.Write([]byte("abcd\x1b[2;1H\x1b[?45h\b")); err != nil {
		t.Fatal(err)
	}
	if term.cursorX != 7 || term.cursorY != 0 {
		t.Fatalf("reverse-wrap Backspace cursor = (%d,%d), want (7,0)", term.cursorX, term.cursorY)
	}
}

func TestTerminalLineFeedModeDoesNotChangeIndexOperations(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "line-feed-index", Columns: 10, Rows: 4})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("\x1b M\x1b[?69h\x1b[3;6s\x1b[2;3r\x1b[20h\x1b[2;5H\x1bD")); err != nil {
		t.Fatal(err)
	}
	if term.cursorY != 2 || term.cursorX != 4 {
		t.Fatalf("IND under LNM changed column: cursor=%d,%d, want 4,2", term.cursorX, term.cursorY)
	}
	if _, err := term.Write([]byte("\x1b[2;5H\n")); err != nil {
		t.Fatal(err)
	}
	if term.cursorY != 2 || term.cursorX != 2 {
		t.Fatalf("LF under LNM did not perform CR: cursor=%d,%d, want 2,2", term.cursorX, term.cursorY)
	}
	if _, err := term.Write([]byte("\x1b[2;5H\x84")); err != nil {
		t.Fatal(err)
	}
	if term.cursorY != 2 || term.cursorX != 4 {
		t.Fatalf("C1 IND under LNM changed column: cursor=%d,%d, want 4,2", term.cursorX, term.cursorY)
	}
	if _, err := term.Write([]byte("\x1b[2;5H\x85")); err != nil {
		t.Fatal(err)
	}
	if term.cursorY != 2 || term.cursorX != 2 {
		t.Fatalf("C1 NEL under LNM did not perform CR: cursor=%d,%d, want 2,2", term.cursorX, term.cursorY)
	}
}

func TestTerminalSynchronizedOutputKeepsDisplayedFrameUntilReset(t *testing.T) {
	var responses []string
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{
		ID: "synchronized-output", Bounds: Rect{W: 240, H: 100}, Columns: 24, Rows: 4,
		OnResponse: func(response string) { responses = append(responses, response) },
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("stable")); err != nil {
		t.Fatal(err)
	}
	gpu := &terminalRecordingGPU{recordingGPU: &recordingGPU{width: 240, height: 100, scale: 1, opacity: 1}}
	renderer, err := newGPURenderer(240, 100, 1, NeutralDark(), gpu)
	if err != nil {
		t.Fatal(err)
	}
	defer renderer.Close()
	term.paint(renderer, Rect{W: 240, H: 100})
	if _, err := term.Write([]byte("\x1b[?2026hframe\x1b[?2026$p")); err != nil {
		t.Fatal(err)
	}
	if !term.synchronizedOutput || term.syncFrame == nil {
		t.Fatal("DEC private mode 2026 did not retain the last rendered frame")
	}
	if got, want := terminalFixedRowText(term.syncFrame.lines[0], term.columns), "stable                  "; got != want {
		t.Fatalf("synchronized snapshot = %q, want %q", got, want)
	}
	if got, want := terminalFixedRowText(term.lines[0], term.columns), "stableframe             "; got != want {
		t.Fatalf("active synchronized buffer = %q, want %q", got, want)
	}
	gpu.labels = nil
	term.paint(renderer, Rect{W: 240, H: 100})
	if !reflect.DeepEqual(gpu.labels, []string{"stable"}) {
		t.Fatalf("synchronised frame drew %q, want the previous stable contents", gpu.labels)
	}
	if want := []string{"\x1b[?2026;1$y"}; !reflect.DeepEqual(responses, want) {
		t.Fatalf("synchronized-output mode query = %#v, want %#v", responses, want)
	}
	if _, err := term.Write([]byte("\x1b[?2026l")); err != nil {
		t.Fatal(err)
	}
	if term.synchronizedOutput || term.syncFrame != nil {
		t.Fatal("DEC private mode 2026l did not reveal the completed frame")
	}
	gpu.labels = nil
	term.paint(renderer, Rect{W: 240, H: 100})
	if !reflect.DeepEqual(gpu.labels, []string{"stableframe"}) {
		t.Fatalf("completed synchronised frame drew %q, want the new contents", gpu.labels)
	}
}

func TestTerminalApplicationKeypadSequences(t *testing.T) {
	var sent, responses []string
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{
		ID: "application-keypad", Columns: 8, Rows: 2,
		OnInput:    func(value string) { sent = append(sent, value) },
		OnResponse: func(value string) { responses = append(responses, value) },
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 320, H: 100}); err != nil {
		t.Fatal(err)
	}
	if !ui.FocusWidget(term.Root().ID) {
		t.Fatal("could not focus terminal")
	}
	if err := ui.KeyDownWithModifiers(KeyNumpadEnter, Modifiers{}); err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("\x1b=\x1b[?66$p")); err != nil {
		t.Fatal(err)
	}
	for _, key := range []Key{
		KeyNumpad0, KeyNumpad1, KeyNumpad2, KeyNumpad3, KeyNumpad4,
		KeyNumpad5, KeyNumpad6, KeyNumpad7, KeyNumpad8, KeyNumpad9,
		KeyNumpadDecimal, KeyNumpadDivide, KeyNumpadMultiply, KeyNumpadSubtract,
		KeyNumpadAdd, KeyNumpadEqual, KeyNumpadEnter,
	} {
		if err := ui.KeyDownWithModifiers(key, Modifiers{}); err != nil {
			t.Fatal(err)
		}
	}
	if err := ui.KeyDownWithModifiers(KeyNumpad1, Modifiers{Shift: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("\x1b>")); err != nil {
		t.Fatal(err)
	}
	if err := ui.KeyDownWithModifiers(KeyNumpadEnter, Modifiers{}); err != nil {
		t.Fatal(err)
	}
	want := []string{
		"\r", "\x1bOp", "\x1bOq", "\x1bOr", "\x1bOs", "\x1bOt", "\x1bOu", "\x1bOv", "\x1bOw", "\x1bOx", "\x1bOy",
		"\x1bOn", "\x1bOo", "\x1bOj", "\x1bOm", "\x1bOk", "\x1bOX", "\x1bOM", "\x1b[1;2q", "\r",
	}
	if !reflect.DeepEqual(sent, want) {
		t.Fatalf("application keypad sequences = %#v, want %#v", sent, want)
	}
	if want := []string{"\x1b[?66;1$y"}; !reflect.DeepEqual(responses, want) {
		t.Fatalf("DECNKM mode report = %#v, want %#v", responses, want)
	}
}

func TestTerminalS7C1TAndS8C1TControlKeyboardAndResponses(t *testing.T) {
	var input, response []string
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{
		ID: "c1-controls", Columns: 20, Rows: 3,
		OnInput:    func(value string) { input = append(input, value) },
		OnResponse: func(value string) { response = append(response, value) },
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 320, H: 100}); err != nil {
		t.Fatal(err)
	}
	if !ui.FocusWidget(term.Root().ID) {
		t.Fatal("could not focus terminal")
	}
	if _, err := term.Write([]byte("\x1b G\x1b[?1h\x1b[?2004h\x1b[5n")); err != nil {
		t.Fatal(err)
	}
	if err := ui.KeyDownWithModifiers(KeyUp, Modifiers{}); err != nil {
		t.Fatal(err)
	}
	if err := term.SendPaste("p"); err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("\x1b F")); err != nil {
		t.Fatal(err)
	}
	if err := ui.KeyDownWithModifiers(KeyUp, Modifiers{}); err != nil {
		t.Fatal(err)
	}
	wantInput := []string{"\x8fA", "\x9b200~p\x9b201~", "\x1bOA"}
	if !reflect.DeepEqual(input, wantInput) {
		t.Fatalf("S8C1T/S7C1T keyboard sequences = %#v, want %#v", input, wantInput)
	}
	if want := []string{"\x9b0n"}; !reflect.DeepEqual(response, want) {
		t.Fatalf("S8C1T DSR response = %#v, want %#v", response, want)
	}
}

func TestTerminalDECSCLSelectsControlEncoding(t *testing.T) {
	var responses []string
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{
		ID: "decscl-controls", Columns: 24, Rows: 5,
		OnResponse: func(response string) { responses = append(responses, response) },
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, sequence := range []string{
		"\x1b[62;0\"p\x1b[5n",
		"\x1b[63;1\"p\x1b[5n",
		"\x1b[61;2\"p\x1b[5n",
		"\x1b[62;2\"p\x1b[5n",
	} {
		if _, err := term.Write([]byte(sequence)); err != nil {
			t.Fatal(err)
		}
	}
	want := []string{"\x9b0n", "\x1b[0n", "\x1b[0n", "\x9b0n"}
	if !reflect.DeepEqual(responses, want) {
		t.Fatalf("DECSCL control responses = %#v, want %#v", responses, want)
	}
}

func TestTerminalANSIConformanceLevelEscapeSequences(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "ansi-conformance", Columns: 24, Rows: 5})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("visible\x1b G\x1b L")); err != nil {
		t.Fatal(err)
	}
	if term.conformanceLevel != 61 || term.eightBitControls {
		t.Fatalf("ESC SP L state: level=%d eightBit=%t, want level 61 and 7-bit controls", term.conformanceLevel, term.eightBitControls)
	}
	if _, err := term.Write([]byte("\x1b M")); err != nil {
		t.Fatal(err)
	}
	if term.conformanceLevel != 62 || term.eightBitControls {
		t.Fatalf("ESC SP M state: level=%d eightBit=%t, want level 62 and retain 7-bit controls", term.conformanceLevel, term.eightBitControls)
	}
	if _, err := term.Write([]byte("\x1b G\x1b N")); err != nil {
		t.Fatal(err)
	}
	if term.conformanceLevel != 63 || !term.eightBitControls {
		t.Fatalf("ESC SP N state: level=%d eightBit=%t, want level 63 and retain 8-bit controls", term.conformanceLevel, term.eightBitControls)
	}
	if got := terminalRowText(term.lines[0]); got != "visible" {
		t.Fatalf("conformance selection changed screen contents: %q", got)
	}
	if _, err := term.Write([]byte("\x1b L\x1b*0\x1bNq\x1bnq")); err != nil {
		t.Fatal(err)
	}
	if got := terminalRowText(term.lines[0]); got != "visibleqq" || term.activeGL != 0 || term.singleShift != -1 {
		t.Fatalf("level 1 accepted G2/G3 shifts: text=%q GL=%d single=%d", got, term.activeGL, term.singleShift)
	}
	if _, err := term.Write([]byte("\x1b N\x1bNq")); err != nil {
		t.Fatal(err)
	}
	if got := terminalRowText(term.lines[0]); got != "visibleqq─" {
		t.Fatalf("level 3 did not enable SS2: %q", got)
	}
}

func TestTerminalISO2022SelectsSingleByteAndUTF8Repertoires(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "iso2022-repertoire", Columns: 40, Rows: 2})
	if err != nil {
		t.Fatal(err)
	}
	output := []byte("UTF-8: \xc3\xa9 | \x1b%@Latin-1: caf\xe9 | \x1b%GUTF-8: \xc3\xb1")
	for _, chunkSize := range []int{1, 2, 3, len(output)} {
		chunkedUI := NewUI()
		chunked, err := chunkedUI.AddTerminal(TerminalOptions{ID: "iso2022-chunked", Columns: 40, Rows: 2})
		if err != nil {
			t.Fatal(err)
		}
		for offset := 0; offset < len(output); offset += chunkSize {
			end := min(len(output), offset+chunkSize)
			if _, err := chunked.Write(output[offset:end]); err != nil {
				t.Fatalf("write %d-byte chunks: %v", chunkSize, err)
			}
		}
		got := strings.TrimRight(terminalFixedRowText(chunked.lines[0], chunked.columns), " ")
		want := "UTF-8: é | Latin-1: café | UTF-8: ñ"
		if got != want {
			t.Fatalf("%d-byte chunks rendered %q, want %q", chunkSize, got, want)
		}
	}
	if _, err := term.Write(output); err != nil {
		t.Fatal(err)
	}
	if !term.utf8Mode {
		t.Fatal("UTF-8 designation did not restore UTF-8 mode")
	}
	if got, want := strings.TrimRight(terminalFixedRowText(term.lines[0], term.columns), " "), "UTF-8: é | Latin-1: café | UTF-8: ñ"; got != want {
		t.Fatalf("rendered %q, want %q", got, want)
	}
	if _, err := term.Write([]byte("\x1b%@\x1bcUTF-8 after RIS: \xc3\xa9")); err != nil {
		t.Fatal(err)
	}
	if !term.utf8Mode {
		t.Fatal("RIS did not restore the terminal's default UTF-8 encoding")
	}
	if got, want := strings.TrimRight(terminalFixedRowText(term.lines[0], term.columns), " "), "UTF-8 after RIS: é"; got != want {
		t.Fatalf("RIS rendered %q, want %q", got, want)
	}
}

func TestTerminalDECRQSSReportsSupportedAndUnsupportedState(t *testing.T) {
	var responses []string
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{
		ID: "decrqss", Columns: 24, Rows: 5,
		OnResponse: func(response string) { responses = append(responses, response) },
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, sequence := range []string{
		"\x1bP$q\"p\x1b\\",
		"\x1b[62;0\"p\x1bP$q\"p\x1b\\",
		"\x1b F\x1bP$q\"p\x1b\\",
		"\x1b[1\"q\x1bP$q\"q\x1b\\",
		"\x1b[?69h\x1b[3;20s\x1bP$qs\x1b\\",
		"\x1bP$qt\x1b\\",
		"\x1bP$q$|\x1b\\",
		"\x1bP$q?unsupported\x1b\\",
	} {
		if _, err := term.Write([]byte(sequence)); err != nil {
			t.Fatal(err)
		}
	}
	want := []string{
		"\x1bP1$r61;1\"p\x1b\\",
		"\x901$r62;2\"p\x9c",
		"\x1bP1$r62;1\"p\x1b\\",
		"\x1bP1$r1\"q\x1b\\",
		"\x1bP1$r3;20s\x1b\\",
		"\x1bP1$r5t\x1b\\",
		"\x1bP1$r24$|\x1b\\",
		"\x1bP0$r\x1b\\",
	}
	if !reflect.DeepEqual(responses, want) {
		t.Fatalf("DECRQSS responses = %#v, want %#v", responses, want)
	}
}

func TestTerminalXTGetTcapReportsCurrentKeyAndColorCapabilities(t *testing.T) {
	var responses []string
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{
		ID: "xtgettcap", Columns: 80, Rows: 24,
		OnResponse: func(response string) { responses = append(responses, response) },
	})
	if err != nil {
		t.Fatal(err)
	}
	query := "\x1bP+q6B63757531;6B63756431;6B63756631;6B63756231;6B686F6D65;6B656E64;436F;524742;544E\x1b\\"
	if _, err := term.Write([]byte(query)); err != nil {
		t.Fatal(err)
	}
	want := []string{"\x1bP1+r6B63757531=1b5b41;6B63756431=1b5b42;6B63756631=1b5b43;6B63756231=1b5b44;6B686F6D65=1b5b48;6B656E64=1b5b46;436F=323536;524742=382f382f38;544E=787465726d2d323536636f6c6f72\x1b\\"}
	if !reflect.DeepEqual(responses, want) {
		t.Fatalf("XTGETTCAP replies = %#v, want %#v", responses, want)
	}

	responses = nil
	if _, err := term.Write([]byte("\x1b[?1h\x1bP+q6B63757531;6B6273\x1b\\")); err != nil {
		t.Fatal(err)
	}
	appCursorWant := []string{"\x1bP1+r6B63757531=1b4f41;6B6273=7f\x1b\\"} // DECCKM and DECBKM change reported key sequences.
	if !reflect.DeepEqual(responses, appCursorWant) {
		t.Fatalf("XTGETTCAP application-cursor replies = %#v, want %#v", responses, appCursorWant)
	}

	responses = nil
	if _, err := term.Write([]byte("\x1b[?67h\x1bP+q6B6273\x1b\\")); err != nil {
		t.Fatal(err)
	}
	if want := []string{"\x1bP1+r6B6273=08\x1b\\"}; !reflect.DeepEqual(responses, want) {
		t.Fatalf("XTGETTCAP backarrow-mode reply = %#v, want %#v", responses, want)
	}
}

func TestTerminalXTGetTcapReportsUnknownOrMalformedNames(t *testing.T) {
	var responses []string
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{
		ID: "xtgettcap-unknown", Columns: 80, Rows: 24,
		OnResponse: func(response string) { responses = append(responses, response) },
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, query := range []string{
		"\x1bP+q6e6f73756368\x1b\\", // Unknown capability.
		"\x1bP+qGG\x1b\\",           // Invalid hexadecimal name.
	} {
		responses = nil
		if _, err := term.Write([]byte(query)); err != nil {
			t.Fatal(err)
		}
		if want := []string{"\x1bP0+r\x1b\\"}; !reflect.DeepEqual(responses, want) {
			t.Errorf("XTGETTCAP query %q replies = %#v, want %#v", query, responses, want)
		}
	}
}

func TestTerminalDECSCLSoftResetsModesWithoutClearingScreen(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "decscl-reset", Columns: 24, Rows: 5})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("keep\x1b[?1h\x1b[?7l\x1b[4h\x1b[62;1\"p")); err != nil {
		t.Fatal(err)
	}
	if got := terminalRowText(term.lines[0]); got != "keep" {
		t.Fatalf("DECSCL cleared screen text: %q", got)
	}
	if term.appCursor || !term.autoWrap || term.insertMode || term.conformanceLevel != 62 {
		t.Fatalf("DECSCL reset state: appCursor=%t autoWrap=%t insertMode=%t level=%d",
			term.appCursor, term.autoWrap, term.insertMode, term.conformanceLevel)
	}
}

func TestTerminalANSIRepeatAndRelativeCursorMovement(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "ansi-repeat", Columns: 12, Rows: 4})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("A\x1b[3b\x1b[2aZ\x1b[2e\x1b[1GQ")); err != nil {
		t.Fatal(err)
	}
	if got, want := terminalFixedRowText(term.lines[0], term.columns), "AAAA  Z     "; got != want {
		t.Fatalf("REP/HPR row = %q, want %q", got, want)
	}
	if got, want := terminalFixedRowText(term.lines[2], term.columns), "Q           "; got != want {
		t.Fatalf("VPR row = %q, want %q", got, want)
	}
	if term.cursorY != 2 || term.cursorX != 1 {
		t.Fatalf("cursor after REP/HPR/VPR = (%d,%d), want (1,2)", term.cursorX, term.cursorY)
	}
}

func TestTerminalBoundsHugeCSIParameters(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "ansi-huge-csi-parameters", Columns: 12, Rows: 4})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("\x1b[2;3r\x1b[?6h\x1b[2;1H\x1b[2111111111111111111A")); err != nil {
		t.Fatal(err)
	}
	if term.cursorY != 1 {
		t.Fatalf("large CUU count escaped the origin-mode top margin: row=%d, want 1", term.cursorY)
	}
	if _, err := term.Write([]byte("\x1b[2111111111111111111B")); err != nil {
		t.Fatal(err)
	}
	if term.cursorY != 2 {
		t.Fatalf("large CUD count escaped the origin-mode bottom margin: row=%d, want 2", term.cursorY)
	}
	if _, err := term.Write([]byte("\x1b[?6l\x1b[r\x1b[1;1H")); err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("\x1b[2111111111111111111I")); err != nil {
		t.Fatal(err)
	}
	if term.cursorX != term.columns-1 {
		t.Fatalf("large CHT count stopped at column %d, want right edge %d", term.cursorX, term.columns-1)
	}
	if _, err := term.Write([]byte("\x1b[2111111111111111111Z")); err != nil {
		t.Fatal(err)
	}
	if term.cursorX != 0 {
		t.Fatalf("large CBT count stopped at column %d, want left edge 0", term.cursorX)
	}

	if _, err := term.Write([]byte("\x1b[?7lA R\x1b[2111111111111111111b")); err != nil {
		t.Fatal(err)
	}
	if got := terminalFixedRowText(term.lines[0], term.columns); got != "A RRRRRRRRRR" {
		t.Fatalf("large REP count = %q, want a bounded repeat across the row", got)
	}
	if term.cursorX < 0 || term.cursorX >= term.columns {
		t.Fatalf("large CSI parameters left cursor out of bounds: %d", term.cursorX)
	}
}

func TestTerminalCharacterEditingRespectsVerticalScrollingMargins(t *testing.T) {
	for _, test := range []struct {
		name, edit string
		row        int
		want       string
	}{
		{name: "ICH above margins", edit: "\x1b[2@", row: 1, want: "abcdefghij"},
		{name: "DCH above margins", edit: "\x1b[2P", row: 1, want: "abcdefghij"},
		{name: "ICH below margins", edit: "\x1b[2@", row: 5, want: "abcdefghij"},
		{name: "DCH below margins", edit: "\x1b[2P", row: 5, want: "abcdefghij"},
		{name: "ICH inside margins", edit: "\x1b[2@", row: 3, want: "ab  cdefgh"},
		{name: "DCH inside margins", edit: "\x1b[2P", row: 3, want: "abefghij  "},
	} {
		t.Run(test.name, func(t *testing.T) {
			ui := NewUI()
			term, err := ui.AddTerminal(TerminalOptions{ID: "character-edit-margins", Columns: 10, Rows: 5})
			if err != nil {
				t.Fatal(err)
			}
			for row := 1; row <= 5; row++ {
				sequence := "\x1b[?7l\x1b[" + strconv.Itoa(row) + ";1Habcdefghij"
				if _, err := term.Write([]byte(sequence)); err != nil {
					t.Fatal(err)
				}
			}
			sequence := "\x1b[2;4r\x1b[" + strconv.Itoa(test.row) + ";3H" + test.edit
			if _, err := term.Write([]byte(sequence)); err != nil {
				t.Fatal(err)
			}
			if got := terminalFixedRowText(term.lines[test.row-1], term.columns); got != test.want {
				t.Fatalf("edited row %d = %q, want %q", test.row, got, test.want)
			}
		})
	}
}

func TestTerminalANSIBackwardCursorPositioningHonorsMargins(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "ansi-backward-cursor", Columns: 12, Rows: 6})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("\x1b[?69h\x1b[3;10s\x1b[2;5r\x1b[?6h\x1b[3;8H\x1b[2j\x1b[1k")); err != nil {
		t.Fatal(err)
	}
	if term.cursorX != 7 || term.cursorY != 2 {
		t.Fatalf("HPB/VPB cursor = (%d,%d), want (7,2)", term.cursorX, term.cursorY)
	}
	if _, err := term.Write([]byte("\x1b[99j\x1b[99k")); err != nil {
		t.Fatal(err)
	}
	if term.cursorX != 2 || term.cursorY != 1 {
		t.Fatalf("HPB/VPB crossed active margins: cursor = (%d,%d), want left/top margin (2,1)", term.cursorX, term.cursorY)
	}
}

func TestTerminalIgnoresUnknownPrivateCSISequences(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "ansi-private-cursor", Columns: 12, Rows: 6})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("keep\x1b[4;5H\x1b[?2A\x1b[>3B\x1b[2$C\x1b[2!D\x1b[>2K")); err != nil {
		t.Fatal(err)
	}
	if term.cursorX != 4 || term.cursorY != 3 {
		t.Fatalf("unknown private cursor controls moved cursor to (%d,%d), want (4,3)", term.cursorX, term.cursorY)
	}
	if got := terminalFixedRowText(term.lines[0], term.columns); !strings.HasPrefix(got, "keep") {
		t.Fatalf("unknown private erase control changed existing text: %q", got)
	}
	if _, err := term.Write([]byte("\x1b[#1mX")); err != nil {
		t.Fatal(err)
	}
	if term.lines[3][4].style.bold {
		t.Fatal("unknown private rendition control changed SGR state")
	}
	if _, err := term.Write([]byte("\x1b[1A")); err != nil {
		t.Fatal(err)
	}
	if term.cursorX != 6 || term.cursorY != 2 {
		t.Fatalf("standard CUU was not applied after ignored private controls: cursor=(%d,%d)", term.cursorX, term.cursorY)
	}
}

func TestTerminalCANAndSUBCancelIncompleteSequences(t *testing.T) {
	for _, cancel := range []struct {
		name string
		byte byte
	}{
		{name: "CAN", byte: 0x18},
		{name: "SUB", byte: 0x1a},
	} {
		t.Run(cancel.name, func(t *testing.T) {
			ui := NewUI()
			term, err := ui.AddTerminal(TerminalOptions{ID: "ansi-cancel-" + cancel.name, Columns: 32, Rows: 3})
			if err != nil {
				t.Fatal(err)
			}

			// Cancellation can arrive in a later PTY read. It must discard the
			// incomplete CSI without swallowing the plain text that follows it.
			if _, err := term.Write([]byte("before\x1b[31")); err != nil {
				t.Fatal(err)
			}
			if _, err := term.Write([]byte{cancel.byte}); err != nil {
				t.Fatal(err)
			}
			if _, err := term.Write([]byte(" after")); err != nil {
				t.Fatal(err)
			}
			if got, want := strings.TrimRight(terminalFixedRowText(term.lines[0], term.columns), " "), "before after"; got != want {
				t.Fatalf("text after canceled CSI = %q, want %q", got, want)
			}
			if term.style.foreground != (terminalColor{}) {
				t.Fatalf("cancelled CSI changed rendition: %#v", term.style.foreground)
			}

			// OSC/DCS strings are terminated by CAN/SUB as well. Their payload
			// must not consume following terminal output.
			if _, err := term.Write([]byte("\x1b]0;unfinished")); err != nil {
				t.Fatal(err)
			}
			if _, err := term.Write([]byte{cancel.byte}); err != nil {
				t.Fatal(err)
			}
			if _, err := term.Write([]byte(" visible")); err != nil {
				t.Fatal(err)
			}
			if got, want := strings.TrimRight(terminalFixedRowText(term.lines[0], term.columns), " "), "before after visible"; got != want {
				t.Fatalf("text after canceled control string = %q, want %q", got, want)
			}
		})
	}
}

func TestTerminalXTermScrollDownMatchesDECSequence(t *testing.T) {
	for _, test := range []struct{ name, sequence string }{
		{name: "XTerm", sequence: "\x1b[1^"},
		{name: "DEC", sequence: "\x1b[1T"},
	} {
		t.Run(test.name, func(t *testing.T) {
			ui := NewUI()
			term, err := ui.AddTerminal(TerminalOptions{ID: "scroll-down", Columns: 12, Rows: 4})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := term.Write([]byte("1\r\n2\r\n3\r\n4" + test.sequence)); err != nil {
				t.Fatal(err)
			}
			for row, want := range []string{"            ", "1           ", "2           ", "3           "} {
				if got := terminalFixedRowText(term.lines[row], term.columns); got != want {
					t.Fatalf("row %d after %q = %q, want %q", row, test.sequence, got, want)
				}
			}
		})
	}
}

func TestTerminalKittyKeyboardControlsDoNotRestoreCursor(t *testing.T) {
	var responses []string
	var input []string
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{
		ID: "kitty-keyboard", Columns: 24, Rows: 5,
		OnResponse: func(response string) { responses = append(responses, response) },
		OnInput:    func(value string) { input = append(input, value) },
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("\x1b7\x1b[?1h\x1b[3;5H\x1b[>1u\x1b[=4;2u\x1b[?u")); err != nil {
		t.Fatal(err)
	}
	if term.cursorX != 4 || term.cursorY != 2 {
		t.Fatalf("Kitty keyboard setup moved cursor to (%d,%d), want (4,2)", term.cursorX, term.cursorY)
	}
	if term.kittyKeyboardFlags != kittyKeyboardDisambiguate|kittyKeyboardReportAlternateKeys {
		t.Fatalf("Kitty flags after push and add = %d, want 5", term.kittyKeyboardFlags)
	}
	if want := []string{"\x1b[?5u"}; !reflect.DeepEqual(responses, want) {
		t.Fatalf("Kitty keyboard query response = %#v, want %#v", responses, want)
	}
	if !term.keyInput(KeyUp, Modifiers{}) || !reflect.DeepEqual(input, []string{"\x1b[A"}) {
		t.Fatalf("Kitty-mode Up key = %#v, want CSI A instead of application-keypad SS3", input)
	}
	if !term.keyInput(KeyC, Modifiers{Control: true}) || !reflect.DeepEqual(input, []string{"\x1b[A", "\x1b[99;5u"}) {
		t.Fatalf("Kitty-mode Ctrl+C = %#v, want CSI 99;5u", input)
	}
	for _, key := range []Key{KeyEscape, KeyEnter, KeyBackspace} {
		if !term.keyInput(key, Modifiers{}) {
			t.Fatalf("Kitty-mode %s key was not handled", key)
		}
	}
	if !term.keyInput(KeyTab, Modifiers{Shift: true}) {
		t.Fatal("Kitty-mode Shift+Tab key was not handled")
	}
	wantInput := []string{"\x1b[A", "\x1b[99;5u", "\x1b[27u", "\x1b[13u", "\x1b[127u", "\x1b[9;2u"}
	if !reflect.DeepEqual(input, wantInput) {
		t.Fatalf("Kitty-mode functional keys = %#v, want %#v", input, wantInput)
	}
	if _, err := term.Write([]byte("\x1b[<u")); err != nil {
		t.Fatal(err)
	}
	if term.kittyKeyboardFlags != 0 || len(term.kittyKeyboardStack) != 0 {
		t.Fatalf("Kitty keyboard pop left flags=%d stack=%v, want cleared", term.kittyKeyboardFlags, term.kittyKeyboardStack)
	}
	if term.cursorX != 4 || term.cursorY != 2 {
		t.Fatalf("Kitty keyboard pop moved cursor to (%d,%d), want (4,2)", term.cursorX, term.cursorY)
	}
	if _, err := term.Write([]byte("\x1b[u")); err != nil {
		t.Fatal(err)
	}
	if term.cursorX != 0 || term.cursorY != 0 {
		t.Fatalf("unprefixed CSI u did not restore cursor: got (%d,%d), want (0,0)", term.cursorX, term.cursorY)
	}
}

func TestTerminalKittyKeyboardTextReporting(t *testing.T) {
	var input []string
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{
		ID: "kitty-keyboard-text", Columns: 24, Rows: 5,
		OnInput: func(value string) { input = append(input, value) },
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("\x1b[=24u")); err != nil {
		t.Fatal(err)
	}
	term.textInput(nil, nil, "a🙂", Modifiers{})
	want := []string{"\x1b[97;1;97u", "\x1b[128578;1;128578u"}
	if !reflect.DeepEqual(input, want) {
		t.Fatalf("Kitty text reporting = %#v, want %#v", input, want)
	}
}

func TestTerminalKittyKeyboardStacksArePerScreen(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "kitty-keyboard-screens", Columns: 24, Rows: 5})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("\x1b[=1u\x1b[?1049h")); err != nil {
		t.Fatal(err)
	}
	if term.kittyKeyboardFlags != 0 {
		t.Fatalf("alternate screen inherited main keyboard flags %d, want 0", term.kittyKeyboardFlags)
	}
	if _, err := term.Write([]byte("\x1b[>2u\x1b[?1049l")); err != nil {
		t.Fatal(err)
	}
	if term.kittyKeyboardFlags != 1 {
		t.Fatalf("return to main screen restored flags %d, want 1", term.kittyKeyboardFlags)
	}
	if _, err := term.Write([]byte("\x1b[?1049h")); err != nil {
		t.Fatal(err)
	}
	if term.kittyKeyboardFlags != 2 {
		t.Fatalf("re-entering alternate screen restored flags %d, want 2", term.kittyKeyboardFlags)
	}
}

func TestTerminalLeftRightMarginsAndHorizontalScroll(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "ansi-left-right-margins", Columns: 8, Rows: 3})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("12345678\r\nabcdefgh\r\nABCDEFGH\x1b[?69h\x1b[3;6s\x1b[1;3H\x1b[2 @")); err != nil {
		t.Fatal(err)
	}
	if got, want := terminalFixedRowText(term.lines[0], term.columns), "1256  78"; got != want {
		t.Fatalf("scroll-left with margins = %q, want %q", got, want)
	}
	if got, want := terminalFixedRowText(term.lines[1], term.columns), "abef  gh"; got != want {
		t.Fatalf("scroll-left did not affect all screen rows: row = %q, want %q", got, want)
	}
	if _, err := term.Write([]byte("\x1b[1 A")); err != nil {
		t.Fatal(err)
	}
	if got, want := terminalFixedRowText(term.lines[0], term.columns), "12 56 78"; got != want {
		t.Fatalf("scroll-right with margins = %q, want %q", got, want)
	}
	if !term.leftRightMarginMode || term.marginLeft != 2 || term.marginRight != 5 {
		t.Fatalf("left/right margins = enabled:%t [%d,%d], want enabled:[2,5]", term.leftRightMarginMode, term.marginLeft, term.marginRight)
	}
}

func TestTerminalHorizontalScrollRespectsVerticalMargins(t *testing.T) {
	for _, test := range []struct {
		name, address, sequence string
		want                    []string
	}{
		{
			name: "scroll left above region is ignored", address: "\x1b[1;1H", sequence: "\x1b[1 @",
			want: []string{"11111111", "22222222", "33333333", "44444444", "55555555"},
		},
		{
			name: "scroll right below region is ignored", address: "\x1b[5;1H", sequence: "\x1b[1 A",
			want: []string{"11111111", "22222222", "33333333", "44444444", "55555555"},
		},
		{
			name: "scroll left inside region", address: "\x1b[3;1H", sequence: "\x1b[1 @",
			want: []string{"11111111", "2222222 ", "3333333 ", "4444444 ", "55555555"},
		},
		{
			name: "scroll right inside horizontal margins", address: "\x1b[?69h\x1b[3;6s\x1b[3;3H", sequence: "\x1b[1 A",
			want: []string{"11111111", "22 22222", "33 33333", "44 44444", "55555555"},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			ui := NewUI()
			term, err := ui.AddTerminal(TerminalOptions{ID: "horizontal-scroll-margins", Columns: 8, Rows: 5})
			if err != nil {
				t.Fatal(err)
			}
			for row := 1; row <= 5; row++ {
				sequence := "\x1b[?7l\x1b[" + strconv.Itoa(row) + ";1H" + strings.Repeat(strconv.Itoa(row), 8)
				if _, err := term.Write([]byte(sequence)); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := term.Write([]byte("\x1b[2;4r" + test.address + test.sequence)); err != nil {
				t.Fatal(err)
			}
			for row, want := range test.want {
				if got := terminalFixedRowText(term.lines[row], term.columns); got != want {
					t.Errorf("row %d = %q, want %q", row+1, got, want)
				}
			}
		})
	}
}

func TestTerminalDECSLRMInvalidAndResetParameters(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "decslrm-parameters", Columns: 10, Rows: 4})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("\x1b[?69h\x1b[3;8s\x1b[3;5H")); err != nil {
		t.Fatal(err)
	}
	if term.marginLeft != 2 || term.marginRight != 7 {
		t.Fatalf("DECSLRM margins = %d..%d, want 2..7", term.marginLeft, term.marginRight)
	}
	if _, err := term.Write([]byte("\x1b[8;8s")); err != nil {
		t.Fatal(err)
	}
	if term.marginLeft != 2 || term.marginRight != 7 || term.cursorX != 4 || term.cursorY != 2 {
		t.Fatalf("invalid DECSLRM changed state: margins=%d..%d cursor=%d,%d",
			term.marginLeft, term.marginRight, term.cursorX, term.cursorY)
	}
	if _, err := term.Write([]byte("\x1b[s")); err != nil {
		t.Fatal(err)
	}
	if term.marginLeft != 0 || term.marginRight != 9 || term.cursorX != 0 || term.cursorY != 0 {
		t.Fatalf("empty DECSLRM did not reset margins and home cursor: margins=%d..%d cursor=%d,%d",
			term.marginLeft, term.marginRight, term.cursorX, term.cursorY)
	}
	if _, err := term.Write([]byte("\x1b[4;9s\x1b[0;0s")); err != nil {
		t.Fatal(err)
	}
	if term.marginLeft != 0 || term.marginRight != 9 {
		t.Fatalf("zero DECSLRM parameters did not reset full-screen margins: %d..%d", term.marginLeft, term.marginRight)
	}
}

func TestTerminalAbsoluteHorizontalAddressingAndCarriageReturnMargins(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "horizontal-addressing-margins", Columns: 12, Rows: 3})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("abcdefghij\x1b[?69h\x1b[2;5s\x1b[1;1H")); err != nil {
		t.Fatal(err)
	}
	if term.cursorX != 0 {
		t.Fatalf("CUP without origin mode was constrained to left margin: column = %d, want 0", term.cursorX)
	}
	if _, err := term.Write([]byte("\x1b[4GA")); err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("\x1b[1G")); err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("\rX")); err != nil {
		t.Fatal(err)
	}
	if got, want := terminalFixedRowText(term.lines[0], term.columns), "XbcAefghij  "; got != want {
		t.Fatalf("absolute positioning and CR left of margin = %q, want %q (cursor=%d margins=%t:%d-%d)",
			got, want, term.cursorX, term.leftRightMarginMode, term.marginLeft, term.marginRight)
	}
	if _, err := term.Write([]byte("\x1b[6GR")); err != nil {
		t.Fatal(err)
	}
	if got, want := terminalFixedRowText(term.lines[0], term.columns), "XbcAeRghij  "; got != want {
		t.Fatalf("printing right of the right margin = %q, want %q", got, want)
	}
	if _, err := term.Write([]byte("\x1b[?6h\x1b[1;4HZ\x1b[1;1H\rY")); err != nil {
		t.Fatal(err)
	}
	if got, want := terminalFixedRowText(term.lines[0], term.columns), "XYcAZRghij  "; got != want {
		t.Fatalf("origin-relative positioning and CR inside margin = %q, want %q", got, want)
	}
	if _, err := term.Write([]byte("\x1b[?6l\x1b[20h\nR")); err != nil {
		t.Fatal(err)
	}
	if got := term.lines[1][0].text; got != "R" {
		t.Fatalf("LNM with cursor left of margin placed R at %q, want column zero", got)
	}
}

func TestTerminalRelativeHorizontalMovementUsesMarginOrScreenEdge(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "relative-horizontal-margins", Columns: 10, Rows: 1})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("\x1b[?69h\x1b[3;5s\x1b[1;1H\x1b[99CX")); err != nil {
		t.Fatal(err)
	}
	if term.cursorX != 5 || term.lines[0][4].text != "X" {
		t.Fatalf("CUF from left of margin crossed right margin: cursor=%d cell4=%q", term.cursorX, term.lines[0][4].text)
	}
	if _, err := term.Write([]byte("\x1b[1;6H\x1b[99CY")); err != nil {
		t.Fatal(err)
	}
	if term.cursorX != 10 || term.lines[0][9].text != "Y" {
		t.Fatalf("CUF from right of margin did not use screen edge: cursor=%d cell9=%q", term.cursorX, term.lines[0][9].text)
	}
	if _, err := term.Write([]byte("\x1b[1;10H\x1b[99DZ")); err != nil {
		t.Fatal(err)
	}
	if term.cursorX != 3 || term.lines[0][2].text != "Z" {
		t.Fatalf("CUB from right of margin did not stop at left margin: cursor=%d cell2=%q", term.cursorX, term.lines[0][2].text)
	}
	if _, err := term.Write([]byte("\x1b[1;1H\x1b[99DW")); err != nil {
		t.Fatal(err)
	}
	if term.cursorX != 1 || term.lines[0][0].text != "W" {
		t.Fatalf("CUB from left of margin crossed physical left edge: cursor=%d cell0=%q", term.cursorX, term.lines[0][0].text)
	}
}

func TestTerminalWrapUsesTheMarginOrScreenEdgeWhereItWasSet(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "wrap-horizontal-margins", Columns: 10, Rows: 2})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("\x1b[?69h\x1b[3;6s\x1b[1;6HA")); err != nil {
		t.Fatal(err)
	}
	if !term.wrap {
		t.Fatal("printing at the right margin did not set pending wrap")
	}
	if _, err := term.Write([]byte("B")); err != nil {
		t.Fatal(err)
	}
	if term.lines[1][2].text != "B" {
		t.Fatalf("right-margin wrap placed B at column 2 = %q, want B", term.lines[1][2].text)
	}
	if _, err := term.Write([]byte("\x1b[1;10HC")); err != nil {
		t.Fatal(err)
	}
	if !term.wrap {
		t.Fatal("printing at the physical right edge did not set pending wrap")
	}
	if _, err := term.Write([]byte("D")); err != nil {
		t.Fatal(err)
	}
	if term.lines[1][0].text != "D" {
		t.Fatalf("physical-edge wrap placed D at column 0 = %q, want D", term.lines[1][0].text)
	}
}

func TestTerminalInsertModeDoesNotShiftPastRightMargin(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "insert-mode-margin", Columns: 8, Rows: 1})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("abcdefgh\x1b[?69h\x1b[3;6s\x1b[1;4H\x1b[4hX")); err != nil {
		t.Fatal(err)
	}
	if got, want := terminalFixedRowText(term.lines[0], term.columns), "abcXdegh"; got != want {
		t.Fatalf("insert mode with right margin = %q, want %q", got, want)
	}
}

func TestTerminalInsertDeleteLinesHonorMarginsAndEraseBackground(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "il-dl-margins", Columns: 8, Rows: 5})
	if err != nil {
		t.Fatal(err)
	}
	seed := "11111111\r\n22222222\r\n33333333\r\n44444444\r\n55555555"
	setup := "\x1b[?69h\x1b[3;6s\x1b[2;4r"
	if _, err := term.Write([]byte(seed + setup + "\x1b[3;4H\x1b[41m\x1b[1L")); err != nil {
		t.Fatal(err)
	}
	for row, want := range []string{"11111111", "22222222", "33    33", "44333344", "55555555"} {
		if got := terminalFixedRowText(term.lines[row], term.columns); got != want {
			t.Errorf("insert-lines row %d = %q, want %q", row, got, want)
		}
	}
	if term.cursorX != 2 || term.wrap {
		t.Errorf("insert-lines cursor = (%d, wrap=%t), want left margin 2 with wrap cleared", term.cursorX, term.wrap)
	}
	if want := terminalIndexed(1); term.lines[2][2].style.background != want {
		t.Errorf("inserted blank background = %#v, want current SGR background %#v", term.lines[2][2].style.background, want)
	}

	reset := "\x1b[?69l\x1b[r\x1b[0m\x1b[H\x1b[2J\x1b[H"
	if _, err := term.Write([]byte(reset + seed + setup + "\x1b[3;4H\x1b[1M")); err != nil {
		t.Fatal(err)
	}
	for row, want := range []string{"11111111", "22222222", "33444433", "44    44", "55555555"} {
		if got := terminalFixedRowText(term.lines[row], term.columns); got != want {
			t.Errorf("delete-lines row %d = %q, want %q", row, got, want)
		}
	}
	if term.cursorX != 2 || term.wrap {
		t.Errorf("delete-lines cursor = (%d, wrap=%t), want left margin 2 with wrap cleared", term.cursorX, term.wrap)
	}

	// IL/DL outside either active margin must leave the screen untouched.
	if _, err := term.Write([]byte(reset + seed + setup + "\x1b[1;4H\x1b[1L")); err != nil {
		t.Fatal(err)
	}
	for row, want := range []string{"11111111", "22222222", "33333333", "44444444", "55555555"} {
		if got := terminalFixedRowText(term.lines[row], term.columns); got != want {
			t.Errorf("insert-lines above region changed row %d to %q, want %q", row, got, want)
		}
	}
	if _, err := term.Write([]byte("\x1b[3;4H")); err != nil {
		t.Fatal(err)
	}
	term.cursorX = 1 // DEC cursor addressing clamps to LR margins, so model a cursor moved outside by host state.
	if _, err := term.Write([]byte("\x1b[1M")); err != nil {
		t.Fatal(err)
	}
	for row, want := range []string{"11111111", "22222222", "33333333", "44444444", "55555555"} {
		if got := terminalFixedRowText(term.lines[row], term.columns); got != want {
			t.Errorf("delete-lines left of margin changed row %d to %q, want %q", row, got, want)
		}
	}
}

func TestTerminalDECICAndDECDCShiftColumnsAcrossScrollRegion(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "decic-decdc", Columns: 6, Rows: 3})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("abcdef\r\nghijkl\r\nmnopqr\x1b[3G\x1b[1'}")); err != nil {
		t.Fatal(err)
	}
	for row, want := range []string{"ab cde", "gh ijk", "mn opq"} {
		if got := terminalFixedRowText(term.lines[row], term.columns); got != want {
			t.Fatalf("DECIC row %d = %q, want %q", row, got, want)
		}
	}
	if _, err := term.Write([]byte("\x1b[1'~")); err != nil {
		t.Fatal(err)
	}
	for row, want := range []string{"abcde ", "ghijk ", "mnopq "} {
		if got := terminalFixedRowText(term.lines[row], term.columns); got != want {
			t.Fatalf("DECDC row %d = %q, want %q", row, got, want)
		}
	}
}

func TestTerminalDECICAndDECDCRespectScrollingMargins(t *testing.T) {
	for _, test := range []struct {
		name, address, edit string
		want                []string
	}{
		{
			name: "insert above region is ignored", address: "\x1b[1;3H", edit: "\x1b[1'}",
			want: []string{"11111111", "22222222", "33333333", "44444444", "55555555"},
		},
		{
			name: "delete below region is ignored", address: "\x1b[5;3H", edit: "\x1b[1'~",
			want: []string{"11111111", "22222222", "33333333", "44444444", "55555555"},
		},
		{
			name: "insert inside region", address: "\x1b[3;3H", edit: "\x1b[1'}",
			want: []string{"11111111", "22 22222", "33 33333", "44 44444", "55555555"},
		},
		{
			name: "delete inside region", address: "\x1b[3;3H", edit: "\x1b[1'~",
			want: []string{"11111111", "2222222 ", "3333333 ", "4444444 ", "55555555"},
		},
		{
			name: "insert left of horizontal region is ignored", address: "\x1b[?69h\x1b[3;6s\x1b[3;2H", edit: "\x1b[1'}",
			want: []string{"11111111", "22222222", "33333333", "44444444", "55555555"},
		},
		{
			name: "delete left of horizontal region is ignored", address: "\x1b[?69h\x1b[3;6s\x1b[3;2H", edit: "\x1b[1'~",
			want: []string{"11111111", "22222222", "33333333", "44444444", "55555555"},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			ui := NewUI()
			term, err := ui.AddTerminal(TerminalOptions{ID: "decic-decdc-margins", Columns: 8, Rows: 5})
			if err != nil {
				t.Fatal(err)
			}
			for row := 1; row <= 5; row++ {
				sequence := "\x1b[?7l\x1b[" + strconv.Itoa(row) + ";1H" + strings.Repeat(strconv.Itoa(row), 8)
				if _, err := term.Write([]byte(sequence)); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := term.Write([]byte("\x1b[2;4r" + test.address + test.edit)); err != nil {
				t.Fatal(err)
			}
			for row, want := range test.want {
				if got := terminalFixedRowText(term.lines[row], term.columns); got != want {
					t.Errorf("row %d = %q, want %q", row+1, got, want)
				}
			}
		})
	}
}

func TestTerminalOSCWindowTitlesAreSanitizedAndUTF8Safe(t *testing.T) {
	var titles []string
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "osc-title", Columns: 16, Rows: 2, OnTitle: func(title string) { titles = append(titles, title) }})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("\x1b]0;A\x01B\x7f\a\x1b]2;" + strings.Repeat("é", 513) + "\x1b\\")); err != nil {
		t.Fatal(err)
	}
	if len(titles) != 2 || titles[0] != "AB" {
		t.Fatalf("sanitized window titles = %#v", titles)
	}
	if got := titles[1]; len(got) != 1024 || !utf8.ValidString(got) {
		t.Fatalf("truncated UTF-8 title has %d bytes or invalid encoding", len(got))
	}
	for _, chunk := range [][]byte{[]byte("\x1b]2;\xc3"), {0x9c}, {'\a'}} {
		if _, err := term.Write(chunk); err != nil {
			t.Fatal(err)
		}
	}
	if got := titles[len(titles)-1]; got != "Ü" {
		t.Fatalf("OSC title ending in a UTF-8 C1 continuation byte = %q, want Ü", got)
	}
	for _, chunk := range [][]byte{[]byte("\x1b]2;\xc3"), {0x9c}, {0x1b}, {'\\'}} {
		if _, err := term.Write(chunk); err != nil {
			t.Fatal(err)
		}
	}
	if got := titles[len(titles)-1]; got != "Ü" {
		t.Fatalf("OSC title ending in a UTF-8 C1 continuation with 7-bit ST = %q, want Ü", got)
	}
}

func TestTerminalOSC8HyperlinksAreStoredAndClickable(t *testing.T) {
	var opened []string
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{
		ID: "osc8", Columns: 32, Rows: 2,
		OnLink: func(uri string) { opened = append(opened, uri) },
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, chunk := range [][]byte{
		[]byte("\x1b]8;id=doc;https://example.test/a;b\x1b"),
		[]byte("\\linked \x1b[0mtext\x1b]8;;\x1b\\ plain"),
	} {
		if _, err := term.Write(chunk); err != nil {
			t.Fatal(err)
		}
	}
	wantURI := "https://example.test/a;b"
	for column := 0; column < len("linked text"); column++ {
		if got := term.lines[0][column].hyperlink; got != wantURI {
			t.Fatalf("hyperlink at column %d = %q, want %q", column, got, wantURI)
		}
	}
	if got := term.hyperlinkAt(0, len("linked text")+1); got != "" {
		t.Fatalf("closed OSC 8 link leaked onto following text: %q", got)
	}

	click := func(column int, phase PointerPhase) {
		event := PointerEvent{Phase: phase, X: 8 + float64(column)*term.cellW + term.cellW/2, Y: 8 + term.lineH/2}
		term.root.OnPointer(event)
	}
	click(1, PointerPress)
	click(1, PointerRelease)
	if !reflect.DeepEqual(opened, []string{wantURI}) {
		t.Fatalf("clicked hyperlink callbacks = %#v, want %q", opened, wantURI)
	}
	click(1, PointerPress)
	click(2, PointerMove)
	click(2, PointerRelease)
	if !reflect.DeepEqual(opened, []string{wantURI}) {
		t.Fatalf("dragging across a hyperlink triggered another callback: %#v", opened)
	}
}

func TestTerminalOSC8RejectsControlCharactersAndResetClosesLink(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "osc8-reset", Columns: 16, Rows: 2})
	if err != nil {
		t.Fatal(err)
	}
	term.handleOsc(8, []byte("8;;https://example.test"))
	term.handleOsc(8, []byte("8;;https://example.test/\nunsafe"))
	if term.hyperlink != "https://example.test" {
		t.Fatalf("invalid OSC 8 control sequence changed active hyperlink: %q", term.hyperlink)
	}
	if _, err := term.Write([]byte("\x1bc")); err != nil {
		t.Fatal(err)
	}
	if term.hyperlink != "" {
		t.Fatalf("RIS left an OSC 8 hyperlink active: %q", term.hyperlink)
	}
}

func TestTerminalOSC4PaletteSetQueryAndReset(t *testing.T) {
	var responses []string
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{
		ID: "osc-palette", Columns: 16, Rows: 2, OnResponse: func(response string) { responses = append(responses, response) },
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("\x1b]4;1;rgb:ff/00/00;200;#123456\a\x1b]4;1;?\a")); err != nil {
		t.Fatal(err)
	}
	if got, want := term.palette(Theme{Dark: true}).ANSI[1], (color.NRGBA{R: 255, A: 255}); got != want {
		t.Fatalf("OSC 4 ANSI color = %#v, want %#v", got, want)
	}
	custom := TerminalDarkTheme()
	if err := term.SetTheme(&custom); err != nil {
		t.Fatal(err)
	}
	if got, want := term.palette(Theme{Dark: true}).ANSI[1], (color.NRGBA{R: 255, A: 255}); got != want {
		t.Fatalf("OSC 4 ANSI color with custom theme = %#v, want %#v", got, want)
	}
	if got, want := term.resolveColor(terminalIndexed(200), term.activePalette, false), (color.NRGBA{R: 0x12, G: 0x34, B: 0x56, A: 255}); got != want {
		t.Fatalf("OSC 4 extended palette color = %#v, want %#v", got, want)
	}
	wantReply := []string{"\x1b]4;1;rgb:ffff/0000/0000\x1b\\"}
	if !reflect.DeepEqual(responses, wantReply) {
		t.Fatalf("OSC 4 query replies = %#v, want %#v", responses, wantReply)
	}
	if _, err := term.Write([]byte("\x1b]104;1;200\a")); err != nil {
		t.Fatal(err)
	}
	if term.paletteOverrideSet[1] || term.paletteOverrideSet[200] {
		t.Fatal("OSC 104 did not reset requested palette entries")
	}
}

func TestTerminalOSCDynamicColorsSetQueryAndReset(t *testing.T) {
	var responses []string
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{
		ID: "osc-dynamic-colors", Columns: 16, Rows: 2,
		OnResponse: func(response string) { responses = append(responses, response) },
	})
	if err != nil {
		t.Fatal(err)
	}
	defaultPalette := TerminalDarkTheme()
	if err := term.SetTheme(&defaultPalette); err != nil {
		t.Fatal(err)
	}
	defaultPalette = term.palette(Theme{})
	if _, err := term.Write([]byte("\x1b]10;rgb:12/34/56\a\x1b]11;#abcdef\a\x1b]12;rgb:aa/bb/cc\a")); err != nil {
		t.Fatal(err)
	}
	palette := term.palette(Theme{Dark: true})
	if palette.Foreground != (color.NRGBA{R: 0x12, G: 0x34, B: 0x56, A: 255}) ||
		palette.Background != (color.NRGBA{R: 0xab, G: 0xcd, B: 0xef, A: 255}) ||
		palette.Cursor != (color.NRGBA{R: 0xaa, G: 0xbb, B: 0xcc, A: 255}) {
		t.Fatalf("OSC dynamic colors = foreground %#v background %#v cursor %#v", palette.Foreground, palette.Background, palette.Cursor)
	}
	if _, err := term.Write([]byte("\x1b]10;?\a\x1b]11;?\a\x1b]12;?\a")); err != nil {
		t.Fatal(err)
	}
	want := []string{
		"\x1b]10;rgb:1212/3434/5656\x1b\\",
		"\x1b]11;rgb:abab/cdcd/efef\x1b\\",
		"\x1b]12;rgb:aaaa/bbbb/cccc\x1b\\",
	}
	if !reflect.DeepEqual(responses, want) {
		t.Fatalf("OSC dynamic color queries = %#v, want %#v", responses, want)
	}
	if _, err := term.Write([]byte("\x1b]110;\a\x1b]111;\a\x1b]112;\a")); err != nil {
		t.Fatal(err)
	}
	palette = term.palette(Theme{Dark: true})
	if palette.Foreground != defaultPalette.Foreground || palette.Background != defaultPalette.Background || palette.Cursor != defaultPalette.Cursor {
		t.Fatalf("OSC dynamic color resets = foreground %#v background %#v cursor %#v", palette.Foreground, palette.Background, palette.Cursor)
	}
}

func TestTerminalDECRQSSReportsActiveSGRAndTerminalState(t *testing.T) {
	var responses []string
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{
		ID: "decrqss", Columns: 12, Rows: 10, OnResponse: func(response string) { responses = append(responses, response) },
	})
	if err != nil {
		t.Fatal(err)
	}
	input := "\x1b[1;3;4:2;5;38;5;123;48;2;1;2;3;58;5;4m" +
		"\x1b[2;9r\x1b[5 q\x1bP$qm\x1b\\\x1bP$qr\x1b\\\x1bP$q q\x1b\\\x1b[6m\x1bP$qm\x1b\\"
	if _, err := term.Write([]byte(input)); err != nil {
		t.Fatal(err)
	}
	want := []string{
		"\x1bP1$r1;3;5;4:2;38;5;123;48;2;1;2;3;58;5;4m\x1b\\",
		"\x1bP1$r2;9r\x1b\\",
		"\x1bP1$r5 q\x1b\\",
		"\x1bP1$r1;3;6;4:2;38;5;123;48;2;1;2;3;58;5;4m\x1b\\",
	}
	if !reflect.DeepEqual(responses, want) {
		t.Fatalf("DECRQSS replies = %#v, want %#v", responses, want)
	}
}

func TestTerminalDECSCRestoresCharacterAttributesAndCharset(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "decsc-state", Columns: 12, Rows: 4})
	if err != nil {
		t.Fatal(err)
	}
	sequence := "\x1b[31m\x1b(0\x1b7\x1b[0m\x1b(B\x1b[2;5H\x1b8q"
	if _, err := term.Write([]byte(sequence)); err != nil {
		t.Fatal(err)
	}
	cell := term.lines[0][0]
	if cell.text != "─" {
		t.Fatalf("restored DEC graphics character set wrote %q, want box drawing horizontal", cell.text)
	}
	if want := terminalIndexed(1); cell.style.foreground != want {
		t.Fatalf("restored DEC rendition = %#v, want red foreground %#v", cell.style, want)
	}
	if term.cursorX != 1 || term.cursorY != 0 {
		t.Fatalf("restored DEC cursor = (%d,%d), want (1,0)", term.cursorX, term.cursorY)
	}
}

func TestTerminalSelectiveEraseKeepsProtectedCharacters(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "selective-erase", Columns: 8, Rows: 2})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("A\x1b[1\"qB\x1b[0\"qC\x1b[?2K")); err != nil {
		t.Fatal(err)
	}
	if got, want := terminalFixedRowText(term.lines[0], term.columns), " B      "; got != want {
		t.Fatalf("DEC selective line erase = %q, want protected B retained in %q", got, want)
	}
	if !term.lines[0][1].protected {
		t.Fatal("DECSCA did not mark B as protected")
	}
	if _, err := term.Write([]byte("\x1b[2K")); err != nil {
		t.Fatal(err)
	}
	if got, want := terminalFixedRowText(term.lines[0], term.columns), "        "; got != want {
		t.Fatalf("normal erase line kept a protected character: %q", got)
	}
}

func TestTerminalSelectiveDisplayEraseKeepsProtectedCharacters(t *testing.T) {
	for _, test := range []struct {
		mode int
		want []string
	}{
		{mode: 0, want: []string{"ABC", "DE", " H"}},
		{mode: 1, want: []string{" B", " EF", "GHI"}},
		{mode: 2, want: []string{" B", " E", " H"}},
	} {
		t.Run(strconv.Itoa(test.mode), func(t *testing.T) {
			ui := NewUI()
			term, err := ui.AddTerminal(TerminalOptions{ID: "selective-display-erase", Columns: 8, Rows: 3})
			if err != nil {
				t.Fatal(err)
			}
			sequence := "A\x1b[1\"qB\x1b[0\"qC\r\n" +
				"D\x1b[1\"qE\x1b[0\"qF\r\n" +
				"G\x1b[1\"qH\x1b[0\"qI\x1b[2;2H\x1b[?" + strconv.Itoa(test.mode) + "J"
			if _, err := term.Write([]byte(sequence)); err != nil {
				t.Fatal(err)
			}
			for row, want := range test.want {
				if got := strings.TrimRight(terminalFixedRowText(term.lines[row], term.columns), " "); got != want {
					t.Errorf("DEC selective display erase mode %d row %d = %q, want %q", test.mode, row, got, want)
				}
			}
			for _, row := range []int{0, 1, 2} {
				column := 1
				if row >= len(term.lines) || column >= len(term.lines[row]) || !term.lines[row][column].protected {
					t.Errorf("DEC selective display erase mode %d lost protected cell on row %d", test.mode, row)
				}
			}
		})
	}
}

func TestTerminalVT420RectangularFillAndErase(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "rectangular-fill-erase", Columns: 8, Rows: 4})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("abcdefgh\r\nABCDEFGH\x1b[3;6H\x1b[65;1;2;2;4$x")); err != nil {
		t.Fatal(err)
	}
	if term.cursorX != 5 || term.cursorY != 2 {
		t.Fatalf("DECFRA moved cursor to (%d,%d), want (5,2)", term.cursorX, term.cursorY)
	}
	if got, want := terminalFixedRowText(term.lines[0], term.columns), "aAAAefgh"; got != want {
		t.Fatalf("DECFRA row 1 = %q, want %q", got, want)
	}
	if got, want := terminalFixedRowText(term.lines[1], term.columns), "AAAAEFGH"; got != want {
		t.Fatalf("DECFRA row 2 = %q, want %q", got, want)
	}

	if _, err := term.Write([]byte("\x1b[48;5;17m\x1b[2;2;2;3$z")); err != nil {
		t.Fatal(err)
	}
	for column := 1; column <= 2; column++ {
		cell := term.lines[1][column]
		if cell.text != "" || cell.style.background != terminalIndexed(17) {
			t.Fatalf("DECERA cell (1,%d) = %#v, want erased with indexed background 17", column, cell)
		}
	}
	if got, want := terminalFixedRowText(term.lines[0], term.columns), "aAAAefgh"; got != want {
		t.Fatalf("DECERA changed unrelated row: %q, want %q", got, want)
	}
	if got, want := terminalFixedRowText(term.lines[1], term.columns), "A  AEFGH"; got != want {
		t.Fatalf("DECERA changed unrelated cells: %q, want %q", got, want)
	}
}

func TestTerminalVT420SelectiveRectangularEraseAndOrigin(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "rectangular-selective-origin", Columns: 8, Rows: 6})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("\x1b[1\"q\x1b[65;1;1;1;3$x\x1b[0\"q\x1b[66;1;4;1;4$x\x1b[1;1;1;4${")); err != nil {
		t.Fatal(err)
	}
	if got, want := terminalFixedRowText(term.lines[0], term.columns), "AAA     "; got != want {
		t.Fatalf("DECSERA erased protected cells or kept unprotected cells: %q, want %q", got, want)
	}

	if _, err := term.Write([]byte("\x1b[2;5r\x1b[?69h\x1b[2;7s\x1b[?6h\x1b[67;1;1;2;3$x")); err != nil {
		t.Fatal(err)
	}
	if got, want := terminalFixedRowText(term.lines[1], term.columns), " CCC    "; got != want {
		t.Fatalf("origin-relative DECFRA row 2 = %q, want %q", got, want)
	}
	if got, want := terminalFixedRowText(term.lines[2], term.columns), " CCC    "; got != want {
		t.Fatalf("origin-relative DECFRA row 3 = %q, want %q", got, want)
	}
	if got := terminalFixedRowText(term.lines[0], term.columns); got != "AAA     " {
		t.Fatalf("origin-relative DECFRA changed row above scrolling region: %q", got)
	}
}

func TestTerminalVT420RectangularAttributeOperations(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "rectangular-attributes", Columns: 8, Rows: 4})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("A\x1b[2;3HZ\x1b[2;1;1;2;3*x\x1b[1;1;2;3;1;4$r")); err != nil {
		t.Fatal(err)
	}
	if got, want := terminalFixedRowText(term.lines[0], term.columns), "A       "; got != want {
		t.Fatalf("DECSACE rectangle row 1 = %q, want %q", got, want)
	}
	if got, want := terminalFixedRowText(term.lines[1], term.columns), "  Z     "; got != want {
		t.Fatalf("DECSACE rectangle row 2 = %q, want %q", got, want)
	}
	for _, cell := range term.lines[0][:3] {
		if !cell.style.bold || !cell.style.underline {
			t.Fatalf("DECCARA rendition = %#v, want bold and underline", cell.style)
		}
	}
	if _, err := term.Write([]byte("\x1b[1;1;2;3;1;4$t")); err != nil {
		t.Fatal(err)
	}
	for _, cell := range term.lines[0][:3] {
		if cell.style.bold || cell.style.underline {
			t.Fatalf("DECRARA did not reverse rendition: %#v", cell.style)
		}
	}

	plainUI := NewUI()
	plain, err := plainUI.AddTerminal(TerminalOptions{ID: "stream-attributes", Columns: 8, Rows: 3})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := plain.Write([]byte("A\x1b[2;3HZ\x1b[1;1;2;3;1$r")); err != nil {
		t.Fatal(err)
	}
	if len(plain.lines[0]) != 1 || !plain.lines[0][0].style.bold || !plain.lines[1][2].style.bold {
		t.Fatalf("default DECCARA stream extent changed blank cells or missed drawn cells: row 1 %#v, row 2 %#v", plain.lines[0], plain.lines[1])
	}
	if _, err := plain.Write([]byte("\x1b[1;1;2;3;0$r")); err != nil {
		t.Fatal(err)
	}
	if plain.lines[0][0].style.bold || plain.lines[1][2].style.bold {
		t.Fatalf("DECCARA SGR 0 did not reset the bold attribute: %#v / %#v", plain.lines[0][0].style, plain.lines[1][2].style)
	}
}

func TestTerminalVT420RectangularOperationsRepairWideCells(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "rectangular-wide-cell", Columns: 8, Rows: 2})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("界x\x1b[65;1;2;1;2$x")); err != nil {
		t.Fatal(err)
	}
	if term.lines[0][0].text != "" || term.lines[0][1].continuation || term.lines[0][1].text != "A" || term.lines[0][2].text != "x" {
		t.Fatalf("DECFRA left a broken wide character: %#v", term.lines[0][:4])
	}
	if _, err := term.Write([]byte("\x1b[1;1H界x\x1b[1;2;1;2$z")); err != nil {
		t.Fatal(err)
	}
	if term.lines[0][0].text != "" || term.lines[0][1].text != "" || term.lines[0][1].continuation {
		t.Fatalf("DECERA left a broken wide character: %#v", term.lines[0][:4])
	}
}

func TestTerminalSelectiveEraseSavedLinesKeepsProtectedCharacters(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "selective-erase-saved", Columns: 8, Rows: 3, Scrollback: 10})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("A\x1b[1\"qP\x1b[0\"qB\r\nC\x1b[1\"qQ\x1b[0\"qD\r\nE\r\nF\r\nG")); err != nil {
		t.Fatal(err)
	}
	if term.screenTop() != 2 {
		t.Fatalf("test setup created %d saved rows, want 2", term.screenTop())
	}
	visibleBefore := []string{
		terminalFixedRowText(term.lines[term.screenTop()], term.columns),
		terminalFixedRowText(term.lines[term.screenTop()+1], term.columns),
		terminalFixedRowText(term.lines[term.screenBottom()], term.columns),
	}
	cursorX, cursorY, lineCount := term.cursorX, term.cursorY, len(term.lines)

	if _, err := term.Write([]byte("\x1b[?3J")); err != nil {
		t.Fatal(err)
	}
	if len(term.lines) != lineCount || term.screenTop() != 2 {
		t.Fatalf("DECSED mode 3 removed saved rows: lines=%d screenTop=%d, want %d and 2", len(term.lines), term.screenTop(), lineCount)
	}
	if term.cursorX != cursorX || term.cursorY != cursorY {
		t.Fatalf("DECSED mode 3 moved cursor from (%d,%d) to (%d,%d)", cursorX, cursorY, term.cursorX, term.cursorY)
	}
	for row, protected := range []string{"P", "Q"} {
		line := term.lines[row]
		if len(line) < 3 || line[0].text != "" || line[1].text != protected || !line[1].protected || line[2].text != "" {
			t.Errorf("saved row %d after DECSED mode 3 = %q, want only protected %q retained", row, terminalFixedRowText(line, term.columns), protected)
		}
	}
	visibleAfter := []string{
		terminalFixedRowText(term.lines[term.screenTop()], term.columns),
		terminalFixedRowText(term.lines[term.screenTop()+1], term.columns),
		terminalFixedRowText(term.lines[term.screenBottom()], term.columns),
	}
	if !reflect.DeepEqual(visibleAfter, visibleBefore) {
		t.Fatalf("DECSED mode 3 changed visible screen rows from %q to %q", visibleBefore, visibleAfter)
	}
}

func TestTerminalGuardedAreasAndSCIIsNotDECID(t *testing.T) {
	var responses []string
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{
		ID: "guarded-area", Columns: 8, Rows: 2,
		OnResponse: func(response string) { responses = append(responses, response) },
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("A\x1bVB\x1bWC\x1b[?2K")); err != nil {
		t.Fatal(err)
	}
	if got, want := terminalFixedRowText(term.lines[0], term.columns), " B      "; got != want {
		t.Fatalf("ESC SPA/EPA selective erase = %q, want %q", got, want)
	}
	if _, err := term.Write([]byte("\x1b[2K\x1b[1;1H")); err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("\x1b M")); err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte{'A', 0x96, 'B', 0x97, 'C', 0x1b, '[', '?', '2', 'K'}); err != nil {
		t.Fatal(err)
	}
	if got, want := terminalFixedRowText(term.lines[0], term.columns), " B      "; got != want {
		t.Fatalf("C1 SPA/EPA selective erase = %q, want %q", got, want)
	}
	if _, err := term.Write([]byte("\x1bZ")); err != nil {
		t.Fatal(err)
	}
	want := []string{"\x1b[?1;0c"}
	if !reflect.DeepEqual(responses, want) {
		t.Fatalf("DECID responses = %#v, want %#v", responses, want)
	}
	if _, err := term.Write([]byte("\x1b M\x1b G")); err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte{0x9b, 'c'}); err != nil {
		t.Fatal(err)
	}
	want = append(want, "\x9b?1;0c")
	if !reflect.DeepEqual(responses, want) {
		t.Fatalf("8-bit DA response = %#v, want %#v", responses, want)
	}
	if _, err := term.Write([]byte{0x9a, 'X'}); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(responses, want) {
		t.Fatalf("SCI incorrectly emitted a device-attributes response: %#v", responses)
	}
	if got := terminalRowText(term.lines[0]); !strings.Contains(got, "X") {
		t.Fatalf("graphic following inert SCI was not displayed: %q", got)
	}
}

func TestTerminalCancelCharacterCancelsPreviousGraphic(t *testing.T) {
	tests := []struct {
		name string
		seq  []byte
	}{
		{name: "7-bit CCH", seq: []byte("A\x1bTB")},
		{name: "8-bit CCH", seq: append([]byte("\x1b M"), []byte("A\x94B")...)},
		{name: "split CCH", seq: []byte("A\x1bTB")},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ui := NewUI()
			term, err := ui.AddTerminal(TerminalOptions{ID: "cancel-character", Columns: 8, Rows: 2})
			if err != nil {
				t.Fatal(err)
			}
			if test.name == "split CCH" {
				for _, part := range [][]byte{[]byte("A"), []byte("\x1bT"), []byte("B")} {
					if _, err := term.Write(part); err != nil {
						t.Fatal(err)
					}
				}
			} else if _, err := term.Write(test.seq); err != nil {
				t.Fatal(err)
			}
			if got := terminalRowText(term.lines[0]); got != "B" || term.cursorX != 1 {
				t.Fatalf("CCH result = %q cursor %d, want B at column 1", got, term.cursorX)
			}
		})
	}

	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "cancel-overwritten-character", Columns: 8, Rows: 2})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("AB\x1b[1;1HX\x1bTB")); err != nil {
		t.Fatal(err)
	}
	if got := terminalRowText(term.lines[0]); got != "BB" {
		t.Fatalf("CCH did not restore the overwritten cell before continuing: %q, want BB", got)
	}

	ui = NewUI()
	term, err = ui.AddTerminal(TerminalOptions{ID: "cancel-inserted-character", Columns: 8, Rows: 2})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("ABC\x1b[1;2H\x1b[4hX\x1bT")); err != nil {
		t.Fatal(err)
	}
	if got := terminalRowText(term.lines[0]); got != "ABC" || term.cursorX != 1 {
		t.Fatalf("CCH in insert mode = %q cursor %d, want ABC cursor 1", got, term.cursorX)
	}

	ui = NewUI()
	term, err = ui.AddTerminal(TerminalOptions{ID: "cancel-syntax-character", Columns: 8, Rows: 2})
	if err != nil {
		t.Fatal(err)
	}
	sequence := "\x1b M\x1b]777;fluidui;cat;go\aA\x94B\x1b]777;fluidui;end\a"
	if _, err := term.Write([]byte(sequence)); err != nil {
		t.Fatal(err)
	}
	if got := terminalRowText(term.lines[0]); got != "B" {
		t.Fatalf("C1 CCH in syntax capture = %q, want B", got)
	}

	for _, rows := range []int{1, 2} {
		t.Run("cancel after pending wrap with "+strconv.Itoa(rows)+" rows", func(t *testing.T) {
			ui := NewUI()
			term, err := ui.AddTerminal(TerminalOptions{ID: "cancel-after-wrap", Columns: 4, Rows: rows})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := term.Write([]byte("abcdE\x1bTF")); err != nil {
				t.Fatal(err)
			}
			if got := terminalRowText(term.lines[0]); got != "abcd" {
				t.Fatalf("wrapped CCH changed the prior row to %q, want abcd", got)
			}
			if got := terminalRowText(term.lines[1]); got != "F" {
				t.Fatalf("wrapped CCH row = %q, want F", got)
			}
			if term.cursorX != 1 {
				t.Fatalf("wrapped CCH cursor column = %d, want 1", term.cursorX)
			}
		})
	}
}

func TestTerminalBackAndForwardIndexScrollAtHorizontalMargins(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "horizontal-index", Columns: 4, Rows: 2})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("abcd\r\nwxyz\x1b[1;1H\x1b6")); err != nil {
		t.Fatal(err)
	}
	if got, want := terminalFixedRowText(term.lines[0], term.columns), " abc"; got != want {
		t.Fatalf("DECBI first row = %q, want %q", got, want)
	}
	if got, want := terminalFixedRowText(term.lines[1], term.columns), " wxy"; got != want {
		t.Fatalf("DECBI second row = %q, want %q", got, want)
	}
	if _, err := term.Write([]byte("\x1b[1;4H\x1b9")); err != nil {
		t.Fatal(err)
	}
	if got, want := terminalFixedRowText(term.lines[0], term.columns), "abc "; got != want {
		t.Fatalf("DECFI first row = %q, want %q", got, want)
	}
	if got, want := terminalFixedRowText(term.lines[1], term.columns), "wxy "; got != want {
		t.Fatalf("DECFI second row = %q, want %q", got, want)
	}
}

func TestTerminalIndexControlsDoNotScrollOutsideMargins(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "index-outside-margins", Columns: 8, Rows: 5})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("row 1\r\nrow 2\r\nrow 3\r\nrow 4\r\nrow 5\x1b[2;4r")); err != nil {
		t.Fatal(err)
	}
	rows := make([]string, term.rows)
	for row := range rows {
		rows[row] = terminalFixedRowText(term.lines[row], term.columns)
	}

	// IND at the physical screen bottom but below the scroll region must stay
	// in place instead of scrolling the margin rows.
	if _, err := term.Write([]byte("\x1b[5;2H\x1bD")); err != nil {
		t.Fatal(err)
	}
	if term.cursorY != term.screenBottom() {
		t.Fatalf("IND below bottom margin moved cursor to row %d, want %d", term.cursorY, term.screenBottom())
	}
	for row, want := range rows {
		if got := terminalFixedRowText(term.lines[row], term.columns); got != want {
			t.Fatalf("IND below bottom margin changed row %d to %q, want %q", row, got, want)
		}
	}

	// RI above the top margin moves towards the screen edge without scrolling
	// the margin rows.
	if _, err := term.Write([]byte("\x1b[1;2H\x1bM")); err != nil {
		t.Fatal(err)
	}
	if term.cursorY != term.screenTop() {
		t.Fatalf("RI above top margin moved cursor to row %d, want screen top %d", term.cursorY, term.screenTop())
	}
	for row, want := range rows {
		if got := terminalFixedRowText(term.lines[row], term.columns); got != want {
			t.Fatalf("RI above top margin changed row %d to %q, want %q", row, got, want)
		}
	}
}

func TestTerminalLineFeedAndIndexPreserveColumnOutsideHorizontalMargins(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "index-outside-horizontal-margin", Columns: 10, Rows: 5})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("\x1b M\x1b[?69h\x1b[3;6s\x1b[2;4r\x1b[3;9H\n")); err != nil {
		t.Fatal(err)
	}
	if term.cursorY != 3 || term.cursorX != 8 {
		t.Fatalf("LF outside horizontal margins changed cursor column: cursor=%d,%d, want 8,3", term.cursorX, term.cursorY)
	}
	if _, err := term.Write([]byte("\x1b[3;9H\x1bD")); err != nil {
		t.Fatal(err)
	}
	if term.cursorY != 3 || term.cursorX != 8 {
		t.Fatalf("ESC D outside horizontal margins changed cursor column: cursor=%d,%d, want 8,3", term.cursorX, term.cursorY)
	}
	if _, err := term.Write([]byte("\x1b[3;9H\x84")); err != nil {
		t.Fatal(err)
	}
	if term.cursorY != 3 || term.cursorX != 8 {
		t.Fatalf("C1 IND outside horizontal margins changed cursor column: cursor=%d,%d, want 8,3", term.cursorX, term.cursorY)
	}
}

func TestTerminalAlternateScreenPinsAndRestoresScrollbackViewport(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{
		ID: "alternate-scroll", Bounds: Rect{W: 640, H: 160}, Columns: 48, Rows: 5, Scrollback: 40,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 640, H: 160}); err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte(strings.Repeat("history\r\n", 24))); err != nil {
		t.Fatal(err)
	}
	if term.root.ScrollY <= 0 {
		t.Fatalf("history did not scroll: offset = %g", term.root.ScrollY)
	}
	if err := term.SetFollowOutput(false); err != nil {
		t.Fatal(err)
	}
	const pausedOffset = 44.0
	if err := ui.ScrollTo(term.root.ID, 0, pausedOffset); err != nil {
		t.Fatal(err)
	}
	if term.root.ScrollY != pausedOffset {
		t.Fatalf("could not position in scrollback: offset = %g", term.root.ScrollY)
	}

	if _, err := term.Write([]byte("\x1b[?1049h\x1b[1;1Hmenu")); err != nil {
		t.Fatal(err)
	}
	if term.mainScreen == nil || term.root.ScrollY != 0 || term.follow {
		t.Fatalf("alternate screen did not pin its viewport: active=%t offset=%g follow=%t", term.mainScreen != nil, term.root.ScrollY, term.follow)
	}
	if _, err := term.Write([]byte("\x1b[?1049l")); err != nil {
		t.Fatal(err)
	}
	if term.mainScreen != nil || term.root.ScrollY != pausedOffset || term.follow {
		t.Fatalf("main scrollback state not restored: active=%t offset=%g follow=%t", term.mainScreen != nil, term.root.ScrollY, term.follow)
	}
}

func TestTerminalAlternateScreenStaysTopAnchoredWhenGridExceedsViewport(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{
		ID: "small-alternate-viewport", Bounds: Rect{W: 320, H: 40}, Columns: 20, Rows: 8,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 320, H: 40}); err != nil {
		t.Fatal(err)
	}
	if term.root.ContentHeight <= ui.scrollViewport(term.root).H {
		t.Fatal("test setup does not make the terminal grid taller than its viewport")
	}
	if _, err := term.Write([]byte("\x1b[?1049h\x1b[1;1Hmenu\x1b[8;1Hbottom")); err != nil {
		t.Fatal(err)
	}
	if term.root.ScrollY != 0 || term.follow {
		t.Fatalf("alternate grid scrolled away from top-left: offset=%g follow=%t", term.root.ScrollY, term.follow)
	}
	if err := term.SetFollowOutput(true); err != nil {
		t.Fatal(err)
	}
	if term.root.ScrollY != 0 || term.follow {
		t.Fatalf("follow request scrolled alternate screen: offset=%g follow=%t", term.root.ScrollY, term.follow)
	}
	if err := ui.ScrollTo(term.root.ID, 0, 48); err != nil {
		t.Fatal(err)
	}
	if term.root.ScrollY != 0 {
		t.Fatalf("scroll input moved alternate screen to offset %g, want 0", term.root.ScrollY)
	}
	if _, err := term.Write([]byte("\x1b[?1049l")); err != nil {
		t.Fatal(err)
	}
	if term.mainScreen != nil || !term.follow {
		t.Fatalf("main screen follow state was not restored: active=%t follow=%t", term.mainScreen != nil, term.follow)
	}
}

func TestTerminalSavedCursorIsIndependentAcrossAlternateScreen(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "screen-cursor-save", Columns: 24, Rows: 5})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("\x1b[4;5H\x1b7\x1b[?1049h\x1b[2;3H\x1b7\x1b[H\x1b8")); err != nil {
		t.Fatal(err)
	}
	if term.cursorX != 2 || term.cursorY != 1 {
		t.Fatalf("alternate-screen DECRC restored (%d,%d), want (2,1)", term.cursorX, term.cursorY)
	}
	if _, err := term.Write([]byte("\x1b[?1049l")); err != nil {
		t.Fatal(err)
	}
	if term.cursorX != 4 || term.cursorY != 3 {
		t.Fatalf("1049 restore returned to (%d,%d), want main-screen cursor (4,3)", term.cursorX, term.cursorY)
	}
}

func TestTerminalAlternateScreenModesKeepTheirXtermSemantics(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "alternate-screen-modes", Columns: 20, Rows: 4})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("main")); err != nil {
		t.Fatal(err)
	}

	// Legacy mode 47 switches buffers and preserves alternate-screen contents.
	if _, err := term.Write([]byte("\x1b[?47halt\x1b[?47l\x1b[?47h")); err != nil {
		t.Fatal(err)
	}
	if got := terminalRowText(term.lines[0]); got != "alt" {
		t.Fatalf("mode 47 did not preserve alternate contents: row = %q", got)
	}
	if _, err := term.Write([]byte("\x1b[?47l")); err != nil {
		t.Fatal(err)
	}
	if got := terminalRowText(term.lines[0]); got != "main" {
		t.Fatalf("mode 47 did not restore normal screen: row = %q", got)
	}

	// Mode 1047 switches buffers without saving the normal cursor, then clears
	// the alternate buffer when returning to the normal screen.
	if _, err := term.Write([]byte("\x1b[?1047h")); err != nil {
		t.Fatal(err)
	}
	if got := terminalRowText(term.lines[0]); got != "alt" {
		t.Fatalf("mode 1047 did not switch to existing alternate contents: row = %q", got)
	}
	if _, err := term.Write([]byte("old\x1b[?1047l\x1b[?1047h")); err != nil {
		t.Fatal(err)
	}
	if got := terminalRowText(term.lines[0]); got != "" {
		t.Fatalf("mode 1047 did not clear alternate contents on exit: row = %q", got)
	}
	if _, err := term.Write([]byte("fresh\x1b[?1047l\x1b[?1047h")); err != nil {
		t.Fatal(err)
	}
	if got := terminalRowText(term.lines[0]); got != "" {
		t.Fatalf("mode 1047 did not clear fresh alternate contents on exit: row = %q", got)
	}
	if _, err := term.Write([]byte("\x1b[?1047l")); err != nil {
		t.Fatal(err)
	}
	if got := terminalRowText(term.lines[0]); got != "main" {
		t.Fatalf("mode 1047 did not restore normal screen: row = %q", got)
	}

	// Mode 1049 clears on entry and restores the normal screen cursor on exit.
	term.cursorX, term.cursorY = 3, 2
	if _, err := term.Write([]byte("\x1b[?1049hnew screen")); err != nil {
		t.Fatal(err)
	}
	if got := terminalRowText(term.lines[0]); got != "new screen" {
		t.Fatalf("mode 1049 did not clear on entry: row = %q", got)
	}
	if _, err := term.Write([]byte("\x1b[?1049l")); err != nil {
		t.Fatal(err)
	}
	if term.cursorX != 3 || term.cursorY != 2 {
		t.Fatalf("mode 1049 restored cursor to (%d,%d), want (3,2)", term.cursorX, term.cursorY)
	}
	if got := terminalRowText(term.lines[0]); got != "main" {
		t.Fatalf("mode 1049 did not restore normal screen: row = %q", got)
	}
}

func TestTerminalScrollingMarginsArePerScreenBuffer(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "screen-margins", Columns: 12, Rows: 5, Scrollback: 20})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("main buffer\x1b[2;4r\x1b[?69h\x1b[3;10s")); err != nil {
		t.Fatal(err)
	}
	if term.marginTop != 1 || term.marginBottom != 3 || !term.leftRightMarginMode || term.marginLeft != 2 || term.marginRight != 9 {
		t.Fatalf("main scrolling margins = top=%d bottom=%d leftRight=%t left=%d right=%d, want 1,3,true,2,9",
			term.marginTop, term.marginBottom, term.leftRightMarginMode, term.marginLeft, term.marginRight)
	}
	if _, err := term.Write([]byte("\x1b[?1049h")); err != nil {
		t.Fatal(err)
	}
	if term.marginTop != 0 || term.marginBottom != 0 || term.leftRightMarginMode || term.marginLeft != 0 || term.marginRight != term.columns-1 {
		t.Fatalf("alternate screen inherited main margins: top=%d bottom=%d leftRight=%t left=%d right=%d",
			term.marginTop, term.marginBottom, term.leftRightMarginMode, term.marginLeft, term.marginRight)
	}
	if _, err := term.Write([]byte("\x1b[1;3r\x1b[?69h\x1b[2;8s")); err != nil {
		t.Fatal(err)
	}
	if term.marginTop != 0 || term.marginBottom != 2 || !term.leftRightMarginMode || term.marginLeft != 1 || term.marginRight != 7 {
		t.Fatalf("alternate scrolling margins = top=%d bottom=%d leftRight=%t left=%d right=%d",
			term.marginTop, term.marginBottom, term.leftRightMarginMode, term.marginLeft, term.marginRight)
	}
	if _, err := term.Write([]byte("\x1b[?1049l")); err != nil {
		t.Fatal(err)
	}
	if term.marginTop != 1 || term.marginBottom != 3 || !term.leftRightMarginMode || term.marginLeft != 2 || term.marginRight != 9 {
		t.Fatalf("main scrolling margins were changed by alternate screen: top=%d bottom=%d leftRight=%t left=%d right=%d",
			term.marginTop, term.marginBottom, term.leftRightMarginMode, term.marginLeft, term.marginRight)
	}
	if got := terminalRowText(term.lines[0]); !strings.HasPrefix(got, "main buffer") {
		t.Fatalf("alternate screen changed main buffer contents: row 0 = %q", got)
	}
}

func TestTerminalOriginModeConstrainsCursorWithinScrollRegion(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "origin-mode", Columns: 48, Rows: 5, Scrollback: 40})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte(strings.Repeat("history\r\n", 20))); err != nil {
		t.Fatal(err)
	}
	base := term.screenTop()
	if _, err := term.Write([]byte("\x1b[2;4r\x1b[?6h")); err != nil {
		t.Fatal(err)
	}
	if want := base + 1; term.cursorY != want {
		t.Fatalf("DECOM home row = %d, want margin top %d", term.cursorY, want)
	}
	if _, err := term.Write([]byte("\x1b[1;1H")); err != nil {
		t.Fatal(err)
	}
	if want := base + 1; term.cursorY != want {
		t.Fatalf("origin-relative CUP row = %d, want %d", term.cursorY, want)
	}
	if _, err := term.Write([]byte("\x1b[99B")); err != nil {
		t.Fatal(err)
	}
	if want := base + 3; term.cursorY != want {
		t.Fatalf("CUD crossed bottom margin: row = %d, want %d", term.cursorY, want)
	}
	if _, err := term.Write([]byte("\x1b[2d")); err != nil {
		t.Fatal(err)
	}
	if want := base + 2; term.cursorY != want {
		t.Fatalf("origin-relative VPA row = %d, want %d", term.cursorY, want)
	}
	if _, err := term.Write([]byte("\x1b[?6l")); err != nil {
		t.Fatal(err)
	}
	if term.cursorY != base {
		t.Fatalf("DECOM reset row = %d, want viewport top %d", term.cursorY, base)
	}
	if _, err := term.Write([]byte("\x1b[2d")); err != nil {
		t.Fatal(err)
	}
	if want := base + 1; term.cursorY != want {
		t.Fatalf("absolute VPA row = %d, want %d", term.cursorY, want)
	}
}

func TestTerminalInsertAndNoWrapModes(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "ansi-modes", Columns: 5, Rows: 2})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("ABCDE\x1b[1;3H\x1b[4hX")); err != nil {
		t.Fatal(err)
	}
	if got, want := terminalRowText(term.lines[0]), "ABXCD"; got != want {
		t.Fatalf("insert-mode row = %q, want %q", got, want)
	}
	if _, err := term.Write([]byte("\x1b[2J\x1b[1;1H\x1b[4l\x1b[?7l123456")); err != nil {
		t.Fatal(err)
	}
	if got, want := terminalRowText(term.lines[0]), "12346"; got != want {
		t.Fatalf("no-wrap row = %q, want overwrite at final column %q", got, want)
	}
}

func TestTerminalTabsUseTabStopsWithoutWritingSpaces(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "tab-stops", Columns: 20, Rows: 3})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("a\tb")); err != nil {
		t.Fatal(err)
	}
	if got := term.lines[0][8].text; got != "b" {
		t.Fatalf("HT placed following glyph at column %d, want default tab column 8", 8)
	}
	for column := 1; column < 8; column++ {
		if term.lines[0][column].text != "" {
			t.Fatalf("HT wrote a space into column %d", column)
		}
	}
	if _, err := term.Write([]byte("\x1b[3g\x1b[1;6H\x1bH\x1b[1;1H\tX\x1b[1;10H\x1b[Z")); err != nil {
		t.Fatal(err)
	}
	if term.cursorX != 5 {
		t.Fatalf("custom backward tab landed at column %d, want 5", term.cursorX)
	}
}

func TestTerminalTabsStayInsideLeftRightMargins(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "tab-stops-margins", Columns: 20, Rows: 2})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("\x1b[?69h\x1b[10;15s\x1b[3g\x1b[1;12H\x1bH\r\t")); err != nil {
		t.Fatal(err)
	}
	if term.cursorX != 11 {
		t.Fatalf("HT crossed or ignored the left/right margins: column = %d, want custom stop 11", term.cursorX)
	}
	if _, err := term.Write([]byte("\x1b[1;15H\x1b[Z")); err != nil {
		t.Fatal(err)
	}
	if term.cursorX != 11 {
		t.Fatalf("CBT crossed the left/right margins: column = %d, want custom stop 11", term.cursorX)
	}
	if _, err := term.Write([]byte("\x1b[3g\r\t")); err != nil {
		t.Fatal(err)
	}
	if term.cursorX != 14 {
		t.Fatalf("HT without an in-margin tab stop = %d, want right margin 14", term.cursorX)
	}
	if _, err := term.Write([]byte("\x1b[Z")); err != nil {
		t.Fatal(err)
	}
	if term.cursorX != 0 {
		t.Fatalf("CBT without origin mode crossed the physical left edge: column = %d, want 0", term.cursorX)
	}
}

func TestTerminalResizeExtendsOnlyDefaultTabStops(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "tab-resize", Columns: 10, Rows: 3})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("\x1b[1;9H")); err != nil {
		t.Fatal(err)
	}
	if err := term.Resize(25, 3); err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("\t")); err != nil {
		t.Fatal(err)
	}
	if term.cursorX != 16 {
		t.Fatalf("new default tab stop landed at column %d, want 16", term.cursorX)
	}
	if _, err := term.Write([]byte("\x1b[3g\x1b[1;1H")); err != nil {
		t.Fatal(err)
	}
	if err := term.Resize(32, 3); err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("\t")); err != nil {
		t.Fatal(err)
	}
	if term.cursorX != 31 {
		t.Fatalf("TBC 3 did not persist after resize: cursor landed at %d, want final column 31", term.cursorX)
	}
}

func TestTerminalDECSpecialGraphicsAndSingleShift(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "dec-graphics", Columns: 24, Rows: 3})
	if err != nil {
		t.Fatal(err)
	}
	// Exercise G0 designation, G1 designation with shift-out/shift-in, and an
	// SS2 single shift. These are used by ncurses to draw legacy TUI borders.
	if _, err := term.Write([]byte("\x1b N\x1b(0lqk\x1b(B\x1b)0\x0elqk\x0f\x1b*0\x1bNqX")); err != nil {
		t.Fatal(err)
	}
	if got, want := terminalRowText(term.lines[0]), "┌─┐┌─┐─X"; got != want {
		t.Fatalf("DEC graphics translation = %q, want %q", got, want)
	}
	if term.activeGL != 0 || term.singleShift != -1 {
		t.Fatalf("character-set shifts were not consumed/restored: GL=%d single=%d", term.activeGL, term.singleShift)
	}
	if _, err := term.Write([]byte("\x1b+0\x1b|\x1b7\x1b~")); err != nil {
		t.Fatal(err)
	}
	if term.activeGR != 1 {
		t.Fatalf("LS1R selected GR%d, want G1", term.activeGR)
	}
	if _, err := term.Write([]byte("\x1b8")); err != nil {
		t.Fatal(err)
	}
	if term.activeGR != 3 {
		t.Fatalf("DECRC restored GR%d, want the saved G3", term.activeGR)
	}
	if _, err := term.Write([]byte("\x1b}")); err != nil {
		t.Fatal(err)
	}
	if term.activeGR != 2 {
		t.Fatalf("LS2R selected GR%d, want G2", term.activeGR)
	}
	if _, err := term.Write([]byte("\x1b[!p")); err != nil {
		t.Fatal(err)
	}
	if term.activeGR != 1 {
		t.Fatalf("DECSTR reset GR%d, want default G1", term.activeGR)
	}
}

func TestTerminalDECSpecialGraphicsSet(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "dec-graphics-complete-set", Columns: 40, Rows: 1})
	if err != nil {
		t.Fatal(err)
	}
	input := []byte("\x1b(0")
	for code := byte('`'); code <= '~'; code++ {
		input = append(input, code)
	}
	input = append(input, 'A') // Characters outside DEC's graphics range remain ASCII.
	if _, err := term.Write(input); err != nil {
		t.Fatal(err)
	}
	const want = "◆▒␉␌␍␊°±␤␋┘┐┌└┼⎺⎻─⎼⎽├┤┴┬│≤≥π≠£·A"
	if got := terminalRowText(term.lines[0]); got != want {
		t.Fatalf("DEC special graphics set = %q, want %q", got, want)
	}
}

func TestTerminalNationalReplacementCharacterSets(t *testing.T) {
	cases := []struct {
		name        string
		designation byte
		code        byte
		want        string
	}{
		{"United Kingdom", 'A', '#', "£"},
		{"Dutch", '4', '@', "¾"},
		{"Finnish", 'C', '[', "Ä"},
		{"Finnish alias", '5', '}', "å"},
		{"French", 'R', '~', "¨"},
		{"French alias", 'f', '#', "£"},
		{"French Canadian", 'Q', '[', "â"},
		{"French Canadian alias", '9', ']', "ê"},
		{"German", 'K', '~', "ß"},
		{"Italian", 'Y', '|', "ò"},
		{"Norwegian Danish", 'E', '[', "Æ"},
		{"Norwegian Danish alias", '6', '\\', "Ø"},
		{"Norwegian Danish alternate alias", '`', '@', "Ä"},
		{"Spanish", 'Z', '[', "¡"},
		{"Swedish", 'H', '@', "É"},
		{"Swedish alias", '7', '}', "å"},
		{"Swiss", '=', '_', "è"},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			ui := NewUI()
			term, err := ui.AddTerminal(TerminalOptions{ID: "nrcs", Columns: 8, Rows: 1})
			if err != nil {
				t.Fatal(err)
			}
			input := "\x1b[?42h\x1b(" + string(test.designation) + string(test.code)
			if _, err := term.Write([]byte(input)); err != nil {
				t.Fatal(err)
			}
			if got := terminalRowText(term.lines[0]); got != test.want {
				t.Fatalf("NRCS %q %q = %q, want %q", test.designation, test.code, got, test.want)
			}
			if !term.nationalCharsets {
				t.Fatal("DEC private mode 42 did not remain enabled")
			}
		})
	}

	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "nrcs-gating", Columns: 16, Rows: 1})
	if err != nil {
		t.Fatal(err)
	}
	// With NRCS disabled, even a national designation remains ASCII. With it
	// enabled, G1/SO and G2/SS2 both apply their designation for one glyph.
	input := "\x1b N\x1b)A\x0e#\x0f\x1b[?42h\x1b)A\x0e#\x0f\x1b*Q\x1bN["
	if _, err := term.Write([]byte(input)); err != nil {
		t.Fatal(err)
	}
	if got, want := terminalRowText(term.lines[0]), "#£â"; got != want {
		t.Fatalf("NRCS mode gating and shifts = %q, want %q", got, want)
	}
	if term.singleShift != -1 || term.activeGL != 0 {
		t.Fatalf("NRCS shift state was not consumed/restored: GL=%d single=%d", term.activeGL, term.singleShift)
	}
	if _, err := term.Write([]byte("\x1b[?42l\x1b[H\x1b[2K\x1b(A#")); err != nil {
		t.Fatal(err)
	}
	if got, want := terminalRowText(term.lines[0]), "#"; got != want {
		t.Fatalf("NRCS remained active after mode reset: got %q, want %q", got, want)
	}
	if _, err := term.Write([]byte("\x1b[?42h\x1b[!p")); err != nil {
		t.Fatal(err)
	}
	if term.nationalCharsets {
		t.Fatal("DECSTR did not reset NRCS mode")
	}
	if _, err := term.Write([]byte("\x1b[?42h\x1bc")); err != nil {
		t.Fatal(err)
	}
	if term.nationalCharsets {
		t.Fatal("RIS did not reset NRCS mode")
	}
}

func TestTerminalMultiIntermediateCharacterSetDesignations(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "nrcs-extended", Columns: 16, Rows: 2})
	if err != nil {
		t.Fatal(err)
	}
	// The designation bytes are deliberately split across writes. This is the
	// ISO-2022 form ESC ( % 6, which the ANSI parser's one-intermediate Cmd
	// cannot represent on its own.
	for _, b := range []byte("\x1b[?42h\x1b(%6[") {
		if _, err := term.Write([]byte{b}); err != nil {
			t.Fatal(err)
		}
	}
	if got := terminalRowText(term.lines[0]); got != "Ã" {
		t.Fatalf("Portuguese multi-intermediate G0 = %q, want Ã", got)
	}
	if term.charsetExtensions[0] != "%6" {
		t.Fatalf("G0 designation = %q, want %%6", term.charsetExtensions[0])
	}
	term.saveDECCursor()
	if _, err := term.Write([]byte("\x1b)%2\x0e[")); err != nil {
		t.Fatal(err)
	}
	if got := terminalRowText(term.lines[0]); got != "ÃŞ" {
		t.Fatalf("Turkish multi-intermediate G1 = %q, want ÃŞ", got)
	}
	term.restoreDECCursor()
	if term.charsetExtensions[0] != "%6" || term.charsetExtensions[1] != "" {
		t.Fatalf("DECRC did not restore extended designations: G0=%q G1=%q", term.charsetExtensions[0], term.charsetExtensions[1])
	}
	if _, err := term.Write([]byte("\x1b[H\x1b[2K\x1b(0lqk")); err != nil {
		t.Fatal(err)
	}
	if got := terminalRowText(term.lines[0]); got != "┌─┐" {
		t.Fatalf("standard SCS after extended designation = %q, want ┌─┐", got)
	}
}

func TestTerminalDECSTBMInvalidAndOriginHomeBehavior(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "decstbm-home", Columns: 10, Rows: 5})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("\x1b[?69h\x1b[3;8s\x1b[2;4r")); err != nil {
		t.Fatal(err)
	}
	if term.marginTop != 1 || term.marginBottom != 3 || term.cursorX != 0 || term.cursorY != 0 {
		t.Fatalf("DECSTBM without origin mode: margins=%d..%d cursor=%d,%d", term.marginTop, term.marginBottom, term.cursorX, term.cursorY)
	}
	if _, err := term.Write([]byte("\x1b[5;5H\x1b[4;4r")); err != nil {
		t.Fatal(err)
	}
	if term.marginTop != 1 || term.marginBottom != 3 || term.cursorX != 4 || term.cursorY != 4 {
		t.Fatalf("invalid DECSTBM changed state: margins=%d..%d cursor=%d,%d",
			term.marginTop, term.marginBottom, term.cursorX, term.cursorY)
	}
	if _, err := term.Write([]byte("\x1b[?6h\x1b[2;4r")); err != nil {
		t.Fatal(err)
	}
	if term.cursorX != 2 || term.cursorY != 1 {
		t.Fatalf("DECSTBM with origin mode did not home to margin: cursor=%d,%d, want 2,1", term.cursorX, term.cursorY)
	}
	if _, err := term.Write([]byte("\x1b[0;0r")); err != nil {
		t.Fatal(err)
	}
	if term.marginTop != 0 || term.marginBottom != term.rows-1 || term.cursorX != 2 || term.cursorY != 0 {
		t.Fatalf("zero DECSTBM reset/home state: margins=%d..%d cursor=%d,%d",
			term.marginTop, term.marginBottom, term.cursorX, term.cursorY)
	}
}

func TestTerminalFullScreenMarginsPreserveMainScreenScrollback(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "full-screen-margin-scrollback", Columns: 8, Rows: 2, Scrollback: 8})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("A\r\nB\x1b[1;2r\x1b[2;1H\n")); err != nil {
		t.Fatal(err)
	}
	if len(term.lines) != 3 || term.screenTop() != 1 || term.cursorY != 2 {
		t.Fatalf("full-screen DECSTBM did not append scrollback: lines=%d screenTop=%d cursorY=%d",
			len(term.lines), term.screenTop(), term.cursorY)
	}
	if got := terminalFixedRowText(term.lines[1], term.columns); !strings.HasPrefix(got, "B") {
		t.Fatalf("scrollback append lost the previous bottom row: %q", got)
	}
}

func TestTerminalRelativeVerticalMovementUsesMarginsWithoutOriginMode(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "relative-margin-motion", Columns: 12, Rows: 5})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("\x1b[2;4r")); err != nil {
		t.Fatal(err)
	}
	if term.originMode {
		t.Fatal("test requires origin mode to remain disabled")
	}

	cases := []struct {
		name string
		seq  string
		want int
	}{
		{name: "CUU stops at top margin", seq: "\x1b[3;1H\x1b[99A", want: 1},
		{name: "CUU above margin stops at screen top", seq: "\x1b[1;1H\x1b[99A", want: 0},
		{name: "CUU below region still stops at top margin", seq: "\x1b[5;1H\x1b[99A", want: 1},
		{name: "CUD above region still stops at bottom margin", seq: "\x1b[1;1H\x1b[99B", want: 3},
		{name: "CUD stops at bottom margin", seq: "\x1b[3;1H\x1b[99B", want: 3},
		{name: "CUD below margin stops at screen bottom", seq: "\x1b[5;1H\x1b[99B", want: 4},
		{name: "CNL stops at bottom margin", seq: "\x1b[3;1H\x1b[99E", want: 3},
		{name: "CPL stops at top margin", seq: "\x1b[3;1H\x1b[99F", want: 1},
		{name: "VPR stops at bottom margin", seq: "\x1b[3;1H\x1b[99e", want: 3},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := term.Write([]byte(tc.seq)); err != nil {
				t.Fatal(err)
			}
			if term.cursorY != tc.want {
				t.Fatalf("cursor row = %d, want %d", term.cursorY, tc.want)
			}
		})
	}
}

func TestTerminalC1IndexControls(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "c1-index", Columns: 8, Rows: 3})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("\x1b MA\x85B\x84C")); err != nil {
		t.Fatal(err)
	}
	if got := terminalRowText(term.lines[0]); got != "A" {
		t.Fatalf("NEL row 0 = %q, want A", got)
	}
	if got := terminalRowText(term.lines[1]); got != "B" {
		t.Fatalf("IND row 1 = %q, want B", got)
	}
	if got := terminalRowText(term.lines[2]); got != "C" {
		t.Fatalf("IND row 2 = %q, want C", got)
	}
}

func TestTerminalC1SingleShiftHonorsConformanceLevel(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "c1-single-shift-level", Columns: 12, Rows: 2})
	if err != nil {
		t.Fatal(err)
	}

	// VT100 conformance level 1 has no G2/G3 single-shift controls. The 8-bit
	// forms must follow the same level restriction as ESC N and ESC O.
	if _, err := term.Write([]byte("\x1b*0\x8eq\x8fX")); err != nil {
		t.Fatal(err)
	}
	if got := terminalRowText(term.lines[0]); got != "qX" || term.singleShift != -1 {
		t.Fatalf("level 1 accepted C1 SS2/SS3: text=%q single=%d", got, term.singleShift)
	}

	if _, err := term.Write([]byte("\x1b M\x8eq\x8fX")); err != nil {
		t.Fatal(err)
	}
	if got := terminalRowText(term.lines[0]); got != "qX─X" || term.singleShift != -1 {
		t.Fatalf("level 2 C1 SS2/SS3 handling = text %q single %d, want qX─X and consumed shift", got, term.singleShift)
	}
}

func TestTerminalEightBitControlsRespectConformanceLevel(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "c1-conformance", Columns: 20, Rows: 5})
	if err != nil {
		t.Fatal(err)
	}

	// Level 1 is the 7-bit VT100 repertoire: raw C1 controls must not change
	// cursor state or start CSI sequences. Their following bytes remain data.
	if _, err := term.Write([]byte("A\x85B\x9b2;3HX")); err != nil {
		t.Fatal(err)
	}
	if term.cursorY != 0 || term.cursorX != 7 {
		t.Fatalf("level 1 executed 8-bit controls: cursor=(%d,%d), want (7,0)", term.cursorX, term.cursorY)
	}
	if got, want := terminalFixedRowText(term.lines[0], term.columns)[:7], "AB2;3HX"; got != want {
		t.Fatalf("level 1 raw C1 payload = %q, want %q", got, want)
	}

	// A UTF-8 continuation byte in the C1 range is still part of its rune.
	if _, err := term.Write([]byte{0xc3}); err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte{0x9b}); err != nil {
		t.Fatal(err)
	}
	if got := term.lines[0][7].text; got != "Û" || term.cursorX != 8 {
		t.Fatalf("level 1 UTF-8 character containing C1 continuation = %q, cursor %d; want Û at cell 7 and cursor 8", got, term.cursorX)
	}

	// Level 2 accepts the 8-bit forms regardless of whether outgoing replies
	// were switched to 8-bit with S8C1T.
	if _, err := term.Write([]byte("\x1b M\x9b2;3HX")); err != nil {
		t.Fatal(err)
	}
	if term.cursorY != 1 || term.cursorX != 3 || term.lines[1][2].text != "X" {
		t.Fatalf("level 2 did not execute 8-bit CSI: cursor=(%d,%d), cell=%q", term.cursorX, term.cursorY, term.lines[1][2].text)
	}
}

func TestTerminalEightBitStringIntroducersRespectConformanceLevel(t *testing.T) {
	var titles, responses []string
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{
		ID: "c1-strings", Columns: 32, Rows: 4,
		OnTitle:    func(title string) { titles = append(titles, title) },
		OnResponse: func(response string) { responses = append(responses, response) },
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := term.Write([]byte("\x9d2;ignored\a\x90$q\"p\x9c")); err != nil {
		t.Fatal(err)
	}
	if len(titles) != 0 || len(responses) != 0 {
		t.Fatalf("level 1 recognized 8-bit string controls: titles=%#v responses=%#v", titles, responses)
	}
	if _, err := term.Write([]byte("\x1b]2;before\x9c-after\a")); err != nil {
		t.Fatal(err)
	}
	if want := []string{"before-after"}; !reflect.DeepEqual(titles, want) {
		t.Fatalf("level 1 accepted 8-bit ST inside OSC: titles=%#v, want %#v", titles, want)
	}

	if _, err := term.Write([]byte("\x1b M\x9d2;accepted\a\x90$q\"p\x9c")); err != nil {
		t.Fatal(err)
	}
	if want := []string{"before-after", "accepted"}; !reflect.DeepEqual(titles, want) {
		t.Fatalf("level 2 8-bit OSC titles = %#v, want %#v", titles, want)
	}
	if want := []string{"\x1bP1$r62;1\"p\x1b\\"}; !reflect.DeepEqual(responses, want) {
		t.Fatalf("level 2 8-bit DCS responses = %#v, want %#v", responses, want)
	}
}

func TestTerminalC1TabAndPartialLineControls(t *testing.T) {
	t.Run("horizontal tabulation with justification", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			code string
		}{
			{name: "C1", code: "\x89"},
			{name: "7-bit", code: "\x1bI"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				ui := NewUI()
				term, err := ui.AddTerminal(TerminalOptions{ID: "htj-" + tc.name, Columns: 12, Rows: 3})
				if err != nil {
					t.Fatal(err)
				}
				level := ""
				if tc.name == "C1" {
					level = "\x1b M"
				}
				if _, err := term.Write([]byte(level + "\x1b[3g\x1b[1;9H\x1bH\x1b[1;1Habcd\x1b[1;5H" + tc.code)); err != nil {
					t.Fatal(err)
				}
				if got := terminalFixedRowText(term.lines[0], term.columns); got != "    abcd    " {
					t.Fatalf("HTJ row = %q, want text shifted to the next tab stop", got)
				}
				if term.cursorX != 8 {
					t.Fatalf("HTJ cursor column = %d, want 8", term.cursorX)
				}
			})
		}
	})

	t.Run("vertical tab stops", func(t *testing.T) {
		ui := NewUI()
		term, err := ui.AddTerminal(TerminalOptions{ID: "vertical-tabs", Columns: 12, Rows: 6})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := term.Write([]byte("\x1b M\x1b[3;1H\x8a\x1b[1;4H\v")); err != nil {
			t.Fatal(err)
		}
		if term.cursorY != 2 || term.cursorX != 3 {
			t.Fatalf("VT did not reach the configured vertical stop: cursor=%d,%d", term.cursorX, term.cursorY)
		}
		if _, err := term.Write([]byte("\x1b[5;1H\x1bJ\x1b[3;2H\x1b[1Y")); err != nil {
			t.Fatal(err)
		}
		if term.cursorY != 4 || term.cursorX != 1 {
			t.Fatalf("CVT did not reach the next vertical stop: cursor=%d,%d", term.cursorX, term.cursorY)
		}
		if _, err := term.Write([]byte("\x1b[6;1H\x1b[1W\x1b[5;2H\x1b[1Y")); err != nil {
			t.Fatal(err)
		}
		if term.cursorY != 5 || term.cursorX != 1 {
			t.Fatalf("CTC did not set the vertical stop: cursor=%d,%d", term.cursorX, term.cursorY)
		}
		if _, err := term.Write([]byte("\x1b[4g\x1b[3;2H\x1b[1Y")); err != nil {
			t.Fatal(err)
		}
		if term.cursorY != 2 {
			t.Fatalf("TBC 4 did not clear vertical stops: CVT moved to row=%d, want it to remain on row 2", term.cursorY)
		}
		if _, err := term.Write([]byte("\x1b[2;1H\x1b[1W\x1b[5;1H\x1b[1W\x1b[2;1H\x1b[3W")); err != nil {
			t.Fatal(err)
		}
		if term.verticalTabStops[1] || !term.verticalTabStops[4] {
			t.Fatalf("CTC 3 did not clear only the active line stop: %#v", term.verticalTabStops)
		}
		if _, err := term.Write([]byte("\x1b[6W")); err != nil {
			t.Fatal(err)
		}
		if len(term.verticalTabStops) != 0 {
			t.Fatalf("CTC 6 did not clear all line stops: %#v", term.verticalTabStops)
		}
	})

	t.Run("horizontal tabulation control defaults and clearing", func(t *testing.T) {
		ui := NewUI()
		term, err := ui.AddTerminal(TerminalOptions{ID: "horizontal-tab-controls", Columns: 12, Rows: 3})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := term.Write([]byte("\x1b[3g\x1b[1;4H\x1b[W")); err != nil {
			t.Fatal(err)
		}
		if !term.tabStops[3] {
			t.Fatal("parameterless CTC did not set a horizontal tab stop at the cursor")
		}
		if _, err := term.Write([]byte("\x1b[2g")); err != nil {
			t.Fatal(err)
		}
		if term.tabStops[3] {
			t.Fatal("TBC 2 did not clear horizontal tab stops")
		}
	})

	t.Run("TBC 5 clears horizontal and vertical stops", func(t *testing.T) {
		ui := NewUI()
		term, err := ui.AddTerminal(TerminalOptions{ID: "clear-all-tabs", Columns: 12, Rows: 6})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := term.Write([]byte("\x1b[3g\x1b[1;5H\x1bH\x1b[2;1H\x1bJ")); err != nil {
			t.Fatal(err)
		}
		if !term.tabStops[4] || !term.verticalTabStops[1] {
			t.Fatalf("test setup did not create both stop types: horizontal=%v vertical=%v", term.tabStops, term.verticalTabStops)
		}
		if _, err := term.Write([]byte("\x1b[5g")); err != nil {
			t.Fatal(err)
		}
		if len(term.tabStops) != 0 || len(term.verticalTabStops) != 0 || term.defaultTabStops {
			t.Fatalf("TBC 5 left stops behind: horizontal=%v vertical=%v defaults=%t", term.tabStops, term.verticalTabStops, term.defaultTabStops)
		}
	})

	t.Run("TSM scopes character stops to the active line or all lines", func(t *testing.T) {
		ui := NewUI()
		term, err := ui.AddTerminal(TerminalOptions{ID: "tab-stop-mode", Columns: 12, Rows: 3})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := term.Write([]byte("\x1b[3g\x1b[1;3H\x1bH\x1b[18l\x1b[1;3H\x1b[2g\x1b[1;5H\x1bH")); err != nil {
			t.Fatal(err)
		}
		if !term.lineTabStops[0][4] || term.lineTabStops[1][4] || term.lineTabStops[0][2] || !term.lineTabStops[1][2] {
			t.Fatalf("TSM SINGLE did not set only the active line: %#v", term.lineTabStops)
		}
		if _, err := term.Write([]byte("\x1b[1;1H\x1b[I")); err != nil {
			t.Fatal(err)
		}
		if term.cursorX != 4 {
			t.Fatalf("HT did not use row 1's local tab stop in TSM SINGLE: cursor column=%d", term.cursorX)
		}
		if _, err := term.Write([]byte("\x1b[2;1H\x1b[I")); err != nil {
			t.Fatal(err)
		}
		if term.cursorX != 2 {
			t.Fatalf("HT did not preserve row 2's tab stop after row 1 TBC 2: cursor column=%d", term.cursorX)
		}
		if _, err := term.Write([]byte("\x1b[1;5H\x1b[4W")); err != nil {
			t.Fatal(err)
		}
		if len(term.lineTabStops[0]) != 0 || !term.lineTabStops[1][2] {
			t.Fatalf("CTC 4 did not clear only the active line: %#v", term.lineTabStops)
		}
		if _, err := term.Write([]byte("\x1b[2;7H\x1bH\x1b[2;1H\x1b[L")); err != nil {
			t.Fatal(err)
		}
		if !term.lineTabStops[2][6] || term.lineTabStops[1][6] {
			t.Fatalf("IL did not move line-scoped tab stops with their line: %#v", term.lineTabStops)
		}
		if _, err := term.Write([]byte("\x1b[?1049h\x1b[?1049l")); err != nil {
			t.Fatal(err)
		}
		if !term.lineTabStops[2][6] {
			t.Fatalf("alternate-screen swap lost main-screen tab stops: %#v", term.lineTabStops)
		}
		if err := term.Resize(14, 4); err != nil {
			t.Fatal(err)
		}
		if len(term.lineTabStops) != len(term.lines) || !term.lineTabStops[2][6] {
			t.Fatalf("resize lost or misaligned line-scoped tab stops: lines=%d stops=%#v", len(term.lines), term.lineTabStops)
		}
		if _, err := term.Write([]byte("\x1b[18h\x1b[1;5H\x1b[0W")); err != nil {
			t.Fatal(err)
		}
		for row, stops := range term.lineTabStops {
			if !stops[4] {
				t.Fatalf("CTC 0 in TSM MULTIPLE did not set column 4 on row %d: %#v", row, term.lineTabStops)
			}
		}
		if _, err := term.Write([]byte("\x1b[1;5H\x1b[5W")); err != nil {
			t.Fatal(err)
		}
		for row, stops := range term.lineTabStops {
			if len(stops) != 0 {
				t.Fatalf("CTC 5 left a horizontal stop on row %d: %#v", row, term.lineTabStops)
			}
		}
		if _, err := term.Write([]byte("\x1b[1;5H\x1b[W\x1b[0g")); err != nil {
			t.Fatal(err)
		}
		for row, stops := range term.lineTabStops {
			if stops[4] {
				t.Fatalf("TBC 0 in TSM MULTIPLE left column 4 set on row %d: %#v", row, term.lineTabStops)
			}
		}
	})

	t.Run("TSM line stops move with IL but not ordinary scrolling", func(t *testing.T) {
		ui := NewUI()
		term, err := ui.AddTerminal(TerminalOptions{ID: "tab-stop-line-edit", Columns: 12, Rows: 4})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := term.Write([]byte("\x1b[3g\x1b[18l\x1b[1;3H\x1bH\x1b[2;5H\x1bH\x1b[3;7H\x1bH\x1b[4;9H\x1bH\x1b[1;1H\x1b[S")); err != nil {
			t.Fatal(err)
		}
		for row, column := range []int{2, 4, 6, 8} {
			if !term.lineTabStops[row][column] {
				t.Fatalf("SU moved the stop on row %d: %#v", row, term.lineTabStops)
			}
		}
		if _, err := term.Write([]byte("\x1b[1;1H\x1b[L")); err != nil {
			t.Fatal(err)
		}
		if len(term.lineTabStops[0]) != 0 {
			t.Fatalf("IL did not clear the newly inserted line's stops: %#v", term.lineTabStops)
		}
		for row, column := range []int{2, 4, 6} {
			if !term.lineTabStops[row+1][column] {
				t.Fatalf("IL failed to shift row %d's stop to row %d: %#v", row, row+1, term.lineTabStops)
			}
		}
	})

	t.Run("TSM line stops move with DL but not scroll-down controls", func(t *testing.T) {
		newTerminal := func(id string) *Terminal {
			t.Helper()
			ui := NewUI()
			term, err := ui.AddTerminal(TerminalOptions{ID: id, Columns: 12, Rows: 4})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := term.Write([]byte("\x1b[3g\x1b[18l\x1b[1;3H\x1bH\x1b[2;5H\x1bH\x1b[3;7H\x1bH\x1b[4;9H\x1bH")); err != nil {
				t.Fatal(err)
			}
			return term
		}
		assertStops := func(t *testing.T, term *Terminal, want []int) {
			t.Helper()
			for row, column := range want {
				if column < 0 {
					if len(term.lineTabStops[row]) != 0 {
						t.Fatalf("row %d should have no tab stops, got %#v", row, term.lineTabStops[row])
					}
				} else if len(term.lineTabStops[row]) != 1 || !term.lineTabStops[row][column] {
					t.Fatalf("row %d tab stops = %#v, want only column %d", row, term.lineTabStops[row], column)
				}
			}
		}

		t.Run("DL shifts stops and clears inserted rows", func(t *testing.T) {
			term := newTerminal("tab-stop-delete-line")
			if _, err := term.Write([]byte("\x1b[1;1H\x1b[M")); err != nil {
				t.Fatal(err)
			}
			assertStops(t, term, []int{4, 6, 8, -1})
		})

		ordinaryScrolls := []struct {
			name     string
			position string
			sequence string
		}{
			{name: "scroll down CSI T", position: "\x1b[1;1H", sequence: "\x1b[T"},
			{name: "scroll down CSI caret", position: "\x1b[1;1H", sequence: "\x1b[^"},
			{name: "scroll up CSI S", position: "\x1b[1;1H", sequence: "\x1b[S"},
			{name: "line feed", position: "\x1b[4;1H", sequence: "\n"},
			{name: "index", position: "\x1b[4;1H", sequence: "\x1bD"},
			{name: "reverse index", position: "\x1b[1;1H", sequence: "\x1bM"},
		}
		for _, scroll := range ordinaryScrolls {
			t.Run(scroll.name, func(t *testing.T) {
				term := newTerminal("tab-stop-scroll-down")
				if _, err := term.Write([]byte(scroll.position + scroll.sequence)); err != nil {
					t.Fatal(err)
				}
				assertStops(t, term, []int{2, 4, 6, 8})
			})
		}
	})

	t.Run("partial line rendering state", func(t *testing.T) {
		ui := NewUI()
		term, err := ui.AddTerminal(TerminalOptions{ID: "partial-line", Bounds: Rect{W: 240, H: 100}, Columns: 12, Rows: 3})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := term.Write([]byte("\x1b MA\x8bB\x8cC\x1bKD\x1bLE\x1bK\x1b7\x1bL\x1b8F")); err != nil {
			t.Fatal(err)
		}
		want := []int8{0, 1, 0, 1, 0, 1}
		for column, offset := range want {
			if got := term.lines[0][column].partialLine; got != offset {
				t.Fatalf("cell %d partial-line offset = %d, want %d", column, got, offset)
			}
		}
		gpu := &terminalRecordingGPU{recordingGPU: &recordingGPU{width: 240, height: 100, scale: 1, opacity: 1}}
		renderer, err := newGPURenderer(240, 100, 1, NeutralDark(), gpu)
		if err != nil {
			t.Fatal(err)
		}
		defer renderer.Close()
		term.paint(renderer, Rect{W: 240, H: 100})
		fontSizesByLabel, yByLabel := make(map[string]float64), make(map[string]float64)
		for i, label := range gpu.labels {
			fontSizesByLabel[label] = gpu.fontSizes[i]
			yByLabel[label] = gpu.textAreas[i].Y
		}
		if fontSizesByLabel["B"] >= fontSizesByLabel["A"] || yByLabel["B"] <= yByLabel["A"] {
			t.Fatalf("PLD was not rendered as a downshifted partial line: A=(size %.1f,y %.1f) B=(size %.1f,y %.1f)",
				fontSizesByLabel["A"], yByLabel["A"], fontSizesByLabel["B"], yByLabel["B"])
		}
		if fontSizesByLabel["F"] >= fontSizesByLabel["A"] || yByLabel["F"] <= yByLabel["A"] {
			t.Fatalf("DECRC did not restore partial-line rendering: A=(size %.1f,y %.1f) F=(size %.1f,y %.1f)",
				fontSizesByLabel["A"], yByLabel["A"], fontSizesByLabel["F"], yByLabel["F"])
		}
	})
}

func TestTerminalDECAlignmentPatternFillsOnlyVisibleScreen(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "decaln", Columns: 10, Rows: 2, Scrollback: 8})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("history\r\nx\r\n\x1b#8")); err != nil {
		t.Fatal(err)
	}
	if got := terminalRowText(term.lines[0]); got != "history" {
		t.Fatalf("DECALN changed scrollback row: %q", got)
	}
	for row := term.screenTop(); row <= term.screenBottom(); row++ {
		if got := terminalRowText(term.lines[row]); got != "EEEEEEEEEE" {
			t.Fatalf("DECALN row %d = %q, want ten E cells", row, got)
		}
		if got := term.lineFormatAt(row); got != terminalLineSingle {
			t.Fatalf("DECALN row %d line format = %d, want single width", row, got)
		}
	}
}

func TestTerminalDECLineFormatsRenderAndFollowRows(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{
		ID: "dec-line-formats", Bounds: Rect{W: 240, H: 100}, Columns: 12, Rows: 4, FontSize: 10,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("\x1b#6AB\r\n\x1b#3T\r\n\x1b#4B\r\nD")); err != nil {
		t.Fatal(err)
	}
	wantFormats := []terminalLineFormat{
		terminalLineDoubleWidth, terminalLineDoubleHeightTop, terminalLineDoubleHeightBottom, terminalLineSingle,
	}
	if !reflect.DeepEqual(term.lineFormats[:4], wantFormats) {
		t.Fatalf("DEC line formats = %v, want %v", term.lineFormats[:4], wantFormats)
	}
	if term.cursorX != 1 || term.cursorY != 3 {
		t.Fatalf("cursor after DEC line formats = (%d,%d), want (1,3)", term.cursorX, term.cursorY)
	}

	gpu := &terminalRecordingGPU{recordingGPU: &recordingGPU{width: 240, height: 100, scale: 1, opacity: 1}}
	renderer, err := newGPURenderer(240, 100, 1, NeutralDark(), gpu)
	if err != nil {
		t.Fatal(err)
	}
	defer renderer.Close()
	term.paint(renderer, Rect{W: 240, H: 100})
	areas, sizes := make(map[string]Rect), make(map[string]float64)
	for i, label := range gpu.labels {
		if label == "B" && gpu.textAreas[i].Y == 8 {
			areas["double-width-B"] = gpu.textAreas[i]
		} else {
			areas[label], sizes[label] = gpu.textAreas[i], gpu.fontSizes[i]
		}
	}
	if got, want := areas["double-width-B"].X-areas["A"].X, 2*term.cellW; got != want {
		t.Fatalf("double-width glyph advance = %.1f, want %.1f", got, want)
	}
	if sizes["T"] != 2*term.font || sizes["B"] != 2*term.font {
		t.Fatalf("double-height font sizes: top=%.1f bottom=%.1f, want %.1f", sizes["T"], sizes["B"], 2*term.font)
	}
	if len(gpu.clipRects) != 2 || gpu.clipRects[0].Y != 8+term.lineH || gpu.clipRects[1].Y != 8+2*term.lineH {
		t.Fatalf("double-height row clips = %v, want clips at top and bottom rows", gpu.clipRects)
	}

	if _, err := term.Write([]byte("\x1b[1S")); err != nil {
		t.Fatal(err)
	}
	wantFormats = []terminalLineFormat{
		terminalLineDoubleHeightTop, terminalLineDoubleHeightBottom, terminalLineSingle, terminalLineSingle,
	}
	if !reflect.DeepEqual(term.lineFormats[:4], wantFormats) {
		t.Fatalf("line formats after scroll up = %v, want %v", term.lineFormats[:4], wantFormats)
	}
	if err := term.Resize(16, 4); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(term.lineFormats[:4], wantFormats) {
		t.Fatalf("resize changed DEC line formats = %v, want %v", term.lineFormats[:4], wantFormats)
	}

	if _, err := term.Write([]byte("\x1b[?1049h\x1b#6X")); err != nil {
		t.Fatal(err)
	}
	if term.lineFormatAt(0) != terminalLineDoubleWidth {
		t.Fatalf("alternate-screen line format = %d, want double width", term.lineFormatAt(0))
	}
	if _, err := term.Write([]byte("\x1b[?1049l")); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(term.lineFormats[:4], wantFormats) {
		t.Fatalf("main-screen line formats after alternate-screen restore = %v, want %v", term.lineFormats[:4], wantFormats)
	}
}

func TestTerminalDECLineFormatConstrainsCursorToHalfWidth(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "dec-line-cursor", Columns: 12, Rows: 2})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("\x1b#6\x1b[1;12H")); err != nil {
		t.Fatal(err)
	}
	if term.cursorX != 5 || term.cursorY != 0 {
		t.Fatalf("CUP on a double-width row moved cursor to (%d,%d), want last half-width cell (5,0)", term.cursorX, term.cursorY)
	}
	if _, err := term.Write([]byte("\x1b[6C")); err != nil {
		t.Fatal(err)
	}
	if term.cursorX != 5 {
		t.Fatalf("CUF crossed the double-width row boundary: column=%d, want 5", term.cursorX)
	}
	if _, err := term.Write([]byte("\x1b[6D")); err != nil {
		t.Fatal(err)
	}
	if term.cursorX != 0 {
		t.Fatalf("CUB crossed the double-width row boundary: column=%d, want 0", term.cursorX)
	}
}

func TestTerminalCursorStyleControl(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "cursor-style", Columns: 24, Rows: 3})
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		sequence string
		want     int
	}{
		{"\x1b[2 q", 2},
		{"\x1b[4 q", 4},
		{"\x1b[6 q", 6},
		{"\x1b[0 q", 1},
		{"\x1b[7 q", 0},
	} {
		if _, err := term.Write([]byte(test.sequence)); err != nil {
			t.Fatal(err)
		}
		if term.cursorStyle != test.want {
			t.Fatalf("DECSCUSR %q set style %d, want %d", test.sequence, term.cursorStyle, test.want)
		}
	}
	if _, err := term.Write([]byte("\x1b[99 q")); err != nil {
		t.Fatal(err)
	}
	if term.cursorStyle != 0 {
		t.Fatalf("invalid DECSCUSR changed the style to %d, want the configured initial style", term.cursorStyle)
	}
	if !terminalCursorBlinkVisible(1, 0, 0) || terminalCursorBlinkVisible(1, 0, .5) ||
		!terminalCursorBlinkVisible(2, 0, .5) || !terminalCursorBlinkVisible(0, 0, .5) {
		t.Fatal("DECSCUSR blinking and steady styles do not follow their visibility phases")
	}
	term.cursorStyle = 1
	ui.AnimationTime = 0
	if term.stepBlink(ui, term.root) {
		t.Fatal("first cursor blink update should establish its phase")
	}
	ui.AnimationTime = .5
	if !term.stepBlink(ui, term.root) {
		t.Fatal("cursor blink phase change should request a repaint")
	}
}

func TestTerminalCursorBlinkPrivateModeAndTerminfoSequences(t *testing.T) {
	var responses []string
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "cursor-blink-mode", Columns: 24, Rows: 3, OnResponse: func(value string) { responses = append(responses, value) }})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("\x1b[?12l\x1b[?25h")); err != nil {
		t.Fatal(err)
	}
	if term.cursorBlinkOverride != -1 || !term.showCur || terminalCursorIsBlinking(1, term.cursorBlinkOverride) {
		t.Fatalf("terminfo cnorm did not force a visible steady cursor: override=%d visible=%t", term.cursorBlinkOverride, term.showCur)
	}
	if _, err := term.Write([]byte("\x1b[?12;25$p")); err != nil {
		t.Fatal(err)
	}
	if want := []string{"\x1b[?12;2$y", "\x1b[?25;1$y"}; !reflect.DeepEqual(responses, want) {
		t.Fatalf("DECRQM cursor mode replies = %#v, want %#v", responses, want)
	}
	if _, err := term.Write([]byte("\x1b[?12h")); err != nil {
		t.Fatal(err)
	}
	if !term.privateModeEnabled(12) || !terminalCursorIsBlinking(2, term.cursorBlinkOverride) ||
		terminalCursorBlinkVisible(2, term.cursorBlinkOverride, .5) {
		t.Fatal("DECTCEM blink mode did not force the cursor to blink independently of its shape")
	}
	ui.AnimationTime = 0
	if term.stepBlink(ui, term.root) {
		t.Fatal("first DEC cursor-blink update should establish its phase")
	}
	ui.AnimationTime = .5
	if !term.stepBlink(ui, term.root) {
		t.Fatal("DEC cursor-blink phase change should request a repaint")
	}
	if _, err := term.Write([]byte("\x1b[?12l\x1b7\x1b[?12h\x1b8")); err != nil {
		t.Fatal(err)
	}
	if term.cursorBlinkOverride != -1 || terminalCursorIsBlinking(1, term.cursorBlinkOverride) {
		t.Fatal("DECSC/DECRC did not restore the cursor blink mode")
	}
	if _, err := term.Write([]byte("\x1b[!p")); err != nil {
		t.Fatal(err)
	}
	if term.cursorBlinkOverride != 0 {
		t.Fatalf("DECSTR left cursor blink override %d, want DECSCUSR-controlled default", term.cursorBlinkOverride)
	}
}

func TestTerminalFocusReportingMode(t *testing.T) {
	var sent []string
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{
		ID: "focus-reporting", Bounds: Rect{W: 320, H: 100}, Columns: 24, Rows: 4,
		OnInput: func(value string) { sent = append(sent, value) },
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := ui.Add(&Widget{ID: "other-focus-target", Kind: ButtonKind}); err != nil {
		t.Fatal(err)
	}
	if !ui.FocusWidget(term.Root().ID) {
		t.Fatal("could not focus terminal")
	}
	if _, err := term.Write([]byte("\x1b[?1004h")); err != nil {
		t.Fatal(err)
	}
	if _, known := term.privateModeState(1004); !term.focusReporting || !known {
		t.Fatal("DECSET 1004 did not enable a reportable focus mode")
	}
	ui.SetWindowFocused(false)
	ui.SetWindowFocused(true)
	if !reflect.DeepEqual(sent, []string{"\x1b[O", "\x1b[I"}) {
		t.Fatalf("native window focus reports = %#v, want [ESC [ O, ESC [ I]", sent)
	}
	if !ui.FocusWidget("other-focus-target") || !reflect.DeepEqual(sent, []string{"\x1b[O", "\x1b[I", "\x1b[O"}) {
		t.Fatalf("widget focus-out report = %#v, want [ESC [ O, ESC [ I, ESC [ O]", sent)
	}
	if !ui.FocusWidget(term.Root().ID) || !reflect.DeepEqual(sent, []string{"\x1b[O", "\x1b[I", "\x1b[O", "\x1b[I"}) {
		t.Fatalf("widget focus-in report = %#v, want [ESC [ O, ESC [ I, ESC [ O, ESC [ I]", sent)
	}
	if _, err := term.Write([]byte("\x1b[?1004l")); err != nil {
		t.Fatal(err)
	}
	if !ui.FocusWidget("other-focus-target") || !reflect.DeepEqual(sent, []string{"\x1b[O", "\x1b[I", "\x1b[O", "\x1b[I"}) {
		t.Fatalf("focus reporting continued after DECRST 1004: %#v", sent)
	}
}

func TestTerminalMetaHighBitMode(t *testing.T) {
	var sent, responses []string
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{
		ID: "meta-high-bit", Bounds: Rect{W: 320, H: 100}, Columns: 24, Rows: 4,
		OnInput:    func(value string) { sent = append(sent, value) },
		OnResponse: func(value string) { responses = append(responses, value) },
	})
	if err != nil {
		t.Fatal(err)
	}

	term.textInput(ui, term.Root(), "a", Modifiers{Alt: true})
	if got := sent[len(sent)-1]; got != "\x1ba" {
		t.Fatalf("Alt+a with mode disabled = %q, want ESC+a", got)
	}

	if _, err := term.Write([]byte("\x1b[?1034h")); err != nil {
		t.Fatal(err)
	}
	if _, known := term.privateModeState(1034); !term.metaHighBit || !known {
		t.Fatal("DECSET 1034 did not enable a reportable Meta-high-bit mode")
	}
	if _, err := term.Write([]byte("\x1b[?1034$p")); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(responses, []string{"\x1b[?1034;1$y"}) {
		t.Fatalf("DECRQM mode 1034 response = %#v, want enabled status", responses)
	}
	term.textInput(ui, term.Root(), "aZ", Modifiers{Alt: true})
	if got := sent[len(sent)-1]; got != "\xe1\xda" {
		t.Fatalf("Alt+ASCII with mode enabled = % x, want e1 da", []byte(got))
	}
	term.textInput(ui, term.Root(), "é", Modifiers{Meta: true})
	if got := sent[len(sent)-1]; got != "\x1bé" {
		t.Fatalf("Meta+UTF-8 with mode enabled = % x, want ESC-prefixed UTF-8", []byte(got))
	}
	term.textInput(ui, term.Root(), "a", Modifiers{})
	if got := sent[len(sent)-1]; got != "a" {
		t.Fatalf("unmodified ASCII with mode enabled = %q, want a", got)
	}

	if _, err := term.Write([]byte("\x1b[?1034l")); err != nil {
		t.Fatal(err)
	}
	if term.metaHighBit {
		t.Fatal("DECRST 1034 left Meta-high-bit mode enabled")
	}
	if _, err := term.Write([]byte("\x1b[?1034$p")); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(responses, []string{"\x1b[?1034;1$y", "\x1b[?1034;2$y"}) {
		t.Fatalf("DECRQM mode 1034 after reset = %#v, want reset status", responses)
	}
	term.textInput(ui, term.Root(), "a", Modifiers{Meta: true})
	if got := sent[len(sent)-1]; got != "\x1ba" {
		t.Fatalf("Meta+a after mode disabled = %q, want ESC+a", got)
	}
}

func TestTerminalSoftResetRestoresModesWithoutClearingScreen(t *testing.T) {
	var sent []string
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{
		ID: "soft-reset", Bounds: Rect{W: 320, H: 100}, Columns: 24, Rows: 5,
		OnInput: func(value string) { sent = append(sent, value) },
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 320, H: 100}); err != nil {
		t.Fatal(err)
	}
	if !ui.FocusWidget(term.Root().ID) {
		t.Fatal("could not focus terminal")
	}
	if _, err := term.Write([]byte("visible\x1b[2;4r\x1b[?1h\x1b[?6h\x1b[?7l\x1b[4h\x1b[?5h\x1b[?66h\x1b[?2004h\x1b[31;4m\x1b[2;3H")); err != nil {
		t.Fatal(err)
	}
	if err := ui.KeyDownWithModifiers(KeyUp, Modifiers{}); err != nil {
		t.Fatal(err)
	}
	if want := []string{"\x1bOA"}; !reflect.DeepEqual(sent, want) {
		t.Fatalf("application cursor mode input = %#v, want %#v", sent, want)
	}
	cursorX, cursorY := term.cursorX, term.cursorY
	if _, err := term.Write([]byte("\x1b[!p")); err != nil {
		t.Fatal(err)
	}
	if term.appCursor || term.originMode || !term.autoWrap || term.insertMode || !term.reverseVideo || term.appKeypad || !term.showCur {
		t.Fatalf("DECSTR did not restore/preserve terminal modes: appCursor=%t origin=%t autowrap=%t insert=%t reverse=%t keypad=%t cursor=%t",
			term.appCursor, term.originMode, term.autoWrap, term.insertMode, term.reverseVideo, term.appKeypad, term.showCur)
	}
	if !term.bracketedPaste {
		t.Fatal("DECSTR reset bracketed paste mode, which soft reset does not include")
	}
	if term.marginTop != 0 || term.marginBottom != 0 || term.leftRightMarginMode || term.marginLeft != 0 || term.marginRight != term.columns-1 {
		t.Fatalf("DECSTR left scrolling margins active: top=%d bottom=%d leftRight=%t left=%d right=%d",
			term.marginTop, term.marginBottom, term.leftRightMarginMode, term.marginLeft, term.marginRight)
	}
	if term.cursorX != cursorX || term.cursorY != cursorY {
		t.Fatalf("DECSTR moved current cursor from (%d,%d) to (%d,%d)", cursorX, cursorY, term.cursorX, term.cursorY)
	}
	if term.style != (terminalStyle{}) || term.cursorStyle != 0 || term.protect || term.activeGL != 0 || term.charsets != [4]byte{'B', 'B', 'B', 'B'} {
		t.Fatalf("DECSTR left active rendition/charset state: style=%+v cursorStyle=%d protect=%t GL=%d charsets=%q",
			term.style, term.cursorStyle, term.protect, term.activeGL, term.charsets)
	}
	if got := terminalRowText(term.lines[0]); !strings.HasPrefix(got, "visible") {
		t.Fatalf("DECSTR cleared screen contents: row 0 = %q", got)
	}
	if err := ui.KeyDownWithModifiers(KeyUp, Modifiers{}); err != nil {
		t.Fatal(err)
	}
	if want := []string{"\x1bOA", "\x1b[A"}; !reflect.DeepEqual(sent, want) {
		t.Fatalf("cursor-key input after DECSTR = %#v, want %#v", sent, want)
	}
	if _, err := term.Write([]byte("\x1b[4;5H\x1b8")); err != nil {
		t.Fatal(err)
	}
	if term.cursorX != 0 || term.cursorY != 0 {
		t.Fatalf("DECSTR did not reset saved cursor state: position = (%d,%d), want (0,0)", term.cursorX, term.cursorY)
	}
}

func TestTerminalRISResetsBothScreenBuffers(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "ris-buffers", Bounds: Rect{W: 320, H: 120}, Columns: 20, Rows: 4, Scrollback: 20})
	if err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 320, H: 120}); err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("main screen\r\n\x1b[?1049h\x1b[Halternate screen")); err != nil {
		t.Fatal(err)
	}
	if term.mainScreen == nil {
		t.Fatal("test setup did not enter the alternate screen")
	}
	if _, err := term.Write([]byte("\x1bc")); err != nil {
		t.Fatal(err)
	}
	if term.mainScreen != nil {
		t.Fatal("RIS left the alternate screen active")
	}
	if term.root.ScrollY != 0 {
		t.Fatalf("RIS left scroll offset at %g, want 0", term.root.ScrollY)
	}
	for row, line := range term.lines {
		if got := terminalRowText(line); got != "" {
			t.Fatalf("RIS row %d retained text %q", row, got)
		}
	}
	if _, err := term.Write([]byte("reset")); err != nil {
		t.Fatal(err)
	}
	if got := terminalRowText(term.lines[0]); got != "reset" {
		t.Fatalf("first post-RIS output = %q, want reset on the normal screen", got)
	}
}

func terminalTapeBounds(columns, rows int) Rect {
	return Rect{W: float64(columns*9 + 16), H: float64(rows*22 + 16)}
}

func TestTerminalGumChooseNavigationTape(t *testing.T) {
	fixture, err := os.Open("testdata/terminal-gum-navigation.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer fixture.Close()

	var term *Terminal
	var outputIndex int
	menuTitleRow := -1
	var outputStream []byte
	wantSelections := []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "12", "11", "10", "9", "8", "7", "6", "5", "4", "3", "2", "1"}
	wantMenuRows := map[int][]string{
		4:  {"Choose:", "> 1", "  2", "  3", "  4", "  5", "  6", "  7", "  8"},
		12: {"Choose:", "> 9", "  10", "  11", "  12", "  13", "  14", "  15", "  16"},
		16: {"Choose:", "  9", "  10", "  11", "  12", "> 13", "  14", "  15", "  16"},
		28: {"Choose:", "> 1", "  2", "  3", "  4", "  5", "  6", "  7", "  8"},
	}
	scanner := bufio.NewScanner(fixture)
	scanner.Buffer(make([]byte, 1024), 1<<20)
	for scanner.Scan() {
		var record struct {
			Type    string `json:"type"`
			Columns int    `json:"columns"`
			Rows    int    `json:"rows"`
			Data    []byte `json:"data"`
		}
		if err := json.Unmarshal(scanner.Bytes(), &record); err != nil {
			t.Fatalf("decode tape record: %v", err)
		}
		switch record.Type {
		case "header":
			ui := NewUI()
			term, err = ui.AddTerminal(TerminalOptions{
				ID: "gum-navigation-tape", Bounds: terminalTapeBounds(record.Columns, record.Rows),
				Columns: record.Columns, Rows: record.Rows, Scrollback: 100,
			})
			if err != nil {
				t.Fatal(err)
			}
		case "output":
			if term == nil {
				t.Fatal("tape output appeared before header")
			}
			outputStream = append(outputStream, record.Data...)
			if _, err := term.Write(record.Data); err != nil {
				t.Fatalf("replay output %d: %v", outputIndex, err)
			}
			if outputIndex >= 4 && outputIndex < 4+len(wantSelections) {
				if term.root.ScrollX != 0 || term.root.ScrollY != 0 {
					t.Fatalf("output %d shifted the terminal viewport to (%.1f, %.1f), want top-left", outputIndex, term.root.ScrollX, term.root.ScrollY)
				}
				want := "> " + wantSelections[outputIndex-4]
				selectedRow, titleRow := -1, -1
				for row := range term.lines {
					got := strings.TrimRight(terminalFixedRowText(term.lines[row], term.columns), " ")
					if got == "Choose:" {
						titleRow = row
					}
					if strings.HasPrefix(got, "> ") {
						if got != want {
							t.Fatalf("output %d highlighted row = %q, want %q", outputIndex, got, want)
						}
						if selectedRow >= 0 {
							t.Fatalf("output %d left multiple highlighted rows at %d and %d", outputIndex, selectedRow, row)
						}
						selectedRow = row
					}
				}
				if selectedRow < 0 {
					t.Fatalf("output %d has no highlighted menu row; expected %q", outputIndex, want)
				}
				if titleRow < 0 {
					t.Fatalf("output %d has no menu title", outputIndex)
				}
				if menuTitleRow < 0 {
					menuTitleRow = titleRow
				} else if titleRow != menuTitleRow {
					t.Fatalf("output %d moved menu title from row %d to %d", outputIndex, menuTitleRow, titleRow)
				}
				if selectedRow <= titleRow {
					t.Fatalf("output %d moved highlighted item %q above the menu title row %d", outputIndex, want, titleRow)
				}
				selection, err := strconv.Atoi(strings.TrimPrefix(want, "> "))
				if err != nil {
					t.Fatalf("parse expected selection %q: %v", want, err)
				}
				// Gum renders this eight-item viewport as a page. Crossing from
				// item 8 to 9 intentionally starts the next page at its first row;
				// subsequent arrow redraws must move only the highlight within it.
				wantSelectedOffset := (selection-1)%8 + 1
				if got := selectedRow - titleRow; got != wantSelectedOffset {
					t.Fatalf("output %d highlighted item %d at menu row %d, want page-relative row %d", outputIndex, selection, got, wantSelectedOffset)
				}
				if rows, check := wantMenuRows[outputIndex]; check {
					for row, wantText := range rows {
						got := strings.TrimRight(terminalFixedRowText(term.lines[row+1], term.columns), " ")
						if got != wantText {
							t.Fatalf("output %d row %d = %q, want %q", outputIndex, row+1, got, wantText)
						}
					}
				}
			}
			if outputIndex >= 4 {
				titles := 0
				for row := range term.lines {
					if strings.Contains(terminalFixedRowText(term.lines[row], term.columns), "Choose:") {
						titles++
					}
				}
				if titles != 1 {
					t.Fatalf("gum redraw left %d menu titles visible, want exactly 1", titles)
				}
			}
			outputIndex++
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	if outputIndex < 4+len(wantSelections) {
		t.Fatalf("replayed %d output records, want at least %d", outputIndex, 4+len(wantSelections))
	}

	wantRows := make([]string, len(term.lines))
	for row := range term.lines {
		wantRows[row] = terminalFixedRowText(term.lines[row], term.columns)
	}
	for _, chunkSize := range []int{1, 2, 3, 7, 16, 64, len(outputStream)} {
		ui := NewUI()
		chunked, err := ui.AddTerminal(TerminalOptions{
			ID: "gum-navigation-chunked", Columns: term.columns, Rows: term.rows, Scrollback: term.history,
		})
		if err != nil {
			t.Fatal(err)
		}
		for offset := 0; offset < len(outputStream); offset += chunkSize {
			end := min(len(outputStream), offset+chunkSize)
			if _, err := chunked.Write(outputStream[offset:end]); err != nil {
				t.Fatalf("replay with %d-byte writes: %v", chunkSize, err)
			}
		}
		if len(chunked.lines) != len(wantRows) {
			t.Fatalf("%d-byte writes produced %d rows, want %d", chunkSize, len(chunked.lines), len(wantRows))
		}
		for row := range wantRows {
			if got := terminalFixedRowText(chunked.lines[row], chunked.columns); got != wantRows[row] {
				t.Fatalf("%d-byte writes changed row %d: got %q, want %q", chunkSize, row, got, wantRows[row])
			}
		}
	}
}

func TestTerminalFZFNavigationTape(t *testing.T) {
	fixture, err := os.Open("testdata/terminal-fzf-navigation.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer fixture.Close()

	var term *Terminal
	var selections []string
	var selectedRows []int
	var outputStream []byte
	scanner := bufio.NewScanner(fixture)
	scanner.Buffer(make([]byte, 1024), 1<<20)
	for scanner.Scan() {
		var record struct {
			Type    string `json:"type"`
			Columns int    `json:"columns"`
			Rows    int    `json:"rows"`
			Data    []byte `json:"data"`
		}
		if err := json.Unmarshal(scanner.Bytes(), &record); err != nil {
			t.Fatalf("decode tape record: %v", err)
		}
		switch record.Type {
		case "header":
			ui := NewUI()
			term, err = ui.AddTerminal(TerminalOptions{
				ID: "fzf-navigation-tape", Bounds: terminalTapeBounds(record.Columns, record.Rows),
				Columns: record.Columns, Rows: record.Rows, Scrollback: 100,
			})
			if err != nil {
				t.Fatal(err)
			}
		case "output":
			if term == nil {
				t.Fatal("tape output appeared before header")
			}
			outputStream = append(outputStream, record.Data...)
			if _, err := term.Write(record.Data); err != nil {
				t.Fatalf("replay output: %v", err)
			}
			if term.root.ScrollX != 0 || term.root.ScrollY != 0 {
				t.Fatalf("FZF output shifted the terminal viewport to (%.1f, %.1f), want top-left", term.root.ScrollX, term.root.ScrollY)
			}
			if selected, row := terminalFZFSelectedItemAndRow(term); selected != "" && (len(selections) == 0 || selections[len(selections)-1] != selected) {
				selections = append(selections, selected)
				selectedRows = append(selectedRows, row)
			}
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	assertTerminalSelectionWalk(t, selections, 23)
	if len(selectedRows) != len(selections) {
		t.Fatalf("captured %d selected rows for %d selection changes", len(selectedRows), len(selections))
	}
	for i, row := range selectedRows {
		// This fixture uses a bordered fzf window whose first line is the
		// top border. Selection movement may scroll the list, but must never
		// promote the selected entry to that border row.
		if row <= term.screenTop() {
			t.Fatalf("selection %q jumped to the top border at row %d", selections[i], row)
		}
		if i > 0 {
			previousItem, _ := strconv.Atoi(selections[i-1])
			currentItem, _ := strconv.Atoi(selections[i])
			itemDelta := currentItem - previousItem
			if itemDelta < 0 {
				itemDelta = -itemDelta
			}
			rowDelta := row - selectedRows[i-1]
			if rowDelta < 0 {
				rowDelta = -rowDelta
			}
			if rowDelta > itemDelta {
				t.Fatalf("selection moved %d terminal rows for %d menu items (%q to %q)", rowDelta, itemDelta, selections[i-1], selections[i])
			}
		}
	}
	if selected := terminalFZFSelectedItem(term); selected != "" {
		t.Fatalf("FZF cancel left item %q selected", selected)
	}

	// PTY reads may split CSI sequences or grapheme writes at any byte. The
	// replay must settle on the same screen regardless of write boundaries.
	wantRows := make([]string, len(term.lines))
	for row := range term.lines {
		wantRows[row] = terminalFixedRowText(term.lines[row], term.columns)
	}
	for _, chunkSize := range []int{1, 2, 3, 7, 16, 64, len(outputStream)} {
		ui := NewUI()
		chunked, err := ui.AddTerminal(TerminalOptions{
			ID: "fzf-navigation-chunked", Columns: term.columns, Rows: term.rows, Scrollback: 100,
		})
		if err != nil {
			t.Fatal(err)
		}
		lastSelected, lastSelectedRow := "", 0
		for offset := 0; offset < len(outputStream); offset += chunkSize {
			end := min(len(outputStream), offset+chunkSize)
			if _, err := chunked.Write(outputStream[offset:end]); err != nil {
				t.Fatalf("replay FZF output with %d-byte writes: %v", chunkSize, err)
			}
			if selected, row := terminalFZFSelectedItemAndRow(chunked); selected != "" {
				if row <= chunked.screenTop() {
					t.Fatalf("%d-byte writes moved selection %q to the top border at row %d", chunkSize, selected, row)
				}
				if lastSelected != "" {
					previousItem, _ := strconv.Atoi(lastSelected)
					currentItem, _ := strconv.Atoi(selected)
					itemDelta := currentItem - previousItem
					if itemDelta < 0 {
						itemDelta = -itemDelta
					}
					rowDelta := row - lastSelectedRow
					if rowDelta < 0 {
						rowDelta = -rowDelta
					}
					if rowDelta > itemDelta {
						t.Fatalf("%d-byte writes moved selection %d terminal rows for %d items (%q to %q)", chunkSize, rowDelta, itemDelta, lastSelected, selected)
					}
				}
				lastSelected, lastSelectedRow = selected, row
			}
		}
		if len(chunked.lines) != len(wantRows) {
			t.Fatalf("%d-byte writes produced %d rows, want %d", chunkSize, len(chunked.lines), len(wantRows))
		}
		for row := range wantRows {
			if got := terminalFixedRowText(chunked.lines[row], chunked.columns); got != wantRows[row] {
				t.Fatalf("%d-byte writes changed row %d: got %q, want %q", chunkSize, row, got, wantRows[row])
			}
		}
	}
}

func TestTerminalFZFLiveReverseLayoutNavigationTape(t *testing.T) {
	fixture, err := os.Open("testdata/terminal-fzf-live-reverse-layout.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer fixture.Close()

	var term *Terminal
	var selections []string
	var selectedRows []int
	scanner := bufio.NewScanner(fixture)
	scanner.Buffer(make([]byte, 1024), 1<<20)
	for scanner.Scan() {
		var record struct {
			Type    string `json:"type"`
			Columns int    `json:"columns"`
			Rows    int    `json:"rows"`
			Data    []byte `json:"data"`
		}
		if err := json.Unmarshal(scanner.Bytes(), &record); err != nil {
			t.Fatalf("decode live FZF tape: %v", err)
		}
		switch record.Type {
		case "header":
			ui := NewUI()
			term, err = ui.AddTerminal(TerminalOptions{
				ID: "fzf-live-reverse-layout", Bounds: terminalTapeBounds(record.Columns, record.Rows),
				Columns: record.Columns, Rows: record.Rows, Scrollback: 100,
			})
			if err != nil {
				t.Fatal(err)
			}
		case "output":
			if term == nil {
				t.Fatal("live FZF tape output appeared before header")
			}
			if _, err := term.Write(record.Data); err != nil {
				t.Fatalf("replay live FZF output: %v", err)
			}
			if term.root.ScrollX != 0 || term.root.ScrollY != 0 {
				t.Fatalf("live FZF output shifted the terminal viewport to (%.1f, %.1f), want top-left", term.root.ScrollX, term.root.ScrollY)
			}
			if selected, row := terminalFZFSelectedItemAndRow(term); selected != "" &&
				(len(selections) == 0 || selections[len(selections)-1] != selected) {
				selections = append(selections, selected)
				selectedRows = append(selectedRows, row)
			}
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	if len(selections) != 13 || selections[0] != "1" || selections[len(selections)-1] != "13" {
		t.Fatalf("live FZF reverse-layout selection trace = %v, want 1 through 13", selections)
	}
	for index, selected := range selections {
		want, _ := strconv.Atoi(selected)
		if want != index+1 {
			t.Fatalf("live FZF selection %d = %q, want %d", index, selected, index+1)
		}
		if selectedRows[index] <= term.screenTop() {
			t.Fatalf("live FZF selection %q jumped to the top row %d", selected, selectedRows[index])
		}
	}
	if term.mainScreen != nil {
		t.Fatal("live FZF alternate screen remained active after Enter")
	}
}

func TestTerminalFZFFullscreenNavigationRestoresMainScreen(t *testing.T) {
	fixture, err := os.Open("testdata/terminal-fzf-fullscreen-navigation.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer fixture.Close()

	var term *Terminal
	var selections []string
	var sawAlternateScreen, restoredMainScreen bool
	scanner := bufio.NewScanner(fixture)
	scanner.Buffer(make([]byte, 1024), 1<<20)
	for scanner.Scan() {
		var record struct {
			Type    string `json:"type"`
			Columns int    `json:"columns"`
			Rows    int    `json:"rows"`
			Data    []byte `json:"data"`
		}
		if err := json.Unmarshal(scanner.Bytes(), &record); err != nil {
			t.Fatalf("decode tape record: %v", err)
		}
		switch record.Type {
		case "header":
			ui := NewUI()
			term, err = ui.AddTerminal(TerminalOptions{
				ID: "fzf-fullscreen-navigation-tape", Bounds: terminalTapeBounds(record.Columns, record.Rows),
				Columns: record.Columns, Rows: record.Rows, Scrollback: 100,
			})
			if err != nil {
				t.Fatal(err)
			}
		case "output":
			if term == nil {
				t.Fatal("tape output appeared before header")
			}
			if _, err := term.Write(record.Data); err != nil {
				t.Fatalf("replay output: %v", err)
			}
			if term.root.ScrollX != 0 || term.root.ScrollY != 0 {
				t.Fatalf("fullscreen FZF output shifted the terminal viewport to (%.1f, %.1f), want top-left", term.root.ScrollX, term.root.ScrollY)
			}
			if term.mainScreen != nil {
				sawAlternateScreen = true
			} else if sawAlternateScreen {
				restoredMainScreen = true
			}
			if selected := terminalFZFSelectedItem(term); selected != "" && (len(selections) == 0 || selections[len(selections)-1] != selected) {
				selections = append(selections, selected)
			}
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	assertTerminalSelectionWalk(t, selections, 19)
	if !sawAlternateScreen || !restoredMainScreen || term.mainScreen != nil {
		t.Fatalf("FZF alternate-screen lifecycle: entered=%t restored=%t active-at-end=%t", sawAlternateScreen, restoredMainScreen, term.mainScreen != nil)
	}
	if selected := terminalFZFSelectedItem(term); selected != "" {
		t.Fatalf("FZF cancel left item %q selected", selected)
	}
	foundCommand := false
	for row := range term.lines {
		if strings.Contains(terminalFixedRowText(term.lines[row], term.columns), "seq 1 100 | env FZF_DEFAULT_OPTS= fzf") {
			foundCommand = true
			break
		}
	}
	if !foundCommand {
		t.Fatal("leaving FZF alternate screen did not restore the main-shell command line")
	}
}

func assertTerminalSelectionWalk(t *testing.T, selections []string, peakItem int) {
	t.Helper()
	if len(selections) < 3 || selections[0] != "1" || selections[len(selections)-1] != "1" {
		t.Fatalf("FZF selection trace did not start and return to item 1: %#v", selections)
	}
	peak := -1
	peakLabel := strconv.Itoa(peakItem)
	for index, selected := range selections {
		if selected == peakLabel {
			peak = index
			break
		}
	}
	if peak <= 0 || peak >= len(selections)-1 {
		t.Fatalf("FZF selection never reached item %s before returning: %#v", peakLabel, selections)
	}
	for index := 1; index <= peak; index++ {
		previous, _ := strconv.Atoi(selections[index-1])
		current, _ := strconv.Atoi(selections[index])
		if current <= previous {
			t.Fatalf("FZF moved upward to item %d after item %d: %#v", current, previous, selections)
		}
	}
	for index := peak + 1; index < len(selections); index++ {
		previous, _ := strconv.Atoi(selections[index-1])
		current, _ := strconv.Atoi(selections[index])
		if current >= previous {
			t.Fatalf("FZF moved downward to item %d after item %d: %#v", current, previous, selections)
		}
	}
}

func terminalFZFSelectedItem(term *Terminal) string {
	item, _ := terminalFZFSelectedItemAndRow(term)
	return item
}

func terminalFZFSelectedItemAndRow(term *Terminal) (string, int) {
	for row := term.screenTop(); row <= term.screenBottom(); row++ {
		var selected strings.Builder
		for _, cell := range term.lines[row] {
			if cell.style.foreground == terminalIndexed(254) && cell.style.background == terminalIndexed(236) {
				selected.WriteString(cell.text)
			}
		}
		if item := strings.TrimSpace(selected.String()); item != "" {
			return item, row
		}
	}
	return "", -1
}

func TestTerminalCapabilityResponsesReportStateAndGeometry(t *testing.T) {
	var responses []string
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{
		ID: "capabilities", Columns: 42, Rows: 13, OnResponse: func(response string) { responses = append(responses, response) },
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("\x1b[?1;6;7;25;2004;2026$p\x1b[18t\x1b[>c\x1b[=6n")); err != nil {
		t.Fatal(err)
	}
	want := []string{
		"\x1b[?1;2$y", "\x1b[?6;2$y", "\x1b[?7;1$y", "\x1b[?25;1$y",
		"\x1b[?2004;2$y", "\x1b[?2026;2$y", "\x1b[8;13;42t", "\x1b[>0;0;0c",
	}
	if !reflect.DeepEqual(responses, want) {
		t.Fatalf("capability responses = %#v, want %#v", responses, want)
	}
}

func TestTerminalDECRQMReportsANSIAndDECPrivateModes(t *testing.T) {
	var responses []string
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{
		ID: "decrqm", Columns: 24, Rows: 5,
		OnResponse: func(response string) { responses = append(responses, response) },
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("\x1b[4;20;999$p\x1b[4h\x1b[20h\x1b[4;20$p\x1b[?7;25;42;999$p\x1b[?42h\x1b[?42$p\x1b[?42s\x1b[?42l\x1b[?42r")); err != nil {
		t.Fatal(err)
	}
	want := []string{
		"\x1b[4;2$y", "\x1b[20;2$y", "\x1b[999;0$y",
		"\x1b[4;1$y", "\x1b[20;1$y",
		"\x1b[?7;1$y", "\x1b[?25;1$y", "\x1b[?42;2$y", "\x1b[?999;0$y",
		"\x1b[?42;1$y",
	}
	if !reflect.DeepEqual(responses, want) {
		t.Fatalf("DECRQM responses = %#v, want %#v", responses, want)
	}
	if !term.nationalCharsets {
		t.Fatal("DEC private mode save/restore did not restore mode 42")
	}
}

func TestTerminalKeyboardActionModeLocksInput(t *testing.T) {
	var input, responses []string
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{
		ID: "keyboard-action-mode", Columns: 24, Rows: 5,
		OnInput:    func(value string) { input = append(input, value) },
		OnResponse: func(value string) { responses = append(responses, value) },
	})
	if err != nil {
		t.Fatal(err)
	}
	term.textInput(nil, nil, "a", Modifiers{})
	if !reflect.DeepEqual(input, []string{"a"}) {
		t.Fatalf("unlocked text input = %q, want [a]", input)
	}
	if _, err := term.Write([]byte("\x1b[2h\x1b[2$p")); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(responses, []string{"\x1b[2;1$y"}) {
		t.Fatalf("locked KAM report = %q", responses)
	}
	if !term.keyInput(KeyUp, Modifiers{}) {
		t.Fatal("locked keyboard event was not consumed")
	}
	term.textInput(nil, nil, "blocked", Modifiers{})
	if !reflect.DeepEqual(input, []string{"a"}) {
		t.Fatalf("KAM leaked keyboard text to the host: %q", input)
	}
	if _, err := term.Write([]byte("\x1b[2l\x1b[2$p")); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(responses, []string{"\x1b[2;1$y", "\x1b[2;2$y"}) {
		t.Fatalf("KAM state reports = %q", responses)
	}
	term.textInput(nil, nil, "b", Modifiers{})
	if !reflect.DeepEqual(input, []string{"a", "b"}) {
		t.Fatalf("keyboard input did not resume after RM: %q", input)
	}
	if _, err := term.Write([]byte("\x1b[2h\x1b[!p")); err != nil {
		t.Fatal(err)
	}
	if term.keyboardActionMode {
		t.Fatal("DECSTR did not reset Keyboard Action Mode")
	}
}

func TestTerminalSendReceiveModeReportsLocalEcho(t *testing.T) {
	var responses, echoChanges []string
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{
		ID: "send-receive-mode", Columns: 24, Rows: 5,
		OnResponse: func(value string) { responses = append(responses, value) },
		OnLocalEchoChanged: func(enabled bool) {
			echoChanges = append(echoChanges, strconv.FormatBool(enabled))
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("\x1b[12$p\x1b[12l\x1b[12$p\x1b[12h\x1b[12l\x1b[!p\x1b[12l\x1bc")); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(responses, []string{"\x1b[12;1$y", "\x1b[12;2$y"}) {
		t.Fatalf("SRM mode reports = %q", responses)
	}
	if !reflect.DeepEqual(echoChanges, []string{"true", "false", "true", "false", "true", "false"}) {
		t.Fatalf("local-echo transitions = %q", echoChanges)
	}
	if !term.sendReceiveMode {
		t.Fatal("RIS did not restore send/receive mode")
	}
}

func TestTerminalENQAnswerback(t *testing.T) {
	var responses []string
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{
		ID: "answerback", Columns: 12, Rows: 1, Answerback: "fluidui",
		OnResponse: func(value string) { responses = append(responses, value) },
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("left\x05right")); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(responses, []string{"fluidui"}) {
		t.Fatalf("ENQ answerback = %q, want [fluidui]", responses)
	}
	if got := terminalRowText(term.lines[0]); got != "leftright" {
		t.Fatalf("ENQ changed screen text: %q", got)
	}
}

func TestTerminalXTVERSIONUsesSelectedControlEncoding(t *testing.T) {
	var responses []string
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{
		ID: "xtversion", Columns: 24, Rows: 5,
		OnResponse: func(response string) { responses = append(responses, response) },
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("\x1b[>0q\x1b G\x1b[>0q")); err != nil {
		t.Fatal(err)
	}
	want := []string{"\x1bP>|fluidui terminal\x1b\\", "\x90>|fluidui terminal\x9c"}
	if !reflect.DeepEqual(responses, want) {
		t.Fatalf("XTVERSION responses = %#v, want %#v", responses, want)
	}
}

func TestTerminalDECStatusReportsMatchAvailableDevicesAndModes(t *testing.T) {
	var responses []string
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{
		ID: "dec-status", Columns: 24, Rows: 5,
		OnResponse: func(response string) { responses = append(responses, response) },
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("\x1b[?5n\x1b[5n\x1b[?15n\x1b[?25n\x1b[?26n\x1b[?55n\x1b[?56n\x1b[?75n\x1b[?85n")); err != nil {
		t.Fatal(err)
	}
	want := []string{
		"\x1b[0n", "\x1b[?11n", "\x1b[?20n", "\x1b[?27;1;0;0n",
		"\x1b[?53n", "\x1b[?57;0n", "\x1b[?70n", "\x1b[?83n",
	}
	if !reflect.DeepEqual(responses, want) {
		t.Fatalf("DEC status responses = %#v, want %#v", responses, want)
	}
}

func TestTerminalDECREQTPARMReportsSupportedRequests(t *testing.T) {
	var responses []string
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{
		ID: "decreqtparm", Columns: 24, Rows: 5,
		OnResponse: func(response string) { responses = append(responses, response) },
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("\x1b[x\x1b[1x\x1b[2x\x1b G\x1b[0x")); err != nil {
		t.Fatal(err)
	}
	want := []string{
		"\x1b[2;1;1;128;128;1;0x",
		"\x1b[3;1;1;128;128;1;0x",
		"\x9b2;1;1;128;128;1;0x",
	}
	if !reflect.DeepEqual(responses, want) {
		t.Fatalf("DECREQTPARM responses = %#v, want %#v", responses, want)
	}
}

func TestTerminalWindowPixelReports(t *testing.T) {
	var responses []string
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{
		ID: "window-pixel-reports", Bounds: Rect{W: 640, H: 320}, Columns: 80, Rows: 24,
		OnResponse: func(response string) { responses = append(responses, response) },
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("\x1b[14t\x1b[16t")); err != nil {
		t.Fatal(err)
	}
	want := []string{"\x1b[4;320;640t", "\x1b[6;21;8t"}
	if !reflect.DeepEqual(responses, want) {
		t.Fatalf("window pixel reports = %#v, want %#v", responses, want)
	}
}

func TestTerminalSGRMouseTrackingReportsPointerAndWheel(t *testing.T) {
	var input []string
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{
		ID: "mouse-reports", Bounds: Rect{W: 320, H: 60}, Columns: 20, Rows: 4,
		OnInput: func(value string) { input = append(input, value) },
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 320, H: 60}); err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("\x1b[?1000h\x1b[?1006h")); err != nil {
		t.Fatal(err)
	}
	x, y := 8+2*term.cellW, 8+term.lineH
	ui.PointerMove(x, y)
	ui.PointerDownWithModifiers(x, y, Modifiers{Control: true})
	ui.PointerUp(x, y)
	if err := ui.ScrollTo(term.root.ID, 0, 0); err != nil {
		t.Fatal(err)
	}
	ui.Wheel(x, y, 0, 120)
	want := []string{"\x1b[<16;3;2M", "\x1b[<16;3;2m", "\x1b[<65;3;2M"}
	if !reflect.DeepEqual(input, want) {
		t.Fatalf("SGR mouse reports = %#v, want %#v", input, want)
	}
	if term.root.ScrollY != 0 {
		hit := ui.hit(x, y)
		hitID := "<nil>"
		if hit != nil {
			hitID = hit.ID
		}
		t.Fatalf("tracked wheel scrolled terminal to %g instead of reporting to the PTY (hit=%s rootWheel=%t contentWheel=%t)", term.root.ScrollY, hitID, term.root.component != nil && term.root.component.wheel != nil, term.content.component != nil && term.content.component.wheel != nil)
	}
}

func TestTerminalMouseTrackingProtocolsAndMotionModes(t *testing.T) {
	var input []string
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{
		ID: "mouse-protocols", Bounds: Rect{W: 320, H: 120}, Columns: 20, Rows: 4,
		OnInput: func(value string) { input = append(input, value) },
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 320, H: 120}); err != nil {
		t.Fatal(err)
	}
	x, y := 8+2*term.cellW, 8+term.lineH
	if _, err := term.Write([]byte("\x1b[?1002h\x1b[?1006h")); err != nil {
		t.Fatal(err)
	}
	ui.PointerMove(x, y)
	if len(input) != 0 {
		t.Fatalf("button-event mode reported hover motion: %#v", input)
	}
	ui.PointerDown(x, y)
	ui.PointerMove(x+term.cellW, y+term.lineH)
	ui.PointerUp(x+term.cellW, y+term.lineH)
	want := []string{"\x1b[<0;3;2M", "\x1b[<32;4;3M", "\x1b[<0;4;3m"}
	if !reflect.DeepEqual(input, want) {
		t.Fatalf("button-event reports = %#v, want %#v", input, want)
	}
	if _, err := term.Write([]byte("\x1b[?1002l\x1b[?1003h")); err != nil {
		t.Fatal(err)
	}
	ui.PointerMove(x, y)
	if got := input[len(input)-1]; got != "\x1b[<32;3;2M" {
		t.Fatalf("any-event hover report = %q, want %q", got, "\x1b[<32;3;2M")
	}
	if _, err := term.Write([]byte("\x1b[?1003l\x1b[?1000h\x1b[?1006l\x1b[?1015h")); err != nil {
		t.Fatal(err)
	}
	ui.PointerDown(x, y)
	if got := input[len(input)-1]; got != "\x1b[32;3;2M" {
		t.Fatalf("urxvt press report = %q, want %q", got, "\x1b[32;3;2M")
	}
	ui.PointerUp(x, y)
	if got := input[len(input)-1]; got != "\x1b[35;3;2M" {
		t.Fatalf("urxvt release report = %q, want %q", got, "\x1b[35;3;2M")
	}
	input = nil
	if _, err := term.Write([]byte("\x1b[?1015l\x1b[?1005h")); err != nil {
		t.Fatal(err)
	}
	ui.PointerDown(x, y)
	ui.PointerUp(x, y)
	want = []string{"\x1b[M #\"", "\x1b[M##\""}
	if !reflect.DeepEqual(input, want) {
		t.Fatalf("UTF-8 mouse reports = %#v, want %#v", input, want)
	}
	input = nil
	if _, err := term.Write([]byte("\x1b[?1005l\x1b[?1016h")); err != nil {
		t.Fatal(err)
	}
	ui.PointerDown(x, y)
	if got := input[len(input)-1]; got != "\x1b[<0;24;29M" {
		t.Fatalf("pixel SGR report = %q, want %q", got, "\x1b[<0;24;29M")
	}
}

func TestTerminalPrivateModeSaveAndRestore(t *testing.T) {
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{ID: "private-mode-save", Columns: 24, Rows: 3})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("\x1b[?1h\x1b[?1000h\x1b[?1006h\x1b[?1007h\x1b[?1;7;1000;1006;1007s\x1b[?1l\x1b[?7l\x1b[?1000l\x1b[?1006l\x1b[?1007l\x1b[?1;7;1000;1006;1007r")); err != nil {
		t.Fatal(err)
	}
	if !term.appCursor || !term.autoWrap {
		t.Fatalf("DEC private modes not restored: application cursor=%t autowrap=%t", term.appCursor, term.autoWrap)
	}
	if !term.mouseVT200 || term.mouseEncoding != 1006 {
		t.Fatalf("mouse private modes not restored: VT200=%t encoding=%d", term.mouseVT200, term.mouseEncoding)
	}
	if !term.alternateScroll {
		t.Fatal("alternate-scroll private mode was not restored")
	}
}

func TestTerminalAlternateScrollModeMapsWheelToCursorKeys(t *testing.T) {
	var input []string
	var responses []string
	ui := NewUI()
	term, err := ui.AddTerminal(TerminalOptions{
		ID: "alternate-scroll", Bounds: Rect{W: 640, H: 160}, Columns: 80, Rows: 10,
		OnInput:    func(value string) { input = append(input, value) },
		OnResponse: func(value string) { responses = append(responses, value) },
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 640, H: 160}); err != nil {
		t.Fatal(err)
	}
	if _, err := term.Write([]byte("\x1b[?1007h\x1b[?1007$p\x1b[?1049h")); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(responses, []string{"\x1b[?1007;1$y"}) {
		t.Fatalf("DECRQM alternate-scroll report = %#v", responses)
	}
	if !term.mouseWheel(24, 24, 0, -1) || !term.mouseWheel(24, 24, 0, 1) {
		t.Fatal("alternate-screen wheel input was not consumed")
	}
	if want := []string{"\x1b[A", "\x1b[B"}; !reflect.DeepEqual(input, want) {
		t.Fatalf("alternate-scroll key input = %#v, want %#v", input, want)
	}
	if _, err := term.Write([]byte("\x1b[?1h")); err != nil {
		t.Fatal(err)
	}
	if !term.mouseWheel(24, 24, 0, -1) {
		t.Fatal("application-cursor alternate scroll was not consumed")
	}
	if got := input[len(input)-1]; got != "\x1bOA" {
		t.Fatalf("application-cursor alternate scroll = %q, want SS3 Up", got)
	}
	if _, err := term.Write([]byte("\x1b[?1000h\x1b[?1006h")); err != nil {
		t.Fatal(err)
	}
	if !term.mouseWheel(24, 24, 0, -1) {
		t.Fatal("tracked mouse wheel was not consumed")
	}
	if got := input[len(input)-1]; !strings.HasPrefix(got, "\x1b[<64;") {
		t.Fatalf("mouse tracking must retain wheel reports when enabled, got %q", got)
	}
	if _, err := term.Write([]byte("\x1b[?1006l\x1b[?1000l\x1b[?1049l\x1b[?1007l\x1b[?1007$p")); err != nil {
		t.Fatal(err)
	}
	if got := responses[len(responses)-1]; got != "\x1b[?1007;2$y" {
		t.Fatalf("reset DECRQM alternate-scroll report = %q, want reset status", got)
	}
	if term.mouseWheel(24, 24, 0, -1) {
		t.Fatal("wheel input was consumed after alternate scroll was disabled and main screen restored")
	}
	if _, err := term.Write([]byte("\x1b[?1007h\x1b[!p")); err != nil {
		t.Fatal(err)
	}
	if term.alternateScroll {
		t.Fatal("DECSTR did not reset alternate-scroll mode")
	}
	if _, err := term.Write([]byte("\x1b[?1007h\x1bc")); err != nil {
		t.Fatal(err)
	}
	if term.alternateScroll {
		t.Fatal("RIS did not reset alternate-scroll mode")
	}
}
