//go:build linux

package setupwizard

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fakeDocker serves the Docker API on a unix socket in a temp directory.
func fakeDocker(t *testing.T, handler http.HandlerFunc) {
	t.Helper()
	socket := filepath.Join(t.TempDir(), "d.sock")
	listener, err := net.Listen("unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	server := &http.Server{Handler: handler}
	go server.Serve(listener)
	saved := dockerSocketPath
	dockerSocketPath = socket
	t.Cleanup(func() {
		server.Close()
		dockerSocketPath = saved
	})
}

func (w *Wizard) snapshotDocker() DockerStatus {
	w.dockerMu.RLock()
	defer w.dockerMu.RUnlock()
	return w.dockerStatus
}

func waitFor(t *testing.T, ok func() bool) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for !ok() {
		if time.Now().After(deadline) {
			t.Fatal("timed out")
		}
		time.Sleep(2 * time.Millisecond)
	}
}

func TestDockerAPIPullProgressGolden(t *testing.T) {
	bin, _ := hermetic(t)
	stub(t, bin, "docker", dockerStub)
	events := []string{
		`{"status":"Pulling from wailsapp/wails-cross","id":""}`,
		`{"status":"Pulling fs layer","id":"a"}`,
		`{"status":"Pulling fs layer","id":"b"}`,
		`{"status":"Downloading","id":"a","progressDetail":{"current":524288,"total":1048576}}`,
		`{"status":"Downloading","id":"b","progressDetail":{"current":1048576,"total":3145728}}`,
		`{"status":"Download complete","id":"a"}`,
		`{"status":"Download complete","id":"b"}`,
		`{"status":"Extracting","id":"a","progressDetail":{"current":524288,"total":1048576}}`,
		`{"status":"Pull complete","id":"a"}`,
		`{"status":"Already exists","id":"c"}`,
		`{"status":"Pull complete","id":"b"}`,
	}
	step, ack := make(chan struct{}), make(chan struct{})
	var requested string
	fakeDocker(t, func(rw http.ResponseWriter, r *http.Request) {
		requested = r.Method + " " + r.URL.String()
		rw.(http.Flusher).Flush()
		for _, event := range events {
			<-step
			fmt.Fprintln(rw, event)
			rw.(http.Flusher).Flush()
		}
		<-ack
	})
	w := New()
	w.dockerStatus.PullStatus = "pulling"
	finished := make(chan error, 1)
	go func() { finished <- w.pullViaDockerAPI() }()
	var out strings.Builder
	previous := w.snapshotDocker()
	for _, event := range events {
		step <- struct{}{}
		// Every event in this script changes the status.
		waitFor(t, func() bool { return w.snapshotDocker() != previous })
		previous = w.snapshotDocker()
		fmt.Fprintf(&out, "%s\n  %d%% %q total=%d done=%d layers=%d/%d\n", event, previous.PullProgress, previous.PullMessage, previous.BytesTotal, previous.BytesDone, previous.LayersDone, previous.LayerCount)
	}
	close(ack)
	if err := <-finished; err != nil {
		t.Fatal(err)
	}
	final := w.snapshotDocker()
	fmt.Fprintf(&out, "request: %s\nfinal: %s %d%% %q built=%t size=%q\nlogs:\n%s", requested, final.PullStatus, final.PullProgress, final.PullMessage, final.ImageBuilt, final.ImageSize, w.dockerBuildLogs)
	golden(t, "docker-api-pull", out.String())
}

func TestDockerAPIFailures(t *testing.T) {
	hermetic(t)
	if err := New().pullViaDockerAPI(); err == nil || !strings.HasPrefix(err.Error(), "failed to connect to Docker API") {
		t.Errorf("no socket: %v", err)
	}
	for _, c := range []struct {
		name, body, want string
		code             int
	}{
		{"status", "", "Docker API returned status 500", 500},
		{"stream", "{broken", "docker API stream error", 200},
		{"event", `{"error":"denied"}`, "docker pull error: denied", 200},
	} {
		fakeDocker(t, func(rw http.ResponseWriter, r *http.Request) {
			rw.WriteHeader(c.code)
			io.WriteString(rw, c.body)
		})
		w := New()
		if err := w.pullViaDockerAPI(); err == nil || !strings.HasPrefix(err.Error(), c.want) {
			t.Errorf("%s: %v", c.name, err)
		}
		if c.name == "event" && (w.dockerStatus.PullStatus != "error" || w.dockerStatus.PullError != "denied") {
			t.Errorf("status = %+v", w.dockerStatus)
		}
	}
}

func TestDockerCLIPull(t *testing.T) {
	bin, _ := hermetic(t)
	stub(t, bin, "docker", `case "$1" in pull) echo "Pulling from x"; /bin/sleep 0.8; echo done;; images) echo 2GB;; esac`)
	w := New()
	finished := make(chan struct{})
	go func() { w.pullViaDockerCLI(); close(finished) }()
	waitFor(t, func() bool { return w.snapshotDocker().PullProgress > 0 })
	if got := w.snapshotDocker().PullMessage; got != "Downloading" {
		t.Errorf("message = %q", got)
	}
	<-finished
	if s := w.dockerStatus; s.PullStatus != "complete" || !s.ImageBuilt || s.ImageSize != "2GB" || w.dockerBuildLogs != "Pulling from x\ndone\n" {
		t.Errorf("status = %+v logs = %q", s, w.dockerBuildLogs)
	}

	stub(t, bin, "docker", "echo nope; exit 3")
	w = New()
	w.pullViaDockerCLI()
	if s := w.dockerStatus; s.PullStatus != "error" || s.PullError != "Pull failed: exit status 3" || s.PullMessage != "Failed" {
		t.Errorf("status = %+v", s)
	}

	hermetic(t)
	w = New()
	w.pullViaDockerCLI()
	if s := w.dockerStatus; s.PullStatus != "error" || !strings.HasPrefix(s.PullError, "Failed to start:") {
		t.Errorf("status = %+v", s)
	}
}

func TestDockerHandlersGolden(t *testing.T) {
	var out strings.Builder
	// The API socket does not exist, so builds fall back to the fake CLI.
	bin, _ := hermetic(t)
	w := New()
	fmt.Fprint(&out, "[not installed]\n", describe(t, call(t, w, "POST", "/api/docker/start-background", "")))
	stub(t, bin, "docker", `case "$1" in --version) echo "Docker version 2";; *) exit 1;; esac`)
	fmt.Fprint(&out, "[not running]\n", describe(t, call(t, w, "POST", "/api/docker/start-background", "")))
	stub(t, bin, "docker", dockerStub)
	fmt.Fprint(&out, "[already built]\n", describe(t, call(t, w, "POST", "/api/docker/start-background", "")))
	fmt.Fprint(&out, "[status]\n", describe(t, call(t, w, "GET", "/api/docker/status", "")))
	fmt.Fprint(&out, "[build with GET]\n", describe(t, call(t, w, "GET", "/api/docker/build", "")))
	fmt.Fprint(&out, "[build]\n", describe(t, call(t, w, "POST", "/api/docker/build", "")))
	w.buildWg.Wait()
	fmt.Fprint(&out, "[status after build]\n", describe(t, call(t, w, "GET", "/api/docker/status", "")))
	fmt.Fprint(&out, "[logs]\n", describe(t, call(t, w, "GET", "/api/docker/logs", "")))
	fmt.Fprint(&out, "[stream after build]\n", describe(t, call(t, w, "GET", "/api/docker/status/stream", "")))

	stub(t, bin, "docker", `case "$1" in --version) echo "Docker version 2";; info) ;; *) exit 1;; esac`)
	w = New()
	fmt.Fprint(&out, "[background start]\n", describe(t, call(t, w, "POST", "/api/docker/start-background", "")))
	w.buildWg.Wait()
	if s := w.snapshotDocker(); s.PullStatus != "error" {
		t.Errorf("status = %+v", s)
	}
	golden(t, "docker-handlers", out.String())
}

// A running pull is never restarted, and nothing starts once closing.
func TestDockerPullGuards(t *testing.T) {
	hermetic(t)
	for _, w := range []*Wizard{{stopping: true}, {dockerStatus: DockerStatus{PullStatus: "pulling"}}} {
		before := w.dockerStatus
		w.startDockerPull()
		w.buildWg.Wait()
		if w.dockerStatus != before {
			t.Errorf("status changed to %+v", w.dockerStatus)
		}
	}
	for status, want := range map[DockerStatus]string{
		{}: "not_installed", {Installed: true}: "not_running",
		{Installed: true, Running: true, ImageBuilt: true}: "already_built", {Installed: true, Running: true}: "unknown",
	} {
		if got := getDockerNotStartedReason(status); got != want {
			t.Errorf("reason(%+v) = %s", status, got)
		}
	}
	for n, want := range map[int64]string{0: "0.0 MB", 524288: "0.5 MB", 3 << 20: "3 MB"} {
		if got := formatBytesMB(n); got != want {
			t.Errorf("formatBytesMB(%d) = %s", n, got)
		}
	}
}

type noFlush struct{ http.ResponseWriter }

func TestDockerStream(t *testing.T) {
	w := New()
	response := httptest.NewRecorder()
	w.handleDockerStatusStream(noFlush{response}, httptest.NewRequest("GET", "/", nil))
	if response.Code != 500 {
		t.Errorf("code = %d", response.Code)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
	defer cancel()
	response = httptest.NewRecorder()
	w.handleDockerStatusStream(response, httptest.NewRequest("GET", "/", nil).WithContext(ctx))
	if strings.Count(response.Body.String(), "data: ") < 2 {
		t.Errorf("stream = %q", response.Body.String())
	}
	finished := make(chan struct{})
	response = httptest.NewRecorder()
	go func() {
		w.handleDockerStatusStream(response, httptest.NewRequest("GET", "/", nil))
		close(finished)
	}()
	time.Sleep(150 * time.Millisecond)
	w.dockerMu.Lock()
	w.dockerStatus.PullStatus = "complete"
	w.dockerMu.Unlock()
	select {
	case <-finished:
	case <-time.After(5 * time.Second):
		t.Fatal("stream did not end")
	}
}
