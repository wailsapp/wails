package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"image/color"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/automation"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/inpututil"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/demosurface"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/gpudevice"
	"github.com/wailsapp/wails/v3/internal/fluidui/stage"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func main() {
	if err := run(); err != nil {
		log.Print(err)
		os.Exit(1)
	}
}

func run() error {
	frames := flag.Int("frames", 0, "exit after a bounded number of updates; zero stays open")
	mcpAddress := flag.String("mcp", "", "serve app automation MCP on a loopback host:port")
	captureDirectory := flag.String("capture-dir", "", "directory for MCP screenshots and recordings")
	replayTapePath := flag.String("replay-tape", "", "replay a terminal JSONL tape instead of starting a shell")
	flag.Parse()
	if *frames < 0 {
		return fmt.Errorf("frame limit cannot be negative")
	}
	const width, height = 1280, 800
	const columns, rows = 120, 32
	app := &terminalApp{ui: fluidui.NewUI(), output: make(chan []byte, 128)}
	root := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Percent(100), Height: fluidui.Percent(100)},
		fluidui.NewFlex(fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(0), MinHeight: fluidui.Px(0)}).ID("terminal-body")).ID("terminal-root")
	root.Widget.Paint = func(r *fluidui.Renderer, bounds fluidui.Rect) {
		r.Fill(bounds, 0, color.NRGBA{R: 10, G: 14, B: 22, A: 255})
	}
	if err := app.ui.AddTree(root); err != nil {
		return err
	}
	palette := fluidui.TerminalDarkTheme()
	terminal, err := app.ui.AddTerminal(fluidui.TerminalOptions{
		ID: "terminal", Parent: "terminal-body", Flex: &fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(0), MinHeight: fluidui.Px(0)},
		Columns: columns, Rows: rows, Scrollback: 4000, FontSize: 14, Theme: &palette, OnInput: app.input, OnResponse: app.respond,
		OnTitle: gpu.SetWindowTitle, OnLocalEchoChanged: app.setLocalEcho, OnResize: app.resizeFromTerminal,
	})
	if err != nil {
		return fmt.Errorf("create terminal component: %w", err)
	}
	app.terminal = terminal
	policy, err := gpudevice.Configure(false)
	if err != nil {
		return err
	}
	surface := &demosurface.Surface{Theme: fluidui.Theme{Dark: true}, Options: gpudraw.Options{SystemFonts: true}}
	renderer, err := surface.Resize(width, height, stage.DefaultRenderScale())
	if err != nil {
		return err
	}
	renderer.Font = string(fluidui.MonospaceFont)
	app.ui.MeasureWidget = renderer.MeasureWidget
	if err := app.ui.Layout(fluidui.Rect{W: width, H: height}); err != nil {
		return err
	}
	app.ui.FocusWidget(app.terminal.Root().ID)
	if *replayTapePath != "" {
		data, err := os.ReadFile(*replayTapePath)
		if err != nil {
			return fmt.Errorf("read terminal tape: %w", err)
		}
		app.playback, err = parseTerminalTape(data)
		if err != nil {
			return fmt.Errorf("load terminal tape: %w", err)
		}
		app.playback.started = time.Now()
		app.columns, app.rows = app.playback.columns, app.playback.rows
		if err := app.terminal.Resize(app.columns, app.rows); err != nil {
			return fmt.Errorf("size terminal for tape: %w", err)
		}
	} else {
		app.startShell(columns, rows)
		if app.shell == nil {
			return fmt.Errorf("start interactive shell")
		}
	}
	defer app.close()
	game := &terminalGame{Stage: &stage.Stage{
		UI: app.ui, Renderer: renderer, Width: width, Height: height, OnDemand: app.playback == nil, FrameLimit: *frames,
		Tick: app.tick, GPUFrame: func() *gpu.Image { return surface.Backend.Image() }, ResizeRendererWithScale: surface.Resize,
		NativeInputObserver: app.recordNativeInput,
	}, app: app, policy: policy}
	app.game = game.Stage
	defer game.Close()
	stopAutomation, err := startTerminalAutomation(game.Stage, app, *mcpAddress, *captureDirectory)
	if err != nil {
		return fmt.Errorf("start MCP automation: %w", err)
	}
	defer stopAutomation()
	gpu.SetWindowSize(width, height)
	gpu.SetWindowSizeLimits(640, 400, 4096, 2160)
	gpu.SetWindowResizingMode(gpu.WindowResizingModeEnabled)
	stage.SyncToDisplay()
	gpu.SetWindowTitle("fluidui · Standalone Terminal")
	if *frames > 0 {
		gpu.SetRunnableOnUnfocused(true)
		game.RenderScale = stage.DefaultRenderScale()
	}
	if err := gpu.RunGameWithOptions(game, &gpu.RunGameOptions{GraphicsLibrary: policy.GraphicsLibrary()}); err != nil {
		return err
	}
	stats := surface.Backend.Stats()
	if !game.verified || game.DrawCount == 0 || stats.DrawCalls == 0 {
		return fmt.Errorf("terminal ended without a verified GPU frame")
	}
	log.Printf("Terminal rendered %d frames with %d draw submissions", game.DrawCount, stats.DrawCalls)
	return nil
}

func startTerminalAutomation(game *stage.Stage, app *terminalApp, address, directory string) (func(), error) {
	if address == "" {
		return func() {}, nil
	}
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return nil, fmt.Errorf("--mcp requires a loopback host:port: %w", err)
	}
	ip := net.ParseIP(host)
	if ip == nil || !ip.IsLoopback() {
		return nil, fmt.Errorf("--mcp address must use a literal loopback IP")
	}
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return nil, err
	}
	session, err := automation.NewSession(directory)
	if err != nil {
		_ = listener.Close()
		return nil, err
	}
	handler := &terminalAutomation{
		base: session, app: app, queue: make(chan *terminalAutomationRequest, 32),
		tapes: make(map[string][]byte),
	}
	game.Automation = handler
	gpu.SetRunnableOnUnfocused(true)
	server := &http.Server{Handler: automation.HTTPHandler(handler), ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second}
	go func() {
		if err := server.Serve(listener); err != http.ErrServerClosed {
			log.Printf("MCP: %v", err)
		}
	}()
	log.Printf("MCP app automation: http://%s/mcp", listener.Addr())
	return func() { _ = server.Close(); session.Close() }, nil
}

type terminalApp struct {
	ui          *fluidui.UI
	terminal    *fluidui.Terminal
	shell       *terminalShell
	shellEnv    string
	output      chan []byte
	columns     int
	rows        int
	modeColumns int
	tape        *terminalTapeRecorder
	playback    *terminalTapePlayback
	game        *stage.Stage
}

func (a *terminalApp) startShell(columns, rows int) {
	a.columns, a.rows = columns, rows
	var command *exec.Cmd
	commandEnv := terminalShellEnvironment(os.Environ())
	if runtime.GOOS == "windows" {
		command = exec.Command("cmd.exe", "/Q", "/D")
	} else {
		command = exec.Command("/bin/sh")
		envPath, err := writeSyntaxCatShellEnv()
		if err != nil {
			log.Printf("configure syntax-aware cat: %v", err)
		} else {
			a.shellEnv = envPath
			commandEnv = append(commandEnv, "ENV="+envPath)
		}
	}
	command.Env = append(commandEnv, "PS1=$ ")
	pty, err := startTerminal(command, columns, rows)
	if err != nil {
		if a.shellEnv != "" {
			_ = os.Remove(a.shellEnv)
			a.shellEnv = ""
		}
		log.Printf("start terminal shell: %v", err)
		return
	}
	a.shell = &terminalShell{command: command, pty: pty}
	go func() {
		buffer := make([]byte, 32*1024)
		for {
			n, err := pty.Read(buffer)
			if n > 0 {
				a.output <- append([]byte(nil), buffer[:n]...)
			}
			if err != nil {
				return
			}
		}
	}()
	go func() { _ = waitTerminal(command) }()
}

func terminalShellEnvironment(environment []string) []string {
	filtered := make([]string, 0, len(environment)+2)
	for _, entry := range environment {
		key, _, _ := strings.Cut(entry, "=")
		if key == "NO_COLOR" || key == "TERM" || key == "COLORTERM" {
			continue
		}
		filtered = append(filtered, entry)
	}
	return append(filtered, "TERM=xterm-256color", "COLORTERM=truecolor")
}

func (a *terminalApp) input(text string) {
	if a.tape != nil {
		a.tape.event("input", []byte(text), 0, 0)
	}
	if a.playback != nil {
		return
	}
	if a.shell == nil {
		return
	}
	if text == "\x03" && a.terminal.CopySelection() {
		return
	}
	if text == "\x16" {
		a.ui.ReadClipboardText(func(value string, err error) {
			if err == nil && value != "" {
				_ = a.terminal.SendPaste(value)
			}
		})
		return
	}
	_, _ = a.shell.pty.Write([]byte(text))
}

func (a *terminalApp) recordNativeInput(event stage.NativeInputEvent) {
	if a.tape == nil {
		return
	}
	data, err := json.Marshal(event)
	if err != nil {
		return
	}
	a.tape.event("native", data, 0, 0)
}

func (a *terminalApp) respond(data string) {
	if a.tape != nil {
		a.tape.event("response", []byte(data), 0, 0)
	}
	if a.shell != nil && data != "" {
		_, _ = a.shell.pty.Write([]byte(data))
	}
}

func (a *terminalApp) setLocalEcho(enabled bool) {
	if a.shell == nil {
		return
	}
	if err := a.shell.pty.SetLocalEcho(enabled); err != nil {
		log.Printf("set terminal PTY local echo: %v", err)
	}
}

func (a *terminalApp) pasteAt(x, y float64) bool {
	bounds, ok := a.ui.Bounds(a.terminal.Root().ID)
	if !ok || !bounds.Contains(x, y) || a.ui.Clipboard == nil {
		return false
	}
	a.ui.ReadClipboardText(func(value string, err error) {
		if err == nil && value != "" && a.shell != nil {
			_ = a.terminal.SendPaste(value)
		}
	})
	return true
}

func (a *terminalApp) tick() bool {
	changed := false
	if a.playback != nil {
		changed = a.playback.applyDue(a, time.Now())
		if a.playback.next >= len(a.playback.records) {
			a.playback = nil
			if a.game != nil {
				a.game.OnDemand = true
			}
		}
	}
	if a.playback != nil {
		for {
			select {
			case <-a.output:
			default:
				return changed
			}
		}
	}
	if bounds := a.terminal.Root().Bounds; bounds.W > 0 && bounds.H > 0 {
		const fontSize, lineHeight = 14.0, 22.0
		cellWidth := fluidui.TerminalCellWidth(fontSize)
		columns := max(40, min(240, int((bounds.W-16)/cellWidth)))
		if a.modeColumns != 0 {
			columns = a.modeColumns
		}
		rows := max(5, min(60, int((bounds.H-16)/lineHeight)))
		if columns != a.columns || rows != a.rows {
			a.columns, a.rows = columns, rows
			if a.tape != nil {
				a.tape.event("resize", nil, columns, rows)
			}
			if err := a.terminal.Resize(columns, rows); err != nil {
				log.Printf("resize terminal screen: %v", err)
			} else if a.shell != nil {
				if err := a.shell.pty.Resize(columns, rows); err != nil {
					log.Printf("resize host terminal: %v", err)
				}
			}
			changed = true
		}
	}
	for {
		select {
		case chunk := <-a.output:
			if len(chunk) != 0 {
				if a.tape != nil {
					a.tape.event("output", chunk, 0, 0)
				}
				_, _ = a.terminal.Write(chunk)
				changed = true
			}
		default:
			return changed
		}
	}
}

func (a *terminalApp) resizeFromTerminal(columns, rows int) {
	a.modeColumns = columns
	a.columns, a.rows = columns, rows
	if a.tape != nil {
		a.tape.event("resize", nil, columns, rows)
	}
	if a.shell != nil {
		if err := a.shell.pty.Resize(columns, rows); err != nil {
			log.Printf("resize host terminal from DEC column mode: %v", err)
		}
	}
}

func (a *terminalApp) close() {
	if a.shell != nil {
		_ = a.shell.command.Process.Kill()
		_ = a.shell.pty.Close()
	}
	if a.shellEnv != "" {
		_ = os.Remove(a.shellEnv)
	}
}

func writeSyntaxCatShellEnv() (string, error) {
	file, err := os.CreateTemp("", "fluidui-terminal-*.sh")
	if err != nil {
		return "", err
	}
	name := file.Name()
	if _, err := file.WriteString(syntaxCatShellFunction); err != nil {
		_ = file.Close()
		_ = os.Remove(name)
		return "", err
	}
	if err := file.Close(); err != nil {
		_ = os.Remove(name)
		return "", err
	}
	return name, nil
}

const syntaxCatShellFunction = `cat() {
  if [ "$#" -gt 0 ]; then
    fluidui_highlightable=1
    for fluidui_file do
      case "$fluidui_file" in -*|-) fluidui_highlightable=0; break ;; esac
      if [ ! -f "$fluidui_file" ]; then fluidui_highlightable=0; break; fi
    done
    if [ "$fluidui_highlightable" -eq 1 ]; then
      fluidui_status=0
      for fluidui_file do
        fluidui_language=
        case "$fluidui_file" in
          *.[Gg][Oo]) fluidui_language=go ;;
          *.[Jj][Ss][Oo][Nn]|*.[Jj][Ss][Oo][Nn][Ll]) fluidui_language=json ;;
          *.[Jj][Ss]|*.[Mm][Jj][Ss]|*.[Cc][Jj][Ss]|*.[Jj][Ss][Xx]) fluidui_language=javascript ;;
          *.[Tt][Ss]|*.[Mm][Tt][Ss]|*.[Cc][Tt][Ss]|*.[Tt][Ss][Xx]) fluidui_language=typescript ;;
          *.[Pp][Yy]|*.[Pp][Yy][Ww]) fluidui_language=python ;;
          *.[Ss][Hh]|*.[Bb][Aa][Ss][Hh]|*.[Zz][Ss][Hh]|*/.bashrc|.bashrc|*/.zshrc|.zshrc|*/.profile|.profile) fluidui_language=shell ;;
        esac
        if [ -n "$fluidui_language" ]; then
          printf '\033]777;fluidui;cat;%s\007' "$fluidui_language"
          command cat "$fluidui_file"
          fluidui_status=$?
          printf '\033]777;fluidui;end\007'
        else
          command cat "$fluidui_file"
          fluidui_status=$?
        fi
      done
      return "$fluidui_status"
    fi
  fi
  command cat "$@"
}
`

type terminalGame struct {
	*stage.Stage
	app      *terminalApp
	policy   *gpudevice.Policy
	verified bool
}

func (g *terminalGame) Update() error {
	if !g.verified {
		device, err := g.policy.Verify()
		if err != nil {
			return err
		}
		log.Printf("Terminal renderer: %s", device.String())
		g.verified = true
	}
	if err := g.Stage.Update(); err != nil {
		return err
	}
	if inpututil.IsMouseButtonJustPressed(gpu.MouseButtonRight) {
		x, y := gpu.CursorPosition()
		if g.app.pasteAt(float64(x), float64(y)) {
			g.Invalidate()
		}
	}
	return nil
}
