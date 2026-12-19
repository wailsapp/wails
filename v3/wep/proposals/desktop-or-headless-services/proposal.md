# Wails Enhancement Proposal (WEP)

## Run desktop or headless services from the same executable

**WEP Number**:\
**Status**: Draft\
**Author**: Richard Gill\
**Created**: 2026-12-03\
**Discussion**: This draft PR\
**Implementor**: Not yet agreed\
**Target**: Wails v3

## Summary

Let an application select desktop or headless mode at runtime in the same
desktop-capable executable for a given OS and architecture. In headless mode,
Wails manages the application's Go services without initializing a desktop
backend or starting a network listener. The initial Linux target is a `purego`
build that can also start headless without GTK or WebKitGTK installed.

## Motivation

Hulla needs to ship one artifact per OS and architecture: users can launch its
UI on a workstation or run the same services in CI or on a machine without a
display or desktop libraries. Hulla should choose the mode; Wails should own
service startup and shutdown in either mode.

Dispatching CLI commands before constructing a Wails app already works without
a display when the required libraries are installed. It does not remove Linux
cgo binaries' native loader dependencies, nor does it run Wails service hooks.
The [`server` build](https://github.com/wailsapp/wails/pull/4903) removes desktop
support and starts HTTP. It is useful for browser deployment but cannot provide
both a native desktop and a listener-free service mode in one artifact.

## Detailed Design

### Runtime selection

Illustrative API (names and shape are for review):

```go
type Mode uint8

const (
	ModeDesktop Mode = iota
	ModeHeadless
)

// Add Mode to application.Options and RunContext(context.Context) error to App.
```

- The caller selects the mode before `application.New`. The zero value keeps
  existing behavior: desktop in desktop-capable builds, HTTP in `server` builds.
  The combined desktop/headless capability does not require the `server` tag.
- In headless mode `RunContext(ctx)` starts registered services and waits for
  cancellation or `App.Quit()`. It cancels the service context before shutdown
  and shuts down successfully started services once, in reverse order. A
  startup error stops the sequence, unwinds started services, and is returned
  to the caller. `Run()` remains supported; `App.Quit()` can stop a headless run.
- Share service lifecycle code between modes, but do not enter the desktop
  startup path in headless mode. Do not initialize a GUI, attach webview or
  browser transports, serve assets, or start HTTP or in-app MCP listeners.
- Desktop-only APIs (windows, menus, dialogs, trays, and native dispatch, for
  example) are unsupported in headless mode. Document which operations report
  an error and which are inert where the existing signature cannot return one.
  In particular, queued GUI work must never start the backend or wait forever
  for a GUI loop that will not run.
- Argument parsing, signal handling, exit codes, and any network activity
  explicitly started by application services remain the caller's responsibility.

### Independent Linux desktop startup bug

Handle the missing-display failure as a separate bug fix, not as the mechanism
for selecting headless mode. Before starting services or creating windows,
desktop startup should use a nonfatal display initialization path on the GTK
main thread (for example, `gtk_init_check`) and return a classified Go error
from `App.Run()` if the display cannot be opened. An environment variable is
not proof that its display is reachable. A lazy-loading desktop backend should
distinguish missing libraries or symbols from an unavailable display. Neither
failure should fall back to headless mode.

The failure was observed on Linux/amd64 with Wails v3.1.0, GTK 4.24.2, and
WebKitGTK 2.54.4 using the GTK4 cgo backend. In a fresh Go module, run
`go mod init example.com/repro` and
`go get github.com/wailsapp/wails/v3/pkg/application@v3.1.0`, then save the
following as `main.go`:

```go
package main

import (
	"context"
	"fmt"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type probe struct{}

func (*probe) ServiceStartup(context.Context, application.ServiceOptions) error {
	fmt.Println("service startup")
	return nil
}

func (*probe) ServiceShutdown() error {
	fmt.Println("service shutdown")
	return nil
}

func main() {
	defer fmt.Println("caller defer")
	app := application.New(application.Options{
		Name:     "display-probe",
		Services: []application.Service{application.NewService(&probe{})},
	})
	err := app.Run()
	fmt.Println("Run returned:", err)
}
```

Run `env -u DISPLAY -u WAYLAND_DISPLAY GDK_BACKEND=x11 CGO_ENABLED=1 go run -tags production .`.
The process prints `service startup`, then GTK reports `Failed to open display`
and the program exits with status 1. `Run returned`, `service shutdown`, and
`caller defer` are not printed. No window is needed to trigger the failure.
The same result was reproduced against upstream `master` at `0fb76e372`.

## Non-Goals

- Add HTTP serving to the combined build or replace the existing `server` target.
- Remove native loader dependencies from existing Linux cgo desktop builds.
- Provide a headless webview, support GUI operations without a display, or
  automatically fall back to headless when desktop startup fails.
- Implement the feature in this proposal PR.

## Platform Considerations

**Linux:** Use the experimental [`purego` backend](https://github.com/wailsapp/wails/pull/6521)
for the initial GTK4 same-artifact guarantee. It avoids direct GTK/WebKitGTK
linkage, but [the GTK4 backend loads libraries at package initialization and
fails fatally when desktop construction finds a load error](https://github.com/wailsapp/wails/blob/0fb76e372dacf1ec4f0a65116130d7a589eb1032/v3/pkg/application/linux_purego.go#L34-L64).
Move library loading, symbol binding, and native thread setup into explicit
desktop startup. Audit package initializers, construction-time platform
logging, and early dispatch so neither importing Wails nor constructing a
headless app loads GUI libraries. Keep the existing cgo and `server` builds;
cgo dependencies can be required by the loader before Go code runs. Do not
claim GTK3 parity until the tagged GTK3 backend is audited and tested separately.

**Windows and macOS:** Use the same public mode selection and service lifecycle.
Skip desktop backend initialization in headless mode; verify this with native
tests before advertising support. The Linux proof does not imply operation on
Windows or macOS installations missing OS frameworks or runtime dependencies.

**Mobile:** Android and iOS are outside the initial support scope because their
application lifecycle is host-managed. Existing mobile behavior is unchanged.

## Pros/Cons

- **Pros:** One desktop-capable artifact per supported target, reusable service
  hooks, and no Wails listener or GUI dependency at headless startup on the
  supported Linux build.
- **Cons:** A new runtime lifecycle path to maintain. Lazy binding delays
  some Linux dependency errors until desktop startup, and headless GUI API
  behavior needs to be documented and tested.

## Alternatives Considered

- **Run the shared Go core directly.** Appropriate for one-shot CLI commands,
  but callers must manage any lifecycle they need outside Wails, and this alone
  does not remove the desktop binary's native loader dependencies.
- **Ship a separate CLI or `server` build.** Useful when separate artifacts or
  browser access are acceptable; neither provides both requested runtime modes
  in one desktop-capable executable without an HTTP listener in headless mode.
- **Automatically select headless when no display is detected.** A bad display
  address should be reported to a user who requested desktop mode, not silently
  change the application's behavior.

## Backwards Compatibility

Existing `Run()` calls and zero-value options retain the build's current mode.
Existing `server` builds retain HTTP behavior, and Linux cgo builds retain
their desktop dependencies. The separate Linux startup bug fix would change a
native process exit into a Go error returned to the caller.

## Security and Privacy

Headless mode adds no network endpoint and does not expose Go bindings or assets
through a webview, HTTP, or MCP. Go services still run with the process's existing
permissions and may perform their own I/O; headless mode is not a sandbox.

## Test Plan

1. **Desktop failure:** On Linux/GTK4 with libraries installed, run the
   reproducer with no display and with unreachable X11 and Wayland addresses.
   After the independent fix, `Run()` should return a classified error, the
   caller's defer should run, and no service should start.
2. **Headless artifact:** Build a desktop-capable Linux executable once with
   `CGO_ENABLED=0` and `-tags purego` (not `server`). Run that exact file in a
   minimal environment without GTK, WebKitGTK, or a display. Check a CLI command
   before Wails construction, then check headless service startup and shutdown
   without a Wails listener (including when in-app MCP is compiled and enabled).
   A desktop request there should return a distinguishable missing-library error.
3. **Desktop artifact:** Run the same executable on a host with compatible GTK,
   WebKitGTK, and a working display. Open a native window and shut down normally.
4. **Lifecycle and compatibility:** Test context cancellation and `Quit()`;
   verify that shutdown sees a canceled service context and runs once in reverse
   order. On partial startup failure, verify that failed and unstarted services
   are not shut down. Cover representative desktop-only API calls and retain
   desktop and `server` default-mode regression coverage. Test desktop backend
   bypass on Windows and macOS before claiming support there.

## Reference Implementation

No feature prototype is proposed in this PR. The existing Linux `purego`
backend is the proposed starting point; the GTK reproducer above demonstrates
the independent startup bug, not the new mode.

## Maintenance Plan

Keep the service lifecycle shared and cover mode-specific behavior with tests.
Keep a Linux same-artifact check in CI, using a minimal environment for the
headless leg and a desktop environment for the window leg. Document the
supported build tags, platform limits, and desktop-only API behavior in the
application guide as part of implementation. Agree on an implementor before
acceptance.

## Conclusion

Runtime mode selection would let a desktop application reuse Wails service
lifecycle hooks in unattended environments without shipping a second binary
or opening a listener. Review the API and platform scope here before starting
implementation in a separate PR.
