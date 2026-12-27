//go:build js

// Command lifecycle is the application that ../lifecycle.mjs runs.
package main

import (
	"context"
	"errors"
	"fmt"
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
	windows  = map[string]application.Window{}
)

// transport delivers events by itself, as one that uses WebSockets does.
type transport struct{}

func (transport) Start(context.Context, *application.MessageProcessor) error { return nil }
func (transport) JSClient() []byte                                           { return nil }
func (transport) Stop() error                                                { return nil }
func (transport) DispatchWailsEvent(event *application.CustomEvent) {
	report("transport " + event.Name)
}

// report adds to the log that the test checks.
func report(what string) { js.Global().Get("report").Invoke(what) }

type First struct{}

func (First) ServiceStartup(context.Context, application.ServiceOptions) error {
	if scenario == "fail at once" {
		return errors.New("expected: the first service failed")
	}
	return nil
}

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
	windows[title] = app.Window.NewWithOptions(application.WebviewWindowOptions{Title: title})
	reportEvents(title, windows[title])
}

func (First) Script(title, source string) { windows[title].ExecJS(source) }

// OpenURL and OpenFile return what they do so as not to end up as an error of the call.
func (First) OpenURL(url string) string   { return fmt.Sprint(app.Browser.OpenURL(url)) }
func (First) OpenFile(path string) string { return fmt.Sprint(app.Browser.OpenFile(path)) }

func (First) Panic() {
	go func() { panic("expected: a goroutine panics") }()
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
	case "panic while starting":
		panic("expected: a service panics")
	}
	return nil
}

func reportEvents(title string, window application.Window) {
	window.OnWindowEvent(events.Common.WindowShow, func(*application.WindowEvent) { report(title + " shown") })
	window.OnWindowEvent(events.Common.WindowRuntimeReady, func(*application.WindowEvent) { report(title + " ready") })
}

func main() {
	options := application.Options{
		Name:       "Lifecycle",
		Services:   []application.Service{application.NewService(&First{}), application.NewService(&Second{})},
		ShouldQuit: func() bool { report("asked to quit"); return mayQuit },
		OnShutdown: func() {
			time.Sleep(20 * time.Millisecond)
			report("shutdown hook")
		},
		RawMessageHandler: func(_ application.Window, message string, origin *application.OriginInfo) {
			report(fmt.Sprintf("raw %s from %s", message, origin.Origin))
		},
	}
	if scenario == "custom transport" {
		options.Transport = transport{}
	}
	app = application.New(options)
	app.Event.On("hello", func(event *application.CustomEvent) { report("hello from " + event.Sender) })
	app.Event.OnApplicationEvent(events.Common.ThemeChanged, func(event *application.ApplicationEvent) {
		report(fmt.Sprintf("dark %v", event.Context().IsDarkMode()))
	})
	app.Event.RegisterApplicationEventHook(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		time.Sleep(20 * time.Millisecond)
		report("started")
	})
	app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		if scenario == "ready without a window" {
			app.Window.Current().Close()
			for app.Window.Current() != nil {
				time.Sleep(time.Millisecond)
			}
			report("no window")
		}
		app.Event.Emit("message", "early 1")
		app.Event.Emit("message", "early 2")
	})
	reportEvents("one", app.Window.NewWithOptions(application.WebviewWindowOptions{Title: "one"}))
	if app.Run() != nil {
		// Go would report the end of main. That the start failed has to arrive without it.
		time.Sleep(time.Minute)
	}
	app.Event.Emit("message", "after the end")
	time.Sleep(20 * time.Millisecond)
}
