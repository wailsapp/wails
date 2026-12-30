package gallery

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image/color"
	"image/png"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/charmbracelet/x/ansi"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const consoleSlideDuration = 240 * time.Millisecond

type quakeConsole struct {
	ui        *fluidui.UI
	root      *fluidui.Widget
	terminal  *fluidui.Terminal
	shell     *shellSession
	line      []rune
	cursor    int
	history   []string
	historyAt int
	draft     string
	busy      bool
	queued    []string
	columns   int
	rows      int

	open      bool
	progress  float64
	from      float64
	target    float64
	started   time.Time
	animating bool
	// closedOpacity is the root's opacity while the console is closed.
	closedOpacity float64
	output        chan []byte
	wake          func()
	done          chan struct{}
	pending       []byte
	lastCR        bool
}

var pngSignature = []byte{137, 80, 78, 71, 13, 10, 26, 10}
var promptMarker = []byte("__FLUIDUI_PROMPT_7F4C1A__")

const maxConsolePNGBytes = 64 << 20

func (d *Demo) addConsole() error {
	c := &quakeConsole{ui: d.UI, output: make(chan []byte, 128), done: make(chan struct{}), columns: 110, rows: 20}
	root := fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Column, Position: fluidui.Absolute, Left: fluidui.Px(0), Top: fluidui.Px(0),
		Width: fluidui.Percent(100), Height: fluidui.Percent(48), MinHeight: fluidui.Px(230), MaxHeight: fluidui.Px(500),
		NoShrink: true,
	}, fluidui.NewFlex(fluidui.FlexStyle{Grow: 1, MinHeight: fluidui.Px(0)}).ID("quake-console-body")).ID("quake-console")
	c.root = root.Widget
	c.root.Transform = &fluidui.Transform{}
	c.root.Paint = func(r *fluidui.Renderer, bounds fluidui.Rect) {
		r.Fill(bounds, 0, colorNRGBA(10, 14, 22, 174))
	}
	if err := d.UI.AddTree(root); err != nil {
		return err
	}
	style := fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(0), MinHeight: fluidui.Px(0)}
	terminalTheme := fluidui.TerminalDarkTheme()
	terminalTheme.Background = colorNRGBA(10, 14, 22, 0)
	terminalTheme.Foreground = colorNRGBA(216, 224, 239, 255)
	terminalTheme.Cursor = colorNRGBA(128, 174, 255, 255)
	term, err := d.UI.AddTerminal(fluidui.TerminalOptions{
		ID: "quake-console-terminal", Parent: "quake-console-body", Flex: &style,
		Columns: c.columns, Rows: c.rows, Scrollback: 500, FontSize: 14,
		Theme:   &terminalTheme,
		OnInput: c.sendInput,
	})
	if err != nil {
		return err
	}
	c.terminal = term
	c.applyTransform()
	d.console = c
	return nil
}

func colorNRGBA(r, g, b, a uint8) color.NRGBA { return color.NRGBA{R: r, G: g, B: b, A: a} }

func (d *Demo) ToggleConsole() {
	if d.console != nil {
		d.console.toggle()
	}
}

// SetConsoleWake connects the shell reader to the window before the first
// shell starts. The reader wakes the window only after queueing output.
func (d *Demo) SetConsoleWake(wake func()) { d.console.wake = wake }

// NextUpdate lets the gallery sleep between input events and shell writes.
func (d *Demo) NextUpdate() time.Duration {
	if c := d.console; c != nil && (c.animating || len(c.output) > 0) {
		return 0
	}
	return -1
}

// Tick drains process output and advances the interruptible slide animation.
// It runs on Ebitengine's update goroutine, so the retained UI is never mutated
// by the shell's pipe readers.
func (d *Demo) Tick() bool {
	if d.console == nil {
		return false
	}
	return d.console.tick()
}

func (d *Demo) Close() {
	if d.mapView != nil {
		d.mapView.close()
	}
	if d.console != nil {
		d.console.close()
	}
}

// PasteConsoleAt pastes clipboard text when a native secondary click lands
// inside the visible console panel.
func (d *Demo) PasteConsoleAt(x, y float64) bool {
	if d.console == nil || d.console.terminal == nil || !d.console.open {
		return false
	}
	bounds, ok := d.UI.Bounds(d.console.terminal.Root().ID)
	if !ok || !bounds.Contains(x, y) {
		return false
	}
	d.console.pasteClipboard()
	return true
}

func (c *quakeConsole) toggle() {
	c.progress = c.sample(time.Now())
	c.from = c.progress
	c.target = 0
	if !c.open {
		c.open = true
		c.target = 1
		_ = c.ui.FocusWidget(c.terminal.Root().ID)
		c.startShell()
	} else {
		c.open = false
		c.ui.Blur()
	}
	c.started = time.Now()
	c.animating = true
	c.applyTransform()
}

func (c *quakeConsole) tick() bool {
	changed := false
	changed = c.syncShellSize() || changed
	for {
		select {
		case chunk := <-c.output:
			if len(chunk) != 0 {
				changed = c.outputBytes(chunk) || changed
			}
		default:
			goto drained
		}
	}
drained:
	if c.animating {
		c.progress = c.sample(time.Now())
		c.applyTransform()
		changed = true
		if time.Since(c.started) >= consoleSlideDuration {
			c.progress, c.animating = c.target, false
			c.applyTransform()
		}
	}
	return changed
}

// outputBytes separates complete PNG streams from ordinary shell text while
// preserving text and image ordering across arbitrary pipe chunk boundaries.
func (c *quakeConsole) outputBytes(chunk []byte) bool {
	c.pending = append(c.pending, chunk...)
	changed := false
	for len(c.pending) > 0 {
		pngIndex := bytes.Index(c.pending, pngSignature)
		markerIndex := bytes.Index(c.pending, promptMarker)
		index := earliestIndex(pngIndex, markerIndex)
		if index < 0 {
			keep := max(possiblePrefix(c.pending, pngSignature), possiblePrefix(c.pending, promptMarker))
			flush := len(c.pending) - keep
			if flush > 0 {
				c.writeShellText(c.pending[:flush])
				c.pending = c.pending[flush:]
				changed = true
			}
			return changed
		}
		if index > 0 {
			c.writeShellText(c.pending[:index])
			c.pending = c.pending[index:]
			changed = true
		}
		if markerIndex == index {
			c.pending = c.pending[len(promptMarker):]
			c.commandFinished()
			changed = true
			continue
		}
		length, complete, invalid := pngStreamLength(c.pending)
		if invalid {
			_, _ = c.terminal.Write([]byte("\r\n[PNG output is invalid or exceeds the 64 MiB console limit]\r\n"))
			c.pending = c.pending[len(pngSignature):]
			changed = true
			continue
		}
		if !complete {
			return changed
		}
		bitmap, err := decodeConsolePNG(c.pending[:length])
		if err != nil {
			_, _ = c.terminal.Write([]byte("\r\n[unable to display PNG: " + err.Error() + "]\r\n"))
		} else if err := c.terminal.WriteImage(bitmap); err != nil {
			_, _ = c.terminal.Write([]byte("\r\n[unable to display PNG: " + err.Error() + "]\r\n"))
		}
		c.pending = c.pending[length:]
		changed = true
	}
	return changed
}

func (c *quakeConsole) writeShellText(data []byte) {
	if len(data) == 0 {
		return
	}
	text := make([]byte, 0, len(data)+4)
	for _, b := range data {
		if b == '\n' && !c.lastCR {
			text = append(text, '\r')
		}
		text = append(text, b)
		c.lastCR = b == '\r'
	}
	_, _ = c.terminal.Write(text)
}

func earliestIndex(a, b int) int {
	if a < 0 {
		return b
	}
	if b < 0 || a < b {
		return a
	}
	return b
}

func possiblePrefix(data, signature []byte) int {
	limit := min(len(data), len(signature)-1)
	for n := limit; n > 0; n-- {
		if bytes.Equal(data[len(data)-n:], signature[:n]) {
			return n
		}
	}
	return 0
}

func pngStreamLength(data []byte) (length int, complete, invalid bool) {
	if len(data) < len(pngSignature) {
		return 0, false, false
	}
	if len(data) > maxConsolePNGBytes {
		return 0, false, true
	}
	position := len(pngSignature)
	for {
		if len(data)-position < 8 {
			return 0, false, false
		}
		chunkLength := uint64(binary.BigEndian.Uint32(data[position : position+4]))
		chunkEnd := uint64(position) + 12 + chunkLength
		if chunkEnd > maxConsolePNGBytes || chunkEnd > uint64(^uint(0)>>1) {
			return 0, false, true
		}
		if uint64(len(data)) < chunkEnd {
			return 0, false, false
		}
		kind := data[position+4 : position+8]
		position = int(chunkEnd)
		if bytes.Equal(kind, []byte("IEND")) {
			return position, true, false
		}
	}
}

func decodeConsolePNG(data []byte) (*fluidui.Bitmap, error) {
	config, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	if config.Width < 1 || config.Height < 1 || config.Width > 8192 || config.Height > 8192 || int64(config.Width)*int64(config.Height) > 32_000_000 {
		return nil, fmt.Errorf("image dimensions exceed the console limit")
	}
	decoded, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	return fluidui.NewBitmap(decoded)
}

func (c *quakeConsole) sample(now time.Time) float64 {
	if !c.animating {
		return c.progress
	}
	t := min(1, max(0, float64(now.Sub(c.started))/float64(consoleSlideDuration)))
	// Cubic ease-out keeps the console responsive to an interrupted toggle.
	t = 1 - (1-t)*(1-t)*(1-t)
	return c.from + (c.target-c.from)*t
}

func (c *quakeConsole) applyTransform() {
	if c.root == nil || c.root.Transform == nil {
		return
	}
	// Use the panel's maximum height before its first layout pass, so the
	// initial frame cannot briefly flash the console at the top of the window.
	c.root.Transform.Y = -max(c.root.Bounds.H, 500) * (1 - c.progress)
	// Closed, it stays laid out, so the shell always has the terminal's size, but
	// nothing of it is drawn: a renderer that does not apply the slide (the CPU
	// one wails3 shot uses) would show the backing and the terminal's cursor over
	// the top of the gallery.
	c.root.Opacity = nil
	if c.progress <= 0 {
		c.closedOpacity = 0
		c.root.Opacity = &c.closedOpacity
	}
}

func (c *quakeConsole) startShell() {
	if c.shell != nil {
		return
	}
	shell, err := startShell(outputWriter{output: c.output, done: c.done, wake: c.wake}, c.columns, c.rows)
	if err != nil {
		_, _ = c.terminal.Write([]byte("\r\n\x1b[31m" + err.Error() + "\x1b[0m\r\n"))
		return
	}
	c.shell = shell
	c.terminal.SetFollowOutput(true)
}

func (c *quakeConsole) sendInput(data string) {
	// Backtick remains the overlay toggle, not a character in the command line.
	if data == "`" {
		return
	}
	if c.shell != nil && c.shell.pty != nil {
		if data == "\x03" && c.terminal.CopySelection() {
			return
		}
		if data == "\x16" {
			c.pasteClipboard()
			return
		}
		_ = c.shell.writeInput(data)
		return
	}
	switch data {
	case "\x16": // Ctrl+V
		c.pasteClipboard()
	case "\x03": // Ctrl+C copies a selection; otherwise interrupt the command.
		if c.terminal.CopySelection() {
			return
		}
		if c.busy {
			c.queued = nil
			c.busy = false
			if c.shell != nil {
				c.shell.interrupt()
				c.shell = nil
			}
			_, _ = c.terminal.Write([]byte("^C\r\n"))
			c.startShell()
			return
		}
		_, _ = c.terminal.Write([]byte("^C\r\n$ "))
		c.line, c.cursor = nil, 0
	case "\r", "\n":
		c.submitLine()
	case "\x7f", "\b":
		if c.cursor > 0 {
			c.line = append(c.line[:c.cursor-1], c.line[c.cursor:]...)
			c.cursor--
			c.redrawLine()
		}
	case "\x1b[D":
		c.cursor = max(0, c.cursor-1)
		c.redrawLine()
	case "\x1b[C":
		c.cursor = min(len(c.line), c.cursor+1)
		c.redrawLine()
	case "\x1b[H", "\x01":
		c.cursor = 0
		c.redrawLine()
	case "\x1b[F", "\x05":
		c.cursor = len(c.line)
		c.redrawLine()
	case "\x1b[A":
		c.historyMove(-1)
	case "\x1b[B":
		c.historyMove(1)
	case "\x1b[3~":
		if c.cursor < len(c.line) {
			c.line = append(c.line[:c.cursor], c.line[c.cursor+1:]...)
			c.redrawLine()
		}
	case "\x15":
		c.line, c.cursor = nil, 0
		c.redrawLine()
	case "\x17":
		end := c.cursor
		for c.cursor > 0 && c.line[c.cursor-1] == ' ' {
			c.cursor--
		}
		for c.cursor > 0 && c.line[c.cursor-1] != ' ' {
			c.cursor--
		}
		c.line = append(c.line[:c.cursor], c.line[end:]...)
		c.redrawLine()
	default:
		for _, r := range data {
			if r >= 0x20 && r != 0x7f || r == '\t' {
				c.line = append(c.line, 0)
				copy(c.line[c.cursor+1:], c.line[c.cursor:len(c.line)-1])
				c.line[c.cursor] = r
				c.cursor++
			}
		}
		c.redrawLine()
	}
}

func (c *quakeConsole) redrawLine() {
	_, _ = c.terminal.Write([]byte("\r\x1b[2K$ " + string(c.line)))
	if offset := ansi.StringWidth(string(c.line[c.cursor:])); offset > 0 {
		_, _ = c.terminal.Write([]byte(fmt.Sprintf("\x1b[%dD", offset)))
	}
}

func (c *quakeConsole) pasteClipboard() {
	c.ui.ReadClipboardText(func(text string, err error) {
		if err == nil && text != "" {
			c.paste(text)
		}
	})
}

func (c *quakeConsole) paste(text string) {
	if c.shell != nil && c.shell.pty != nil {
		_ = c.shell.writeInput(text)
		return
	}
	// This console edits one command at a time. Collapse pasted line breaks so
	// clipboard contents cannot unexpectedly execute multiple shell commands.
	text = strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", " "), "\n", " ")
	text = strings.ReplaceAll(text, "\r", " ")
	runes := []rune(text)
	for _, r := range runes {
		if r < 0x20 && r != '\t' || r == 0x7f {
			continue
		}
		c.line = append(c.line, 0)
		copy(c.line[c.cursor+1:], c.line[c.cursor:len(c.line)-1])
		c.line[c.cursor] = r
		c.cursor++
	}
	c.redrawLine()
}

func (c *quakeConsole) syncShellSize() bool {
	bounds := c.terminal.Root().Bounds
	const cellWidth, lineHeight = 14 * .62, 22.0
	columns := max(40, min(240, int((bounds.W-16)/cellWidth)))
	rows := max(5, min(60, int((bounds.H-16)/lineHeight)))
	if bounds.W <= 0 || bounds.H <= 0 || columns == c.columns && rows == c.rows {
		return false
	}
	c.columns, c.rows = columns, rows
	if err := c.terminal.Resize(columns, rows); err != nil {
		return false
	}
	if c.shell != nil && c.shell.pty != nil {
		if err := c.shell.pty.Resize(columns, rows); err != nil {
			_, _ = c.terminal.Write([]byte("\r\n[terminal resize failed: " + err.Error() + "]\r\n"))
		}
	}
	// Keep a running shell's geometry current while the console is hidden,
	// without asking the host to lay out the already-resized gallery again.
	return c.open || c.progress > 0
}

func (c *quakeConsole) historyMove(delta int) {
	if len(c.history) == 0 {
		return
	}
	if c.historyAt == len(c.history) {
		c.draft = string(c.line)
	}
	c.historyAt = min(len(c.history), max(0, c.historyAt+delta))
	if c.historyAt == len(c.history) {
		c.line = []rune(c.draft)
	} else {
		c.line = []rune(c.history[c.historyAt])
	}
	c.cursor = len(c.line)
	c.redrawLine()
}

func (c *quakeConsole) submitLine() {
	command := string(c.line)
	_, _ = c.terminal.Write([]byte("\r\n"))
	c.line, c.cursor = nil, 0
	c.historyAt, c.draft = len(c.history), ""
	if command != "" {
		c.history = append(c.history, command)
		if len(c.history) > 100 {
			c.history = c.history[len(c.history)-100:]
		}
		c.historyAt = len(c.history)
	}
	c.startShell()
	if c.shell == nil {
		return
	}
	if c.busy {
		c.queued = append(c.queued, command)
		return
	}
	c.runLine(command)
}

func (c *quakeConsole) runLine(command string) {
	c.busy = true
	if err := c.shell.send(command); err != nil {
		c.busy = false
		_, _ = c.terminal.Write([]byte("\x1b[31m" + err.Error() + "\x1b[0m\r\n$ "))
	}
}

func (c *quakeConsole) commandFinished() {
	c.busy = false
	_, _ = c.terminal.Write([]byte("$ "))
	if len(c.queued) == 0 {
		return
	}
	command := c.queued[0]
	c.queued = c.queued[1:]
	c.runLine(command)
}

func (c *quakeConsole) close() {
	if c.done != nil {
		close(c.done)
		c.done = nil
	}
	if c.shell != nil {
		c.shell.close()
		c.shell = nil
	}
}

type shellSession struct {
	command *exec.Cmd
	pty     hostTerminal
	windows bool
}

func startShell(output outputWriter, columns, rows int) (*shellSession, error) {
	var command *exec.Cmd
	windows := runtime.GOOS == "windows"
	if windows {
		command = exec.Command("cmd.exe", "/Q", "/D")
	} else {
		command = exec.Command("/bin/sh")
		// Utilities such as `clear` consult TERM before emitting escape codes.
		// A desktop-launched app often inherits TERM=dumb or has no terminal TERM.
		command.Env = append(os.Environ(), "TERM=xterm-256color", "COLORTERM=truecolor", "PS1=$ ")
	}
	terminal, err := startHostTerminal(command, columns, rows)
	if err != nil {
		return nil, fmt.Errorf("open terminal: %w", err)
	}
	go func() {
		buffer := make([]byte, 32*1024)
		for {
			n, err := terminal.Read(buffer)
			if n > 0 {
				if _, err := output.Write(buffer[:n]); err != nil {
					return
				}
			}
			if err != nil {
				return
			}
		}
	}()
	go func() {
		if err := waitHostProcess(command); err != nil {
			_, _ = fmt.Fprintf(output, "\r\n\x1b[31mshell exited: %v\x1b[0m\r\n", err)
		}
	}()
	return &shellSession{command: command, pty: terminal, windows: windows}, nil
}

func (s *shellSession) send(command string) error {
	if s == nil || s.pty == nil {
		return fmt.Errorf("shell is not running")
	}
	line := command + "\n"
	if s.windows {
		line = command + "\r\necho " + string(promptMarker) + "\r\n"
	}
	if _, err := io.WriteString(s.pty, line); err != nil {
		return fmt.Errorf("write to shell: %w", err)
	}
	return nil
}

func (s *shellSession) writeInput(data string) error {
	if s == nil || s.pty == nil {
		return fmt.Errorf("shell is not running")
	}
	_, err := io.WriteString(s.pty, data)
	return err
}

func (s *shellSession) close() {
	if s == nil {
		return
	}
	killShellProcess(s.command)
	_ = s.pty.Close()
}

func (s *shellSession) interrupt() {
	if s == nil || s.command == nil {
		return
	}
	_ = s.writeInput("\x03")
}

type outputWriter struct {
	output chan<- []byte
	done   <-chan struct{}
	wake   func()
}

func (w outputWriter) Write(p []byte) (int, error) {
	// Prefer shutdown even when the queue still has space.
	select {
	case <-w.done:
		return 0, io.ErrClosedPipe
	default:
	}
	select {
	case <-w.done:
		return 0, io.ErrClosedPipe
	case w.output <- append([]byte(nil), p...):
		if w.wake != nil {
			w.wake()
		}
		return len(p), nil
	}
}
