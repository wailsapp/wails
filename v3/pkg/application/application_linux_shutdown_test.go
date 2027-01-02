//go:build linux && !android && !server

package application

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/events"
)

const shutdownTestEnv = "WAILS_TEST_LINUX_SHUTDOWN"

// Guards #6774: when GTK quits the application by itself, as it does at the end
// of a desktop session, the shutdown tasks must run just as they do after Quit.
// ShouldQuit is asked once when the application or the user quits it, and not at
// all when GTK does, since its answer could not keep the application open.
func TestShutdownTasksRunWhenGTKQuits(t *testing.T) {
	if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		t.Skip("no display: run under xvfb-run -a")
	}
	const shutdown = "OnShutdown option\nOnShutdown task\nservice shutdown\nPostShutdown\nRun returned: <nil>\n"
	for quit, want := range map[string]string{
		"gtk":   "ready\n" + shutdown,
		"app":   "ready\nShouldQuit\n" + shutdown,
		"close": "ready\nShouldQuit\n" + shutdown,
	} {
		t.Run(quit, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, os.Args[0])
			cmd.Env = append(os.Environ(), shutdownTestEnv+"="+quit, "G_DEBUG=fatal-criticals")
			var stdout, stderr strings.Builder
			cmd.Stdout, cmd.Stderr = &stdout, &stderr
			err := cmd.Run()
			if err != nil || stdout.String() != want {
				t.Fatalf("error %v, output %q, want %q\n%s", err, stdout.String(), want, stderr.String())
			}
		})
	}
}

type shutdownTestService struct{}

func (*shutdownTestService) ServiceShutdown() error {
	fmt.Println("service shutdown")
	return nil
}

// TestMain runs the application of the child process, because App.Run needs the
// main thread and tests run on other goroutines.
func TestMain(m *testing.M) {
	if quit := os.Getenv(shutdownTestEnv); quit != "" {
		runShutdownTestApp(quit)
		return
	}
	os.Exit(m.Run())
}

func runShutdownTestApp(quit string) {
	app := New(Options{
		Name:         "Shutdown test",
		Services:     []Service{NewService(&shutdownTestService{})},
		OnShutdown:   func() { fmt.Println("OnShutdown option") },
		PostShutdown: func() { fmt.Println("PostShutdown") },
		ShouldQuit: func() bool {
			fmt.Println("ShouldQuit")
			return true
		},
	})
	app.OnShutdown(func() { fmt.Println("OnShutdown task") })
	window := app.Window.NewWithOptions(WebviewWindowOptions{HTML: "<p>Shutdown test</p>"})
	window.OnWindowEvent(events.Common.WindowShow, func(*WindowEvent) {
		InvokeAsync(func() {
			fmt.Println("ready")
			switch quit {
			case "app":
				app.Quit()
			case "close":
				// The last window closes, so the application quits.
				window.Close()
			default:
				appDestroy(app.impl.(*linuxApp).application)
			}
		})
	})
	fmt.Println("Run returned:", app.Run())
}
