//go:build js

// Command lifecycle is the application that ../lifecycle.mjs runs.
package main

import (
	"context"
	"errors"
	"os"
	"syscall/js"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

var (
	scenario = js.Global().Get("scenario").String()
	app      *application.App
	mayQuit  bool
)

// report adds to the log that the test checks.
func report(what string) { js.Global().Get("report").Invoke(what) }

type First struct{}

func (First) ServiceShutdown() error {
	time.Sleep(20 * time.Millisecond)
	report("first service stopped")
	return nil
}

func (First) Call()            { report("call") }
func (First) Emit(name string) { app.Event.Emit("message", name) }
func (First) AllowQuit()       { mayQuit = true }
func (First) Exit()            { os.Exit(3) }
func (First) Close()           { app.Window.Current().Close() }

func (First) Open(title string) {
	window := app.Window.NewWithOptions(application.WebviewWindowOptions{Title: title})
	reportEvents(title, window)
}

func (First) Wait(ctx context.Context) {
	<-ctx.Done()
	report("call cancelled")
}

type Second struct{}

func (Second) ServiceStartup(context.Context, application.ServiceOptions) error {
	switch scenario {
	case "fail while starting":
		return errors.New("expected: a service failed")
	case "quit while starting":
		mayQuit = true
		app.Quit()
	}
	return nil
}

func reportEvents(title string, window application.Window) {
	window.OnWindowEvent(events.Common.WindowShow, func(*application.WindowEvent) { report(title + " shown") })
	window.OnWindowEvent(events.Common.WindowRuntimeReady, func(*application.WindowEvent) { report(title + " ready") })
}

func main() {
	app = application.New(application.Options{
		Name:       "Lifecycle",
		Services:   []application.Service{application.NewService(&First{}), application.NewService(&Second{})},
		ShouldQuit: func() bool { report("asked to quit"); return mayQuit },
		OnShutdown: func() {
			time.Sleep(20 * time.Millisecond)
			report("shutdown hook")
		},
	})
	app.Event.RegisterApplicationEventHook(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		time.Sleep(20 * time.Millisecond)
		report("started")
	})
	app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		if scenario == "ready without a window" {
			app.Window.Current().Close()
		}
		app.Event.Emit("message", "early 1")
		app.Event.Emit("message", "early 2")
	})
	reportEvents("one", app.Window.NewWithOptions(application.WebviewWindowOptions{Title: "one"}))
	_ = app.Run()
	app.Event.Emit("message", "after the end")
	time.Sleep(20 * time.Millisecond)
}
