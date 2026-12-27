package datasource_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewtrace"
	"github.com/wailsapp/wails/v3/internal/hangguard"
)

// runningTable runs a built slice as a development run, with the address a tool reads
// its window through, and reads what a bound table shows below its heading, once it
// shows rows: columns cells a row. The run starts from no database, and ends with the
// test.
func runningTable(t *testing.T, program, project, table string, columns int) [][]string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	must(t, err)
	address := listener.Addr().String()
	must(t, listener.Close())
	ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
	defer cancel()
	run := exec.Command(program)
	run.Dir = project
	run.Env = append(append(os.Environ(), homeEnvironment(filepath.Join(project, "inspected"))...), viewtrace.AutomationEnv+"="+address)
	if runtime.GOOS == "linux" && os.Getenv("WAILS_FLUIDUI_SOFTWARE") == "" {
		// A software device, as a picture wails3 shot asks for works with: a headless
		// compositor, such as a pixman cage, has no EGL to draw with. macOS has no
		// software device, and always Metal.
		run.Env = append(run.Env, "WAILS_FLUIDUI_SOFTWARE=1")
	}
	output, err := os.Create(filepath.Join(project, "inspected.log"))
	must(t, err)
	defer output.Close()
	run.Stdout, run.Stderr = output, output
	must(t, run.Start())
	exited := make(chan error, 1)
	go func() { exited <- run.Wait() }()
	ended := false // the app's end has been read from exited, and its log shown
	defer func() {
		switch {
		case ended:
		case !t.Failed():
			_ = run.Process.Kill()
			<-exited
		default:
			// Where it was stuck, if it was, is in its log.
			hangguard.Quit(run, exited)
			if log, err := os.ReadFile(output.Name()); err == nil {
				t.Logf("the app said:\n%s", log)
			}
		}
	}()
	ended, err = serving(ctx, "http://"+address+"/mcp", exited)
	switch {
	case ended:
		log, _ := os.ReadFile(output.Name())
		t.Fatalf("the app ended before serving %s: %v\n%s", address, err, log)
	case err != nil:
		t.Fatalf("the app never served %s: %v", address, err)
	}
	client, err := mcp.NewClient(&mcp.Implementation{Name: "stock-app-test", Version: "1"}, nil).Connect(ctx,
		&mcp.StreamableClientTransport{Endpoint: "http://" + address + "/mcp"}, nil)
	must(t, err)
	defer client.Close()
	for {
		result, err := client.CallTool(ctx, &mcp.CallToolParams{Name: "inspect", Arguments: map[string]any{}})
		if err == nil && !result.IsError {
			var seen struct {
				Widgets []struct {
					ID   string `json:"id"`
					Text string `json:"text"`
				} `json:"widgets"`
			}
			must(t, json.Unmarshal([]byte(result.Content[0].(*mcp.TextContent).Text), &seen))
			texts := map[string]string{}
			for _, widget := range seen.Widgets {
				texts[widget.ID] = widget.Text
			}
			var rows [][]string
			for slot := 0; ; slot++ {
				var cells []string
				for col := range columns {
					cell, found := texts[fmt.Sprintf("%s::rows:row:%d:cell%d", viewdoc.WidgetID(table), slot, col)]
					if !found {
						break
					}
					cells = append(cells, cell)
				}
				if len(cells) < columns {
					break
				}
				rows = append(rows, cells)
			}
			if len(rows) > 0 {
				return rows
			}
		}
		if ctx.Err() != nil {
			t.Fatalf("the running app's %s showed no rows: %v", table, err)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// serving waits until url answers, the app ends, which it reads from exited, or ctx
// ends: a request the app takes and never answers ends with ctx. ended says the app
// ended, with err its end.
func serving(ctx context.Context, url string, exited <-chan error) (ended bool, err error) {
	for {
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return false, err
		}
		response, err := http.DefaultClient.Do(request)
		if err == nil {
			response.Body.Close()
			return false, nil
		}
		select {
		case end := <-exited:
			return true, end
		default:
		}
		if ctx.Err() != nil {
			return false, err
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// The wait for a running app to serve ends at its deadline, even when the app takes
// the connection and never answers.
func TestTheWaitForAnAppToServeEndsAtItsDeadline(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	must(t, err)
	held := make(chan net.Conn, 64)
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			held <- conn
		}
	}()
	t.Cleanup(func() {
		listener.Close()
		for {
			select {
			case conn := <-held:
				conn.Close()
			default:
				return
			}
		}
	})
	ctx, cancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
	defer cancel()
	waited := make(chan error, 1)
	go func() {
		_, err := serving(ctx, "http://"+listener.Addr().String()+"/mcp", nil)
		waited <- err
	}()
	select {
	case err := <-waited:
		if err == nil {
			t.Fatal("an app that never answered served")
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the wait outlived its deadline by ten seconds: the request does not end with it")
	}
}
