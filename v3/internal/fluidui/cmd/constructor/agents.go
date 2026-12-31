package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/automation"
	"github.com/wailsapp/wails/v3/internal/fluidui/constructor"
	"github.com/wailsapp/wails/v3/internal/fluidui/stage"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// agentAddress is where an agent finds Constructor, so that a configuration added once
// goes on working. It is next to the 8765 the templates give a running application. If
// something else has it, any free port will do: the instructions give the real one.
const agentAddress = "127.0.0.1:8766"

// agentRequest is one component tool on its way to the UI goroutine.
type agentRequest struct {
	ctx    context.Context
	method string
	args   json.RawMessage
	result chan agentResult
}

type agentResult struct {
	reply automation.Reply
	err   error
}

// agentAutomation is Constructor's MCP handler: the shared session, with the editor's
// component tools added as cmd/terminal adds its own. It is the one server, whether
// -mcp started it for automation or a person asked for an agent.
type agentAutomation struct {
	*automation.Session
	editor *constructor.Editor
	queue  chan *agentRequest
	own    bool // a person is at the window: only the component tools

	mu      sync.Mutex
	clients []string
}

func newAgentAutomation(session *automation.Session, editor *constructor.Editor, own bool) *agentAutomation {
	return &agentAutomation{Session: session, editor: editor, queue: make(chan *agentRequest, 16), own: own}
}

// Update runs what is waiting on the UI goroutine, where the editor lives.
func (a *agentAutomation) Update(app *fluidui.UI) bool {
	changed := a.Session.Update(app)
	for range 16 {
		select {
		case request := <-a.queue:
			if err := request.ctx.Err(); err != nil {
				request.result <- agentResult{err: err}
				continue
			}
			invoke := a.editor.InvokeComponentTool
			switch {
			case constructor.IsTourTool(request.method):
				invoke = a.editor.InvokeTourTool
			case constructor.IsCommandTool(request.method):
				invoke = a.editor.InvokeCommandTool
			}
			reply, err := invoke(request.method, request.args)
			request.result <- agentResult{reply, err}
			changed = true
		default:
			return changed
		}
	}
	return changed
}

func (a *agentAutomation) AutomationTools() []automation.ToolDefinition {
	return slices.Concat(constructor.ComponentTools(), constructor.TourTools(), constructor.CommandTools())
}

// OnlyOwnTools keeps a person's Constructor out of an agent's hands: it builds components
// and runs the editor's commands, and it does not get their mouse, their keyboard or their
// close button. The commands that are a person's to run, Quit among them, refuse it.
func (a *agentAutomation) OnlyOwnTools() bool { return a.own }

func (a *agentAutomation) Invoke(ctx context.Context, method string, args json.RawMessage) (automation.Reply, error) {
	if !constructor.IsComponentTool(method) && !constructor.IsTourTool(method) && !constructor.IsCommandTool(method) {
		if a.own {
			return automation.Reply{}, fmt.Errorf("unknown tool %q", method)
		}
		return a.Session.Invoke(ctx, method, args)
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	request := &agentRequest{ctx: ctx, method: method, args: append(json.RawMessage(nil), args...), result: make(chan agentResult, 1)}
	select {
	case <-ctx.Done():
		return automation.Reply{}, ctx.Err()
	case a.queue <- request:
	}
	select {
	case <-ctx.Done():
		return automation.Reply{}, ctx.Err()
	case result := <-request.result:
		if result.err != nil || result.reply.Crop == nil {
			return result.reply, result.err
		}
		return a.picture(ctx, result.reply)
	}
}

// picture takes the frame now on screen and cuts out the part the reply asked for.
func (a *agentAutomation) picture(ctx context.Context, reply automation.Reply) (automation.Reply, error) {
	frame, err := a.Session.Invoke(ctx, "screenshot", json.RawMessage(`{}`))
	if err != nil {
		return reply, fmt.Errorf("the window could not be captured: %w", err)
	}
	width, _ := a.editorSize()
	cropped, err := cropPicture(frame.PNG, *reply.Crop, width)
	if err != nil {
		return reply, err
	}
	reply.PNG, reply.Crop = cropped, nil
	return reply, nil
}

func (a *agentAutomation) editorSize() (float64, float64) {
	b := a.editor.UI.Viewport
	return b.W, b.H
}

// cropPicture cuts a rectangle in logical pixels out of a PNG of a window that wide.
func cropPicture(data []byte, area fluidui.Rect, logicalWidth float64) ([]byte, error) {
	picture, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	bounds := picture.Bounds()
	if logicalWidth <= 0 {
		return nil, errors.New("the window has no size yet")
	}
	scale := float64(bounds.Dx()) / logicalWidth
	cut := image.Rect(int(area.X*scale), int(area.Y*scale), int((area.X+area.W)*scale), int((area.Y+area.H)*scale)).Intersect(bounds)
	if cut.Empty() {
		return nil, errors.New("that part of the window is not on screen")
	}
	out := image.NewRGBA(image.Rect(0, 0, cut.Dx(), cut.Dy()))
	draw.Draw(out, out.Bounds(), picture, cut.Min, draw.Src)
	var buffer bytes.Buffer
	if err := png.Encode(&buffer, out); err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}

// ClientConnected and ClientDisconnected are what the connection state is made of: the
// handshake a client really finished, not a guess from a call it made.
func (a *agentAutomation) ClientConnected(name string) {
	a.mu.Lock()
	a.clients = append(a.clients, name)
	a.mu.Unlock()
	a.editor.UI.Post(func() {})
}

func (a *agentAutomation) ClientDisconnected(name string) {
	a.mu.Lock()
	if index := slices.Index(a.clients, name); index >= 0 {
		a.clients = slices.Delete(a.clients, index, index+1)
	}
	a.mu.Unlock()
	a.editor.UI.Post(func() {})
}

func (a *agentAutomation) client() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	if len(a.clients) == 0 {
		return ""
	}
	return a.clients[len(a.clients)-1]
}

// agentLink is constructor.AgentLink: the server, opened when asked for and closed again.
type agentLink struct {
	h       *host
	serving *agentAutomation
	url     string
	token   string
	stop    func()
	// before is the automation the window had when the server opened, such as the one
	// WAILS_FLUIDUI_MCP gives every window. It goes on being served beside the agent's,
	// and has the window to itself again when the agent's closes.
	before stage.AppAutomation
}

// Start opens the server, on the window that is already open. It never listens beyond
// this computer: startServer takes a loopback address or refuses.
func (l *agentLink) Start() (string, error) {
	if l.serving != nil {
		return l.url, nil
	}
	session, err := automation.NewSession(l.h.opt.captureDir)
	if err != nil {
		return "", err
	}
	session.RealClipboard = true
	serving := newAgentAutomation(session, l.h.editor, true)
	token, err := agentToken(l.h.opt.state)
	if err != nil {
		session.Close()
		return "", err
	}
	url, stop, err := serve(serving, agentAddress, token)
	if err != nil {
		url, stop, err = serve(serving, "127.0.0.1:0", token)
	}
	if err != nil {
		session.Close()
		return "", err
	}
	l.serving, l.url, l.token, l.stop = serving, url, token, func() { stop(); session.Close() }
	host := l.h.view.Host(uihost.Key{})
	l.before = host.Automation
	host.Automation = alongside(l.before, serving)
	l.h.view.Invalidate()
	return url, nil
}

// Stop closes what Start opened. It runs on the UI goroutine, so nothing is mid-frame.
func (l *agentLink) Stop() {
	if l.serving == nil || l.stop == nil {
		return
	}
	l.h.view.Host(uihost.Key{}).Automation, l.before = l.before, nil
	stop := l.stop
	l.serving, l.url, l.stop = nil, "", nil
	go stop() // a client's call in progress has to be let go, and that takes a moment
}

// Token is what a client has to send, once the server is open.
func (l *agentLink) Token() string { return l.token }

func (l *agentLink) Client() string {
	if l.serving == nil {
		return ""
	}
	return l.serving.client()
}

// agentToken is this computer's token for the agent server. It is kept, in a file only
// this user can read, because an agent's config outlives the window that showed it.
func agentToken(state string) (string, error) {
	if state == "" {
		state = constructor.StateFolder()
	}
	if state == "" {
		return "", errors.New("no folder to keep the agent token in")
	}
	path := filepath.Join(state, "agent-token")
	if data, err := os.ReadFile(path); err == nil && len(bytes.TrimSpace(data)) >= 32 {
		return string(bytes.TrimSpace(data)), nil
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	token := hex.EncodeToString(raw)
	if err := os.MkdirAll(state, 0o700); err != nil {
		return "", err
	}
	if err := os.WriteFile(path, []byte(token+"\n"), 0o600); err != nil {
		return "", err
	}
	return token, nil
}

// serve listens on a loopback address and returns the URL a client uses. With a token, it
// serves only those who send it.
func serve(handler automation.Handler, address, token string) (string, func(), error) {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return "", nil, fmt.Errorf("--mcp requires loopback host:port: %w", err)
	}
	ip := net.ParseIP(host)
	if ip == nil || !ip.IsLoopback() {
		return "", nil, fmt.Errorf("--mcp must use a literal loopback IP")
	}
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return "", nil, err
	}
	routes := automation.HTTPHandler(handler)
	if token != "" {
		routes = automation.RequireToken(routes, token)
	}
	server := &http.Server{Handler: routes, ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second}
	go func() {
		if err := server.Serve(listener); err != http.ErrServerClosed {
			logMCP(err)
		}
	}()
	return fmt.Sprintf("http://%s/mcp", listener.Addr()), func() { server.Close() }, nil
}

// alongside serves the agent's automation and the one the window already had, so that
// opening the agent server does not leave the other's clients waiting for a frame.
func alongside(before, agent stage.AppAutomation) stage.AppAutomation {
	if before == nil {
		return agent
	}
	return bothAutomations{before, agent}
}

// bothAutomations is two automations on one window. Each sees every frame and every
// update, and either may hold the pointer or the keyboard while it plays input.
type bothAutomations [2]stage.AppAutomation

func (b bothAutomations) Update(app *fluidui.UI) bool {
	first := b[0].Update(app)
	return b[1].Update(app) || first
}

func (b bothAutomations) NeedsFrame(now time.Time) bool {
	return b[0].NeedsFrame(now) || b[1].NeedsFrame(now)
}

func (b bothAutomations) Capture(pixels *image.RGBA, now time.Time) {
	for _, a := range b {
		if a.NeedsFrame(now) {
			a.Capture(pixels, now)
		}
	}
}

func (b bothAutomations) CaptureFailed(err error) {
	for _, a := range b {
		a.CaptureFailed(err)
	}
}

func (b bothAutomations) OwnsPointer() bool {
	for _, a := range b {
		if owner, ok := a.(stage.PointerOwner); ok && owner.OwnsPointer() {
			return true
		}
	}
	return false
}

func (b bothAutomations) BlocksPhysicalInput() bool {
	for _, a := range b {
		if gate, ok := a.(stage.PhysicalInputGate); ok && gate.BlocksPhysicalInput() {
			return true
		}
	}
	return false
}

func (b bothAutomations) DrawOverlay(r *fluidui.Renderer, app *fluidui.UI) {
	for _, a := range b {
		if painter, ok := a.(stage.AutomationOverlay); ok {
			painter.DrawOverlay(r, app)
		}
	}
}
