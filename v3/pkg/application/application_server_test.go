//go:build server

package application

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// resetGlobalApp resets the global application state for testing
func resetGlobalApp() {
	globalApplication = nil
}

func TestServerMode_HealthEndpoint(t *testing.T) {
	resetGlobalApp()

	// Create a server mode app (server mode is enabled via build tag)
	app := New(Options{
		Name: "Test Server",
		Server: ServerOptions{
			Host: "127.0.0.1",
			Port: 18081, // Use specific port for this test
		},
		Assets: AssetOptions{
			Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
				w.Write([]byte("OK"))
			}),
		},
	})

	// Start app in background
	var wg sync.WaitGroup
	wg.Add(1)
	errCh := make(chan error, 1)
	go func() {
		defer wg.Done()
		errCh <- app.Run()
	}()

	// Wait for server to start
	time.Sleep(200 * time.Millisecond)

	// Test health endpoint
	resp, err := http.Get("http://127.0.0.1:18081/health")
	if err != nil {
		t.Fatalf("health check failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}

	// Shutdown
	app.Quit()

	// Wait for shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	select {
	case err := <-errCh:
		if err != nil {
			t.Errorf("app.Run() returned error: %v", err)
		}
	case <-ctx.Done():
		t.Error("timeout waiting for app shutdown")
	}
}

func TestServerMode_AssetServing(t *testing.T) {
	resetGlobalApp()

	testContent := "Hello from server mode!"

	app := New(Options{
		Name: "Test Assets",
		Server: ServerOptions{
			Host: "127.0.0.1",
			Port: 18082, // Use specific port for this test
		},
		Assets: AssetOptions{
			Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
				w.Write([]byte(testContent))
			}),
		},
	})

	errCh := make(chan error, 1)
	go func() {
		errCh <- app.Run()
	}()

	time.Sleep(200 * time.Millisecond)

	// Test asset serving
	resp, err := http.Get("http://127.0.0.1:18082/")
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}

	app.Quit()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	select {
	case <-errCh:
	case <-ctx.Done():
		t.Error("timeout waiting for app shutdown")
	}
}

func TestServerMode_Defaults(t *testing.T) {
	resetGlobalApp()

	app := New(Options{
		Name: "Test Defaults",
		Server: ServerOptions{
			Port: 18083, // Use specific port to avoid conflicts
		},
		Assets: AssetOptions{
			Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
			}),
		},
	})

	errCh := make(chan error, 1)
	go func() {
		errCh <- app.Run()
	}()

	time.Sleep(200 * time.Millisecond)

	// Should be listening on localhost:18083
	resp, err := http.Get("http://localhost:18083/health")
	if err != nil {
		t.Fatalf("request to address failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}

	app.Quit()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	select {
	case <-errCh:
	case <-ctx.Done():
		t.Error("timeout waiting for app shutdown")
	}
}

// useOwnAddress removes the overrides that would move the server away from the address a test waits for.
func useOwnAddress(t *testing.T) {
	t.Helper()
	t.Setenv("WAILS_SERVER_HOST", "")
	t.Setenv("WAILS_SERVER_PORT", "")
}

// waitForListener returns once addr accepts connections; run registers its signal channel before listening.
func waitForListener(t *testing.T, addr string) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if conn, err := net.Dial("tcp", addr); err == nil {
			_ = conn.Close()
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("server did not listen on %s", addr)
}

// freePort is a port nothing listens on, so the readiness check cannot be answered by another process.
func freePort(t *testing.T) int {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

// Code after a Quit may use what the hooks leave behind, so Quit returns only once they have finished. Run and Quit
// both wait for the open request here, and either can be the first to see it end, so this is tried several times.
func TestServerMode_QuitWaitsForShutdownHooks(t *testing.T) {
	useOwnAddress(t)
	for range 10 {
		resetGlobalApp()

		var done atomic.Bool
		port := freePort(t)
		entered := make(chan struct{})
		app := New(Options{
			Name:   "Test Server",
			Server: ServerOptions{Host: "127.0.0.1", Port: port},
			Assets: AssetOptions{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/slow" {
					close(entered)
					time.Sleep(50 * time.Millisecond)
				}
			})},
			OnShutdown: func() {
				time.Sleep(50 * time.Millisecond)
				done.Store(true)
			},
		})
		errCh := make(chan error, 1)
		go func() { errCh <- app.Run() }()
		waitForListener(t, fmt.Sprintf("127.0.0.1:%d", port))

		go func() {
			if resp, err := http.Get(fmt.Sprintf("http://127.0.0.1:%d/slow", port)); err == nil {
				_ = resp.Body.Close()
			}
		}()
		select {
		case <-entered:
		case <-time.After(3 * time.Second):
			t.Fatal("the request did not arrive")
		}

		app.Quit()
		if !done.Load() {
			t.Fatal("Quit returned before the OnShutdown hook finished")
		}
		select {
		case err := <-errCh:
			if err != nil {
				t.Fatalf("app.Run() returned error: %v", err)
			}
		case <-time.After(3 * time.Second):
			t.Fatal("timeout waiting for shutdown")
		}
	}
}

// A request that does not end holds up neither Quit nor Run for longer than ShutdownTimeout, and Run reports it.
func TestServerMode_QuitKeepsShutdownTimeout(t *testing.T) {
	useOwnAddress(t)
	resetGlobalApp()

	port := freePort(t)
	entered, release := make(chan struct{}), make(chan struct{})
	defer close(release)
	app := New(Options{
		Name:   "Test Server",
		Server: ServerOptions{Host: "127.0.0.1", Port: port, ShutdownTimeout: 100 * time.Millisecond},
		Assets: AssetOptions{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/stuck" {
				close(entered)
				<-release
			}
		})},
	})
	errCh := make(chan error, 1)
	go func() { errCh <- app.Run() }()
	waitForListener(t, fmt.Sprintf("127.0.0.1:%d", port))
	go func() {
		if resp, err := http.Get(fmt.Sprintf("http://127.0.0.1:%d/stuck", port)); err == nil {
			_ = resp.Body.Close()
		}
	}()
	select {
	case <-entered:
	case <-time.After(3 * time.Second):
		t.Fatal("the request did not arrive")
	}

	go app.Quit()
	select {
	case err := <-errCh:
		if err == nil {
			t.Error("Run did not report the request that it cut short")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Run took longer than ShutdownTimeout")
	}
}

func TestServerMode_RunWaitsForShutdownHooksStartedElsewhere(t *testing.T) {
	useOwnAddress(t)
	resetGlobalApp()

	var done atomic.Bool
	port := freePort(t)
	app := New(Options{
		Name:   "Test Server",
		Server: ServerOptions{Host: "127.0.0.1", Port: port},
		OnShutdown: func() {
			time.Sleep(300 * time.Millisecond)
			done.Store(true)
		},
	})
	errCh := make(chan error, 1)
	go func() { errCh <- app.Run() }()
	waitForListener(t, fmt.Sprintf("127.0.0.1:%d", port))

	// The default signal handler's Quit reaches cleanup on its own goroutine; starting it directly makes that
	// goroutine the one running the hooks every time rather than only when it wins the race.
	go app.cleanup()
	select {
	case err := <-errCh:
		if err != nil {
			t.Fatalf("app.Run() returned error: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("timeout waiting for shutdown")
	}
	if !done.Load() {
		t.Fatal("Run returned before the OnShutdown hook finished")
	}
}

// Work sent to the main thread before Run, as an event listener can, waits for Run instead of panicking.
func TestServerMode_InvokeSyncBeforeRun(t *testing.T) {
	resetGlobalApp()
	app := New(Options{
		Name:   "Test Early Dispatch",
		Server: ServerOptions{Host: "127.0.0.1", Port: 18089},
	})
	ran := make(chan struct{})
	go InvokeSync(func() { close(ran) })
	// Run starts only once the work is queued, so the test covers the path before Run.
	deadline := time.Now().Add(2 * time.Second)
	for {
		app.earlyDispatchLock.Lock()
		queued := len(app.earlyDispatch)
		app.earlyDispatchLock.Unlock()
		if queued > 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("InvokeSync before Run was not queued")
		}
		time.Sleep(5 * time.Millisecond)
	}
	select {
	case <-ran:
		t.Fatal("ran before Run")
	default:
	}
	errCh := make(chan error, 1)
	go func() { errCh <- app.Run() }()
	select {
	case <-ran:
	case <-time.After(2 * time.Second):
		t.Fatal("work sent before Run never ran")
	}
	// Quit only once the server is up, as the other tests do.
	for range 40 {
		if resp, err := http.Get("http://127.0.0.1:18089/health"); err == nil {
			resp.Body.Close()
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	app.Quit()
	select {
	case err := <-errCh:
		if err != nil {
			t.Errorf("app.Run() returned error: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Error("timeout waiting for app shutdown")
	}
}
