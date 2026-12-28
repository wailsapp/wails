//go:build server && !ios && !android

package application

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
)

const quitWhileStartingEnv = "WAILS_TEST_QUIT_WHILE_STARTING"

type reportingService struct {
	name    string
	onStart func()
}

func (s *reportingService) ServiceStartup(context.Context, ServiceOptions) error {
	fmt.Println("start", s.name)
	if s.onStart != nil {
		s.onStart()
	}
	return nil
}

func (s *reportingService) ServiceShutdown() error {
	fmt.Println("stop", s.name)
	return nil
}

// A service that quits the application while it starts must not make those that
// started before it shut down twice.
func TestQuitWhileStartingStopsServicesOnce(t *testing.T) {
	if port := os.Getenv(quitWhileStartingEnv); port != "" {
		// Run starts event readers that outlive it, so it gets a process of its own.
		var app *App
		var number int
		fmt.Sscan(port, &number)
		app = New(Options{
			Server: ServerOptions{Host: "127.0.0.1", Port: number},
			Services: []Service{
				NewService(&reportingService{name: "first"}),
				NewServiceWithOptions(&reportingService{name: "second", onStart: func() { app.Quit() }}, ServiceOptions{Name: "second"}),
			},
		})
		_ = app.Run()
		os.Exit(0)
	}

	cmd := exec.Command(os.Args[0], "-test.run=^TestQuitWhileStartingStopsServicesOnce$")
	cmd.Env = append(os.Environ(), fmt.Sprintf("%s=%d", quitWhileStartingEnv, serverFreePort(t)))
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, output)
	}
	for _, line := range []string{"start first", "stop first", "start second", "stop second"} {
		if count := strings.Count(string(output), line+"\n"); count != 1 {
			t.Errorf("%q appears %d times, want 1, in:\n%s", line, count, output)
		}
	}
}
