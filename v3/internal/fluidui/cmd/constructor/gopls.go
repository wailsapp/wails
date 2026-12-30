package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/constructor"
)

// goplsPackage is what the offer to install gopls installs.
const goplsPackage = "golang.org/x/tools/gopls@latest"

const (
	goplsStartLimit    = 45 * time.Second // a first load reads the whole module
	goplsCompleteLimit = 8 * time.Second
	goplsMostItems     = 60
)

// findGopls looks where go install puts it as well as on PATH, because a person's PATH
// does not always have that.
func findGopls() (string, error) {
	if path, err := exec.LookPath("gopls"); err == nil {
		return path, nil
	}
	for _, variable := range []string{"GOBIN", "GOPATH"} {
		output, err := exec.Command("go", "env", variable).Output()
		if err != nil {
			continue
		}
		folder := strings.TrimSpace(string(output))
		if folder == "" {
			continue
		}
		if variable == "GOPATH" {
			folder = filepath.Join(filepath.SplitList(folder)[0], "bin")
		}
		path := filepath.Join(folder, goplsBinary(runtime.GOOS))
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			return path, nil
		}
	}
	return "", constructor.ErrNoCompletion
}

// goplsBinary is what go install names it.
func goplsBinary(system string) string {
	if system == "windows" {
		return "gopls.exe"
	}
	return "gopls"
}

// goplsSessions keeps one gopls per project, which holds the module's types once loaded.
var goplsSessions = struct {
	sync.Mutex
	byRoot map[string]*goplsSession
}{byRoot: map[string]*goplsSession{}}

func goplsFor(root string) (*goplsSession, error) {
	goplsSessions.Lock()
	defer goplsSessions.Unlock()
	if session := goplsSessions.byRoot[root]; session != nil && !session.gone() {
		return session, nil
	}
	path, err := findGopls()
	if err != nil {
		return nil, err
	}
	session, err := startGopls(path, root)
	if err != nil {
		return nil, err
	}
	goplsSessions.byRoot[root] = session
	return session, nil
}

// goplsRunning is the session of a project if one is up, without starting one.
func goplsRunning(root string) *goplsSession {
	goplsSessions.Lock()
	defer goplsSessions.Unlock()
	if session := goplsSessions.byRoot[root]; session != nil && !session.gone() {
		return session
	}
	return nil
}

// closeGopls ends every session, for when Constructor does.
func closeGopls() {
	goplsSessions.Lock()
	defer goplsSessions.Unlock()
	for root, session := range goplsSessions.byRoot {
		session.close()
		delete(goplsSessions.byRoot, root)
	}
}

// goplsSession speaks the language server protocol to one gopls over its standard
// streams. Requests may come from any goroutine.
type goplsSession struct {
	cmd     *exec.Cmd
	stdin   io.WriteCloser
	root    string
	mu      sync.Mutex
	next    int
	waiting map[int]chan goplsAnswer
	opened  map[string]int // the version of each document gopls has
	failed  error
	ready   chan struct{}
	loaded  bool // gopls has answered once, so it has read the module
	// syncing keeps each document's versions in the order they are numbered, when
	// completion and checking send text from different goroutines.
	syncing sync.Mutex
	// diagnostics is what gopls last published for each document, and stamp counts
	// the publications, so that an editor polling it copies only what is new.
	diagnostics map[string][]constructor.Diagnostic
	stamp       uint64
}

type goplsAnswer struct {
	Result json.RawMessage `json:"result"`
	Error  *struct {
		Message string `json:"message"`
	} `json:"error"`
}

func startGopls(path, root string) (*goplsSession, error) {
	cmd := exec.Command(path)
	cmd.Dir = root
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start gopls: %w", err)
	}
	s := &goplsSession{cmd: cmd, stdin: stdin, root: root, waiting: map[int]chan goplsAnswer{}, opened: map[string]int{}, ready: make(chan struct{}), diagnostics: map[string][]constructor.Diagnostic{}}
	go s.read(stdout)
	go s.initialize()
	return s, nil
}

func fileURI(path string) string { return slashedURI(filepath.ToSlash(path)) }

// slashedURI is a file URI, whose path starts with a slash even for a Windows drive.
func slashedURI(path string) string {
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return (&url.URL{Scheme: "file", Path: path}).String()
}

// uriPath is the file a file URI names, on this system.
func uriPath(uri string) (string, bool) {
	parsed, err := url.Parse(uri)
	if err != nil || parsed.Scheme != "file" {
		return "", false
	}
	return slashedPath(parsed.Path, runtime.GOOS), true
}

// slashedPath undoes slashedURI's leading slash before a Windows drive.
func slashedPath(path, system string) string {
	if system == "windows" && len(path) > 2 && path[0] == '/' && path[2] == ':' {
		path = path[1:]
	}
	if system == "windows" {
		return strings.ReplaceAll(path, "/", `\`)
	}
	return path
}

func (s *goplsSession) initialize() {
	defer close(s.ready)
	ctx, cancel := context.WithTimeout(context.Background(), goplsStartLimit)
	defer cancel()
	params := map[string]any{
		"processId": os.Getpid(), "rootUri": fileURI(s.root),
		"capabilities":     map[string]any{"textDocument": map[string]any{"completion": map[string]any{"completionItem": map[string]any{"snippetSupport": false}}}},
		"workspaceFolders": []map[string]string{{"uri": fileURI(s.root), "name": filepath.Base(s.root)}},
	}
	if _, err := s.call(ctx, "initialize", params); err != nil {
		s.fail(err)
		return
	}
	if err := s.notify("initialized", map[string]any{}); err != nil {
		s.fail(err)
	}
}

func (s *goplsSession) fail(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.failed == nil {
		s.failed = err
	}
}

func (s *goplsSession) gone() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.failed != nil
}

func (s *goplsSession) close() {
	_ = s.stdin.Close()
	if s.cmd.Process != nil {
		_ = s.cmd.Process.Kill()
	}
}

func (s *goplsSession) write(message map[string]any) error {
	message["jsonrpc"] = "2.0"
	body, err := json.Marshal(message)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err = fmt.Fprintf(s.stdin, "Content-Length: %d\r\n\r\n%s", len(body), body)
	return err
}

func (s *goplsSession) notify(method string, params any) error {
	return s.write(map[string]any{"method": method, "params": params})
}

func (s *goplsSession) call(ctx context.Context, method string, params any) (json.RawMessage, error) {
	s.mu.Lock()
	s.next++
	id := s.next
	answer := make(chan goplsAnswer, 1)
	s.waiting[id] = answer
	s.mu.Unlock()
	if err := s.write(map[string]any{"id": id, "method": method, "params": params}); err != nil {
		return nil, err
	}
	select {
	case a := <-answer:
		if a.Error != nil {
			return nil, errors.New(a.Error.Message)
		}
		return a.Result, nil
	case <-ctx.Done():
		s.mu.Lock()
		delete(s.waiting, id)
		s.mu.Unlock()
		_ = s.notify("$/cancelRequest", map[string]any{"id": id})
		return nil, ctx.Err()
	}
}

// read takes messages off gopls, and answers what it asks with what a client without
// those features says. A server's questions left hanging would stall it.
func (s *goplsSession) read(stdout io.Reader) {
	in := bufio.NewReader(stdout)
	for {
		length := 0
		for {
			line, err := in.ReadString('\n')
			if err != nil {
				s.fail(fmt.Errorf("gopls stopped: %w", err))
				return
			}
			line = strings.TrimSpace(line)
			if line == "" {
				break
			}
			if value, ok := strings.CutPrefix(line, "Content-Length: "); ok {
				length, _ = strconv.Atoi(value)
			}
		}
		body := make([]byte, length)
		if _, err := io.ReadFull(in, body); err != nil {
			s.fail(fmt.Errorf("gopls stopped: %w", err))
			return
		}
		var message struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
			Params json.RawMessage `json:"params"`
			goplsAnswer
		}
		if json.Unmarshal(body, &message) != nil {
			continue
		}
		if message.Method == "textDocument/publishDiagnostics" {
			s.publish(message.Params)
			continue
		}
		if message.Method != "" {
			if len(message.ID) > 0 {
				_ = s.write(map[string]any{"id": message.ID, "result": nil})
			}
			continue
		}
		id, err := strconv.Atoi(string(message.ID))
		if err != nil {
			continue
		}
		s.mu.Lock()
		answer := s.waiting[id]
		delete(s.waiting, id)
		s.mu.Unlock()
		if answer != nil {
			answer <- message.goplsAnswer
		}
	}
}

// publish keeps what gopls found in one document. Each publication replaces the last
// for that document, and they arrive in the order gopls made them.
func (s *goplsSession) publish(params json.RawMessage) {
	var published struct {
		URI         string `json:"uri"`
		Diagnostics []struct {
			Range struct {
				Start struct {
					Line int `json:"line"`
				} `json:"start"`
			} `json:"range"`
			Severity int    `json:"severity"`
			Message  string `json:"message"`
		} `json:"diagnostics"`
	}
	if json.Unmarshal(params, &published) != nil {
		return
	}
	file, ok := uriPath(published.URI)
	if !ok {
		return
	}
	var found []constructor.Diagnostic
	for _, d := range published.Diagnostics {
		// 1 is an error and 2 a warning; information and hints are not problems.
		if d.Severity != 0 && d.Severity > 2 {
			continue
		}
		found = append(found, constructor.Diagnostic{File: file, Line: d.Range.Start.Line + 1, Message: d.Message, Warning: d.Severity == 2})
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(found) == 0 && len(s.diagnostics[published.URI]) == 0 {
		return
	}
	if len(found) == 0 {
		delete(s.diagnostics, published.URI)
	} else {
		s.diagnostics[published.URI] = found
	}
	s.stamp = goplsStamps.Add(1)
}

// goplsStamps numbers publications across sessions, so a restarted gopls never repeats
// a stamp an editor already has.
var goplsStamps atomic.Uint64

// found is every diagnostic gopls holds, by file and line, unless since is already
// the latest stamp.
func (s *goplsSession) found(since uint64) (uint64, []constructor.Diagnostic, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stamp == since {
		return since, nil, false
	}
	var all []constructor.Diagnostic
	for _, list := range s.diagnostics {
		all = append(all, list...)
	}
	sort.SliceStable(all, func(i, j int) bool {
		if all[i].File != all[j].File {
			return all[i].File < all[j].File
		}
		return all[i].Line < all[j].Line
	})
	return s.stamp, all, true
}

// waitReady waits for gopls to have started, and says if it could not.
func (s *goplsSession) waitReady() error {
	ctx, cancel := context.WithTimeout(context.Background(), goplsStartLimit)
	defer cancel()
	select {
	case <-s.ready:
	case <-ctx.Done():
		return ctx.Err()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.failed
}

// drop hands a document back to the disk, for text the editor no longer holds.
func (s *goplsSession) drop(file string) error {
	uri := fileURI(file)
	s.syncing.Lock()
	defer s.syncing.Unlock()
	s.mu.Lock()
	_, known := s.opened[uri]
	delete(s.opened, uri)
	s.mu.Unlock()
	if !known {
		return nil
	}
	return s.notify("textDocument/didClose", map[string]any{"textDocument": map[string]any{"uri": uri}})
}

// sync gives gopls the text as it stands in the editor, saved or not.
func (s *goplsSession) sync(file, text string) error {
	uri := fileURI(file)
	s.syncing.Lock()
	defer s.syncing.Unlock()
	s.mu.Lock()
	version, known := s.opened[uri]
	s.opened[uri] = version + 1
	s.mu.Unlock()
	if !known {
		return s.notify("textDocument/didOpen", map[string]any{"textDocument": map[string]any{"uri": uri, "languageId": "go", "version": 1, "text": text}})
	}
	return s.notify("textDocument/didChange", map[string]any{
		"textDocument":   map[string]any{"uri": uri, "version": version + 1},
		"contentChanges": []map[string]any{{"text": text}},
	})
}

type goplsItem struct {
	Label      string `json:"label"`
	Kind       int    `json:"kind"`
	Detail     string `json:"detail"`
	SortText   string `json:"sortText"`
	FilterText string `json:"filterText"`
	InsertText string `json:"insertText"`
	TextEdit   *struct {
		NewText string `json:"newText"`
	} `json:"textEdit"`
}

func (s *goplsSession) complete(file, text string, line, character int) ([]constructor.Completion, error) {
	if err := s.waitReady(); err != nil {
		return nil, err
	}
	if err := s.sync(file, text); err != nil {
		return nil, err
	}
	// The first answer waits for gopls to read the module.
	s.mu.Lock()
	limit := goplsStartLimit
	if s.loaded {
		limit = goplsCompleteLimit
	}
	s.mu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	result, err := s.call(ctx, "textDocument/completion", map[string]any{
		"textDocument": map[string]any{"uri": fileURI(file)},
		"position":     map[string]any{"line": line, "character": character},
	})
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	s.loaded = true
	s.mu.Unlock()
	var list struct {
		Items []goplsItem `json:"items"`
	}
	if len(result) == 0 || string(result) == "null" {
		return nil, nil
	}
	if err := json.Unmarshal(result, &list); err != nil {
		return nil, err
	}
	completions := make([]constructor.Completion, 0, min(len(list.Items), goplsMostItems))
	for _, item := range list.Items[:min(len(list.Items), goplsMostItems)] {
		insert := item.InsertText
		if item.TextEdit != nil {
			insert = item.TextEdit.NewText
		}
		if insert == "" {
			insert = item.Label
		}
		completions = append(completions, constructor.Completion{Label: item.Label, Detail: item.Detail, Insert: insert, Kind: completionKind(item.Kind)})
	}
	return completions, nil
}

// completionKind is the protocol's number as a word the list can show.
func completionKind(kind int) string {
	switch kind {
	case 2, 3, 4:
		return "func"
	case 5, 10:
		return "field"
	case 6:
		return "var"
	case 7, 8, 22:
		return "type"
	case 9:
		return "package"
	case 14:
		return "keyword"
	case 21:
		return "const"
	}
	return ""
}

// Complete asks gopls what can go at a place in text that may not be saved.
func (goCode) Complete(view, file, text string, line, character int) ([]constructor.Completion, error) {
	project, err := projectDirectory(view)
	if err != nil {
		return nil, err
	}
	session, err := goplsFor(project)
	if err != nil {
		return nil, err
	}
	if !filepath.IsAbs(file) {
		file = filepath.Join(project, file)
	}
	return session.complete(file, text, line, character)
}

// SyncText gives gopls the text of a file as the editor holds it, so that it checks
// that as it is typed. It starts gopls for the project if it is not running.
func (goCode) SyncText(view, file, text string) error {
	project, err := projectDirectory(view)
	if err != nil {
		return err
	}
	session, err := goplsFor(project)
	if err != nil {
		return err
	}
	if !filepath.IsAbs(file) {
		file = filepath.Join(project, file)
	}
	if err := session.waitReady(); err != nil {
		return err
	}
	return session.sync(file, text)
}

// DropText lets gopls read a file from the disk again.
func (goCode) DropText(view, file string) error {
	project, err := projectDirectory(view)
	if err != nil {
		return err
	}
	session := goplsRunning(project)
	if session == nil {
		return nil
	}
	if !filepath.IsAbs(file) {
		file = filepath.Join(project, file)
	}
	return session.drop(file)
}

// Diagnostics is what gopls last found in the project, if it is running.
func (goCode) Diagnostics(view string, since uint64) (uint64, []constructor.Diagnostic, bool) {
	project, err := projectDirectory(view)
	if err != nil {
		return since, nil, false
	}
	session := goplsRunning(project)
	if session == nil {
		if since == 0 {
			return 0, nil, false
		}
		return 0, nil, true // gopls stopped: what it found has gone with it
	}
	return session.found(since)
}

// InstallCompletion is what the offer runs: go install, as a person would.
func (goCode) InstallCompletion() error {
	cmd := exec.Command("go", "install", goplsPackage)
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	if output, err := cmd.CombinedOutput(); err != nil {
		lines := strings.Split(strings.TrimSpace(string(output)), "\n")
		return fmt.Errorf("go install %s: %s", goplsPackage, lines[len(lines)-1])
	}
	return nil
}
