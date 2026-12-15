package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/textproto"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/constructor"
)

// delvePackage is what the offer to install the debugger installs.
const delvePackage = "github.com/go-delve/delve/cmd/dlv@latest"

// dapWait bounds one request. Delve answers at once, but for evaluating an expression
// that calls a function, which runs the application's code.
const dapWait = 20 * time.Second

// dapSession speaks the Debug Adapter Protocol to the Delve a debug run starts, as the
// application's debugger. Requests may come from any goroutine; events go to events.
type dapSession struct {
	conn    net.Conn
	writeMu sync.Mutex
	mu      sync.Mutex
	seq     int
	pending map[int]chan dapMessage
	events  chan<- constructor.DebugEvent
	done    chan struct{}
	err     error
	closing sync.Once
	// built and real are where the build's paths and the files' real paths differ,
	// as /home/x and /var/home/x where /home is a link: Delve matches a breakpoint's
	// file by the name the build used, and the editor names files as they really are.
	built, real string
}

type dapMessage struct {
	Seq        int             `json:"seq"`
	Type       string          `json:"type"`
	Command    string          `json:"command,omitempty"`
	Event      string          `json:"event,omitempty"`
	RequestSeq int             `json:"request_seq,omitempty"`
	Success    bool            `json:"success,omitempty"`
	Message    string          `json:"message,omitempty"`
	Body       json.RawMessage `json:"body,omitempty"`
}

// connectDebugger is the editor's DebugConnect: it reaches the Delve at address and
// attaches to the application it holds. Breakpoints come next, then Start.
func connectDebugger(ctx context.Context, address string, events chan<- constructor.DebugEvent) (constructor.Debugger, error) {
	var dialer net.Dialer
	conn, err := dialer.DialContext(ctx, "tcp", address)
	if err != nil {
		return nil, err
	}
	s := &dapSession{conn: conn, pending: map[int]chan dapMessage{}, events: events, done: make(chan struct{})}
	go s.read()
	if _, err := s.call(ctx, "initialize", map[string]any{"clientID": "constructor", "clientName": "Wails Constructor", "adapterID": "go", "linesStartAt1": true, "columnsStartAt1": true, "pathFormat": "path", "supportsVariableType": true}); err != nil {
		s.Close()
		return nil, err
	}
	if _, err := s.call(ctx, "attach", map[string]any{"request": "attach", "mode": "remote"}); err != nil {
		s.Close()
		return nil, err
	}
	s.learnPaths(ctx)
	return s, nil
}

// learnPaths finds how the build named files: Delve says where main.main is, in the
// build's words, and the file's real path says what that stands for.
func (s *dapSession) learnPaths(ctx context.Context) {
	data, err := s.call(ctx, "setFunctionBreakpoints", map[string]any{"breakpoints": []map[string]any{{"name": "main.main"}}})
	_, _ = s.call(ctx, "setFunctionBreakpoints", map[string]any{"breakpoints": []map[string]any{}})
	if err != nil {
		return
	}
	var body struct {
		Breakpoints []struct {
			Source struct {
				Path string `json:"path"`
			} `json:"source"`
		} `json:"breakpoints"`
	}
	if json.Unmarshal(data, &body) != nil || len(body.Breakpoints) == 0 {
		return
	}
	built := body.Breakpoints[0].Source.Path
	real, err := filepath.EvalSymlinks(built)
	if built == "" || err != nil {
		return
	}
	s.built, s.real = pathDifference(filepath.Clean(built), real)
}

// pathDifference is where two names for one file differ: what is left of each once
// the end they share is taken off.
func pathDifference(built, real string) (string, string) {
	b, r := strings.Split(built, string(filepath.Separator)), strings.Split(real, string(filepath.Separator))
	for len(b) > 1 && len(r) > 1 && b[len(b)-1] == r[len(r)-1] {
		b, r = b[:len(b)-1], r[:len(r)-1]
	}
	return strings.Join(b, string(filepath.Separator)), strings.Join(r, string(filepath.Separator))
}

// builtPath is a file as the build named it.
func (s *dapSession) builtPath(file string) string {
	if s.real != s.built && s.real != "" {
		if rest, ok := strings.CutPrefix(file, s.real); ok && (rest == "" || strings.HasPrefix(rest, string(filepath.Separator))) {
			return s.built + rest
		}
	}
	return file
}

func (s *dapSession) write(message map[string]any) error {
	data, err := json.Marshal(message)
	if err != nil {
		return err
	}
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	_ = s.conn.SetWriteDeadline(time.Now().Add(dapWait))
	if _, err := fmt.Fprintf(s.conn, "Content-Length: %d\r\n\r\n", len(data)); err != nil {
		return err
	}
	_, err = s.conn.Write(data)
	return err
}

func (s *dapSession) call(ctx context.Context, command string, arguments any) (json.RawMessage, error) {
	s.mu.Lock()
	if s.err != nil {
		s.mu.Unlock()
		return nil, s.err
	}
	s.seq++
	seq := s.seq
	answer := make(chan dapMessage, 1)
	s.pending[seq] = answer
	s.mu.Unlock()
	if arguments == nil {
		arguments = map[string]any{}
	}
	if err := s.write(map[string]any{"seq": seq, "type": "request", "command": command, "arguments": arguments}); err != nil {
		s.fail(err)
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, dapWait)
	defer cancel()
	select {
	case message := <-answer:
		if !message.Success {
			return nil, dapError(command, message)
		}
		return message.Body, nil
	case <-s.done:
		return nil, s.closedErr()
	case <-ctx.Done():
		s.mu.Lock()
		delete(s.pending, seq)
		s.mu.Unlock()
		return nil, fmt.Errorf("the debugger did not answer %s: %w", command, ctx.Err())
	}
}

// dapError is the debugger's own words for a request it refused, which name what was
// wrong with an expression or a breakpoint.
func dapError(command string, message dapMessage) error {
	var body struct {
		Error struct {
			Format string `json:"format"`
		} `json:"error"`
	}
	_ = json.Unmarshal(message.Body, &body)
	text := body.Error.Format
	if text == "" {
		text = message.Message
	}
	if text == "" {
		text = command + " failed"
	}
	return errors.New(text)
}

func (s *dapSession) read() {
	reader := textproto.NewReader(bufio.NewReader(s.conn))
	for {
		headers, err := reader.ReadMIMEHeader()
		if err != nil {
			s.fail(err)
			return
		}
		length, err := strconv.Atoi(headers.Get("Content-Length"))
		if err != nil || length < 0 {
			s.fail(fmt.Errorf("the debugger sent a message without its length"))
			return
		}
		data := make([]byte, length)
		if _, err := io.ReadFull(reader.R, data); err != nil {
			s.fail(err)
			return
		}
		var message dapMessage
		if err := json.Unmarshal(data, &message); err != nil {
			continue
		}
		switch message.Type {
		case "response":
			s.mu.Lock()
			answer := s.pending[message.RequestSeq]
			delete(s.pending, message.RequestSeq)
			s.mu.Unlock()
			if answer != nil {
				answer <- message
			}
		case "event":
			if event, ok := debugEvent(message); ok {
				s.send(event)
			}
		}
	}
}

func (s *dapSession) send(event constructor.DebugEvent) {
	select {
	case s.events <- event:
	case <-s.done:
	}
}

// debugEvent is what the editor hears of one of Delve's events.
func debugEvent(message dapMessage) (constructor.DebugEvent, bool) {
	switch message.Event {
	case "stopped":
		var body struct {
			Reason      string `json:"reason"`
			Description string `json:"description"`
			Text        string `json:"text"`
			ThreadID    int    `json:"threadId"`
		}
		_ = json.Unmarshal(message.Body, &body)
		text := body.Text
		if text == "" {
			text = body.Description
		}
		return constructor.DebugEvent{Kind: constructor.DebugStopped, Thread: body.ThreadID, Reason: body.Reason, Text: text}, true
	case "continued":
		return constructor.DebugEvent{Kind: constructor.DebugContinued}, true
	case "output":
		var body struct {
			Category string `json:"category"`
			Output   string `json:"output"`
			Source   struct {
				Path string `json:"path"`
			} `json:"source"`
			Line int `json:"line"`
		}
		_ = json.Unmarshal(message.Body, &body)
		return constructor.DebugEvent{Kind: constructor.DebugOutput, Category: body.Category, Text: logpointText(body.Output), File: body.Source.Path, Line: body.Line}, true
	case "exited":
		var body struct {
			ExitCode int `json:"exitCode"`
		}
		_ = json.Unmarshal(message.Body, &body)
		return constructor.DebugEvent{Kind: constructor.DebugExited, ExitCode: body.ExitCode}, true
	case "terminated":
		return constructor.DebugEvent{Kind: constructor.DebugTerminated}, true
	}
	return constructor.DebugEvent{}, false
}

func (s *dapSession) fail(err error) {
	s.closing.Do(func() {
		s.mu.Lock()
		s.err = err
		s.mu.Unlock()
		close(s.done)
		_ = s.conn.Close()
		go func() { s.events <- constructor.DebugEvent{Kind: constructor.DebugClosed, Err: err} }()
	})
}

func (s *dapSession) closedErr() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.err == nil || errors.Is(s.err, io.EOF) || errors.Is(s.err, net.ErrClosed) {
		return errors.New("the debugger has gone: the app stopped or is being rebuilt")
	}
	return s.err
}

func (s *dapSession) request(command string, arguments any) (json.RawMessage, error) {
	return s.call(context.Background(), command, arguments)
}

func (s *dapSession) SetBreakpoints(file string, breakpoints []constructor.Breakpoint) ([]constructor.BreakpointResult, error) {
	list := make([]map[string]any, 0, len(breakpoints))
	for _, b := range breakpoints {
		entry := map[string]any{"line": b.Line}
		if b.Condition != "" {
			entry["condition"] = b.Condition
		}
		if b.HitCondition != "" {
			entry["hitCondition"] = b.HitCondition
		}
		if b.LogMessage != "" {
			entry["logMessage"] = b.LogMessage
		}
		list = append(list, entry)
	}
	data, err := s.request("setBreakpoints", map[string]any{"source": map[string]any{"path": s.builtPath(file), "name": filepath.Base(file)}, "breakpoints": list})
	if err != nil {
		return nil, err
	}
	var body struct {
		Breakpoints []struct {
			Verified bool   `json:"verified"`
			Line     int    `json:"line"`
			Message  string `json:"message"`
		} `json:"breakpoints"`
	}
	if err := json.Unmarshal(data, &body); err != nil {
		return nil, err
	}
	results := make([]constructor.BreakpointResult, len(body.Breakpoints))
	for i, b := range body.Breakpoints {
		results[i] = constructor.BreakpointResult{Line: b.Line, Verified: b.Verified, Message: b.Message}
		if i < len(breakpoints) && b.Line == 0 {
			results[i].Line = breakpoints[i].Line
		}
	}
	return results, nil
}

func (s *dapSession) SetPanicBreak(on bool) error {
	filters := []string{}
	if on {
		filters = []string{"unrecovered-panic", "runtime-error"}
	}
	_, err := s.request("setExceptionBreakpoints", map[string]any{"filters": filters})
	return err
}

func (s *dapSession) Start() error {
	_, err := s.request("configurationDone", nil)
	return err
}

func (s *dapSession) step(command string, thread int) error {
	_, err := s.request(command, map[string]any{"threadId": thread})
	return err
}

func (s *dapSession) Continue(thread int) error { return s.step("continue", thread) }
func (s *dapSession) Next(thread int) error     { return s.step("next", thread) }
func (s *dapSession) StepIn(thread int) error   { return s.step("stepIn", thread) }
func (s *dapSession) StepOut(thread int) error  { return s.step("stepOut", thread) }
func (s *dapSession) Pause(thread int) error    { return s.step("pause", thread) }

func (s *dapSession) Threads() ([]constructor.DebugThread, error) {
	data, err := s.request("threads", nil)
	if err != nil {
		return nil, err
	}
	var body struct {
		Threads []constructor.DebugThread `json:"threads"`
	}
	err = json.Unmarshal(data, &body)
	return body.Threads, err
}

func (s *dapSession) Stack(thread int) ([]constructor.DebugFrame, error) {
	data, err := s.request("stackTrace", map[string]any{"threadId": thread, "startFrame": 0, "levels": 50})
	if err != nil {
		return nil, err
	}
	var body struct {
		StackFrames []struct {
			ID     int    `json:"id"`
			Name   string `json:"name"`
			Line   int    `json:"line"`
			Source struct {
				Path string `json:"path"`
			} `json:"source"`
			PresentationHint string `json:"presentationHint"`
		} `json:"stackFrames"`
	}
	if err := json.Unmarshal(data, &body); err != nil {
		return nil, err
	}
	frames := make([]constructor.DebugFrame, len(body.StackFrames))
	for i, f := range body.StackFrames {
		frames[i] = constructor.DebugFrame{ID: f.ID, Name: f.Name, File: f.Source.Path, Line: f.Line, Subtle: f.PresentationHint == "subtle"}
	}
	return frames, nil
}

func (s *dapSession) Scopes(frame int) ([]constructor.DebugScope, error) {
	data, err := s.request("scopes", map[string]any{"frameId": frame})
	if err != nil {
		return nil, err
	}
	var body struct {
		Scopes []struct {
			Name               string `json:"name"`
			VariablesReference int    `json:"variablesReference"`
		} `json:"scopes"`
	}
	if err := json.Unmarshal(data, &body); err != nil {
		return nil, err
	}
	scopes := make([]constructor.DebugScope, len(body.Scopes))
	for i, scope := range body.Scopes {
		scopes[i] = constructor.DebugScope{Name: scope.Name, Reference: scope.VariablesReference}
	}
	return scopes, nil
}

type dapVariable struct {
	Name               string `json:"name"`
	Value              string `json:"value"`
	Result             string `json:"result"`
	Type               string `json:"type"`
	VariablesReference int    `json:"variablesReference"`
	IndexedVariables   int    `json:"indexedVariables"`
	NamedVariables     int    `json:"namedVariables"`
}

func (v dapVariable) variable() constructor.DebugVariable {
	value := v.Value
	if value == "" {
		value = v.Result
	}
	return constructor.DebugVariable{Name: v.Name, Value: value, Type: v.Type, Reference: v.VariablesReference, Indexed: v.IndexedVariables, Named: v.NamedVariables}
}

func (s *dapSession) Variables(reference int) ([]constructor.DebugVariable, error) {
	return s.variables(map[string]any{"variablesReference": reference})
}

func (s *dapSession) MoreVariables(reference, start, count int) ([]constructor.DebugVariable, error) {
	return s.variables(map[string]any{"variablesReference": reference, "filter": "indexed", "start": start, "count": count})
}

func (s *dapSession) variables(arguments map[string]any) ([]constructor.DebugVariable, error) {
	data, err := s.request("variables", arguments)
	if err != nil {
		return nil, err
	}
	var body struct {
		Variables []dapVariable `json:"variables"`
	}
	if err := json.Unmarshal(data, &body); err != nil {
		return nil, err
	}
	variables := make([]constructor.DebugVariable, len(body.Variables))
	for i, v := range body.Variables {
		variables[i] = v.variable()
	}
	return variables, nil
}

func (s *dapSession) Evaluate(expression string, frame int) (constructor.DebugVariable, error) {
	arguments := map[string]any{"expression": expression, "context": "watch"}
	if frame > 0 {
		arguments["frameId"] = frame
	}
	data, err := s.request("evaluate", arguments)
	if err != nil {
		return constructor.DebugVariable{}, err
	}
	var body dapVariable
	if err := json.Unmarshal(data, &body); err != nil {
		return constructor.DebugVariable{}, err
	}
	result := body.variable()
	result.Name = expression
	return result, nil
}

// Close ends the session and, with it, the application and Delve: a debug run is
// Constructor's, and the dev loop is waiting on Delve to know the app has gone.
func (s *dapSession) Close() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_, _ = s.call(ctx, "disconnect", map[string]any{"terminateDebuggee": true})
	s.fail(net.ErrClosed)
}

// Detach leaves the application running, for when the run goes on without a debugger.
func (s *dapSession) Detach() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_, _ = s.call(ctx, "disconnect", map[string]any{"terminateDebuggee": false})
	s.fail(net.ErrClosed)
}

// findDelve looks where go install puts dlv as well as on PATH, as for gopls.
func findDelve() (string, error) {
	name := "dlv"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	if path, err := exec.LookPath(name); err == nil {
		return path, nil
	}
	if output, err := exec.Command("go", "env", "GOBIN", "GOPATH").Output(); err == nil {
		lines := strings.Split(strings.TrimSpace(string(output)), "\n")
		var folders []string
		if len(lines) > 0 && strings.TrimSpace(lines[0]) != "" {
			folders = append(folders, strings.TrimSpace(lines[0]))
		}
		if len(lines) > 1 {
			for _, path := range filepath.SplitList(strings.TrimSpace(lines[1])) {
				folders = append(folders, filepath.Join(path, "bin"))
			}
		}
		for _, folder := range folders {
			if info, err := os.Stat(filepath.Join(folder, name)); err == nil && info.Mode().IsRegular() {
				return filepath.Join(folder, name), nil
			}
		}
	}
	return "", errors.New("Delve, the Go debugger, is not installed")
}

// installDelve is what the offer runs: go install, as a person would.
func installDelve() error {
	cmd := exec.Command("go", "install", delvePackage)
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("go install %s: %v: %s", delvePackage, err, strings.TrimSpace(string(output)))
	}
	return nil
}

// logpointText is a logpoint's message without the goroutine Delve writes before it,
// "> [Go 1]: ".
func logpointText(text string) string {
	if strings.HasPrefix(text, "> [Go ") {
		if at := strings.Index(text, "]: "); at > 0 {
			return text[at+3:]
		}
	}
	return text
}
