//go:build server && !ios && !android

package application

// serverApp.run is driven directly rather than through App.Run, which starts
// event readers that outlive the test.

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

// freePort reserves an ephemeral loopback port and releases it again. The
// server cannot be asked for port 0, which it reads as 8080.
func serverFreePort(t *testing.T) int {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	return listener.Addr().(*net.TCPAddr).Port
}

// start runs the server in the background and returns the channel carrying the
// result of run.
func (h *serverHarness) start() <-chan error {
	h.t.Helper()
	result := make(chan error, 1)
	done := make(chan struct{})
	go func() {
		defer close(done)
		result <- h.server.run()
	}()
	h.t.Cleanup(func() {
		h.app.cancel()
		select {
		case <-done:
		case <-time.After(10 * time.Second):
			h.t.Error("server did not stop")
		}
	})
	return result
}

func serverAwait(t *testing.T, result <-chan error) error {
	t.Helper()
	select {
	case err := <-result:
		return err
	case <-time.After(10 * time.Second):
		t.Fatal("run did not return")
		return nil
	}
}

func serverWaitForHealth(t *testing.T, client *http.Client, url string) {
	t.Helper()
	serverWaitFor(t, url, func() bool {
		resp, err := client.Get(url + "/health")
		if err != nil {
			return false
		}
		resp.Body.Close()
		return resp.StatusCode == http.StatusOK
	})
}

func serverWithOptions(options ServerOptions) func(*Options) {
	return func(o *Options) { o.Server = options }
}

// noKeepAlive keeps tests from leaving idle connections for a later server.
func serverNoKeepAlive(config *tls.Config) *http.Client {
	return &http.Client{
		Timeout:   5 * time.Second,
		Transport: &http.Transport{DisableKeepAlives: true, TLSClientConfig: config},
	}
}

func TestHeadlessServerResolveHost(t *testing.T) {
	var results []map[string]string
	for _, c := range []struct{ env, option string }{
		{"", ""}, {"", "192.0.2.1"}, {"0.0.0.0", ""}, {"0.0.0.0", "192.0.2.1"},
	} {
		t.Setenv("WAILS_SERVER_HOST", c.env)
		results = append(results, map[string]string{
			"env": c.env, "option": c.option, "host": resolveServerHost(ServerOptions{Host: c.option}),
		})
	}
	assertSnapshot(t, "server/resolve_host", results)
}

func TestHeadlessServerParsePort(t *testing.T) {
	results := map[string]string{}
	for _, input := range []string{"", "0", "1", "8080", "65535", "65536", "-1", "+80", " 80", "80a"} {
		port, err := parsePort(input)
		results[strconv.Quote(input)] = strconv.Itoa(port) + " " + serverErrorText(err)
	}
	assertSnapshot(t, "server/parse_port", results)
}

func TestHeadlessServerRunAndQuit(t *testing.T) {
	port := serverFreePort(t)
	var hooks []string
	h := newServerHarness(t, serverWithOptions(ServerOptions{Host: "127.0.0.1", Port: port}), func(o *Options) {
		o.OnShutdown = func() { hooks = append(hooks, "OnShutdown") }
		o.PostShutdown = func() { hooks = append(hooks, "PostShutdown") }
	})
	result := h.start()
	url := "http://127.0.0.1:" + strconv.Itoa(port)
	serverWaitForHealth(t, serverNoKeepAlive(nil), url)

	server := h.server.server
	timeouts := []string{server.ReadTimeout.String(), server.WriteTimeout.String(), server.IdleTimeout.String()}
	conn := h.dialEvents(url, "alpha")

	h.app.Quit()
	runErr := serverAwait(t, result)

	_, getErr := serverNoKeepAlive(nil).Get(url + "/health")
	// Shutting the HTTP server down does not touch upgraded connections.
	clientsAfterRun := h.clientCount()
	_ = conn.CloseNow()
	serverWaitFor(t, "the client to be removed", func() bool { return h.clientCount() == 0 })
	h.app.Quit() // a second Quit must not run the hooks again

	h.snapshot("server/run_and_quit", map[string]any{
		"defaultTimeouts":         timeouts,
		"runError":                serverErrorText(runErr),
		"listeningAfterRun":       getErr == nil,
		"eventClientsAfterRun":    clientsAfterRun,
		"shutdownHooks":           hooks,
		"applicationContextEnded": h.app.ctx.Err() != nil,
	})
}

func TestHeadlessServerRunEnvironmentOverrides(t *testing.T) {
	// Both are reserved before either is released, so that they differ.
	var ports [2]int
	var reserved [2]net.Listener
	for i := range reserved {
		listener, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		reserved[i], ports[i] = listener, listener.Addr().(*net.TCPAddr).Port
	}
	for _, listener := range reserved {
		listener.Close()
	}
	envPort, optionPort := ports[0], ports[1]
	for _, c := range []struct {
		name, env string
		want      int
	}{
		{"environment port wins", strconv.Itoa(envPort), envPort},
		{"invalid environment port is ignored", "not-a-port", optionPort},
	} {
		t.Run(c.name, func(t *testing.T) {
			// An unroutable configured host proves the environment one is used.
			h := newServerHarness(t, serverWithOptions(ServerOptions{
				Host: "192.0.2.1", Port: optionPort,
				ReadTimeout: time.Second, WriteTimeout: 2 * time.Second, IdleTimeout: 3 * time.Second,
				ShutdownTimeout: 4 * time.Second,
			}))
			t.Setenv("WAILS_SERVER_HOST", "127.0.0.1")
			t.Setenv("WAILS_SERVER_PORT", c.env)
			result := h.start()
			serverWaitForHealth(t, serverNoKeepAlive(nil), "http://127.0.0.1:"+strconv.Itoa(c.want))

			s := h.server.server
			if s.ReadTimeout != time.Second || s.WriteTimeout != 2*time.Second || s.IdleTimeout != 3*time.Second {
				t.Errorf("timeouts = %v %v %v", s.ReadTimeout, s.WriteTimeout, s.IdleTimeout)
			}
			h.app.cancel()
			if err := serverAwait(t, result); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestHeadlessServerRunListenErrors(t *testing.T) {
	taken, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer taken.Close()
	port := taken.Addr().(*net.TCPAddr).Port

	h := newServerHarness(t, serverWithOptions(ServerOptions{Host: "127.0.0.1", Port: port}))
	err = serverAwait(t, h.start())
	want := "failed to listen on 127.0.0.1:" + strconv.Itoa(port) + ": "
	if err == nil || !strings.HasPrefix(err.Error(), want) {
		t.Errorf("error = %v, want prefix %q", err, want)
	}

	// Current behaviour: host and port are joined without brackets, so a bare
	// IPv6 literal (which the host guard accepts) cannot be listened on.
	h.app.options.Server.Host = "::1"
	err = serverAwait(t, h.start())
	if err == nil || !strings.Contains(err.Error(), "too many colons") {
		t.Errorf("IPv6 host error = %v", err)
	}
}

func serverWriteCertificate(t *testing.T) (certFile, keyFile string, pool *x509.CertPool) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "headless"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		IPAddresses:  []net.IP{net.IPv4(127, 0, 0, 1)},
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	keyDER, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	certFile, keyFile = filepath.Join(dir, "cert.pem"), filepath.Join(dir, "key.pem")
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})
	if err := os.WriteFile(certFile, certPEM, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(keyFile, keyPEM, 0o600); err != nil {
		t.Fatal(err)
	}
	pool = x509.NewCertPool()
	pool.AppendCertsFromPEM(certPEM)
	return certFile, keyFile, pool
}

func TestHeadlessServerRunTLS(t *testing.T) {
	certFile, keyFile, pool := serverWriteCertificate(t)
	port := serverFreePort(t)
	h := newServerHarness(t, serverWithOptions(ServerOptions{
		Host: "127.0.0.1", Port: port, TLS: &TLSOptions{CertFile: certFile, KeyFile: keyFile},
	}))
	result := h.start()
	serverWaitForHealth(t, serverNoKeepAlive(&tls.Config{RootCAs: pool}), "https://127.0.0.1:"+strconv.Itoa(port))
	h.app.cancel()
	if err := serverAwait(t, result); err != nil {
		t.Fatal(err)
	}

	h.app.ctx, h.app.cancel = serverNewContext()
	h.app.options.Server.TLS = &TLSOptions{CertFile: filepath.Join(t.TempDir(), "missing"), KeyFile: keyFile}
	if err := serverAwait(t, h.start()); err == nil || !strings.Contains(err.Error(), "missing") {
		t.Errorf("missing certificate: error = %v", err)
	}
	// Current behaviour: run returns without closing its listener, so the port
	// stays bound.
	if listener, err := net.Listen("tcp", "127.0.0.1:"+strconv.Itoa(port)); err == nil {
		listener.Close()
		t.Error("the port was released after the failed TLS start")
	}
	_ = h.server.listener.Close()
}

// The interrupt is sent in a child process: App.Run, which other tests call,
// leaves its own signal handlers installed, and they would react to it too.
func TestHeadlessServerRunStopsOnInterrupt(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("a process cannot signal itself on Windows")
	}
	const child = "WAILS_TEST_INTERRUPT_CHILD"
	if os.Getenv(child) == "" {
		cmd := exec.CommandContext(serverTestContext(t), os.Args[0], "-test.run=^TestHeadlessServerRunStopsOnInterrupt$", "-test.v")
		cmd.Env = append(os.Environ(), child+"=1")
		output, err := cmd.CombinedOutput()
		if err != nil || !strings.Contains(string(output), "--- PASS: TestHeadlessServerRunStopsOnInterrupt") {
			t.Fatalf("child process: %v\n%s", err, output)
		}
		return
	}

	// Registered first, so the signal can never terminate the process.
	guard := make(chan os.Signal, 16)
	signal.Notify(guard, os.Interrupt)
	defer signal.Stop(guard)

	port := serverFreePort(t)
	h := newServerHarness(t, serverWithOptions(ServerOptions{Host: "127.0.0.1", Port: port}))
	result := h.start()
	serverWaitForHealth(t, serverNoKeepAlive(nil), "http://127.0.0.1:"+strconv.Itoa(port))

	self, err := os.FindProcess(os.Getpid())
	if err != nil {
		t.Fatal(err)
	}
	deadline := time.After(10 * time.Second)
	for {
		// run may not be waiting for signals yet, so send until it returns.
		if err := self.Signal(os.Interrupt); err != nil {
			t.Fatal(err)
		}
		select {
		case err := <-result:
			if err != nil {
				t.Error(err)
			}
			// Nothing else ends the context here, so the signal made run clean up.
			if h.app.ctx.Err() == nil {
				t.Error("run returned without cleaning up the app")
			}
			return
		case <-deadline:
			t.Fatal("run ignored the interrupt")
		case <-time.After(20 * time.Millisecond):
		}
	}
}
