# Wails Enhancement Proposal (WEP)

## Honour autostart Arguments on macOS and add LaunchedAtLogin

**WEP Number**: (leave blank, assigned on acceptance)  
**Status**: Draft  
**Author**: @Grantmartin2002  
**Created**: 2026-12-16  
**Discussion**: none  
**Implementor**: @Grantmartin2002  
**Target**: Wails v3

## Summary

On macOS 13+, a bundled app registers for login with `SMAppService.mainAppService`, which cannot pass arguments,
so `AutostartOptions.Arguments` is silently dropped. This WEP proposes two changes:

1. When `Arguments` is set, macOS registers a LaunchAgent, the one mechanism that can pass them, instead of
   dropping them.
2. Add `app.Autostart.LaunchedAtLogin() bool`, so a macOS app can tell it was started at login without needing
   arguments, and keep SMAppService.

## Motivation

The common reason to pass an argument at login is to start hidden. The autostart docs use exactly that example:
`Arguments` "(e.g. `--hidden`)". On Windows and Linux it works. On a bundled app on macOS 13+, `enable()` calls
`smAppServiceRegister()` and never reads `opts`, so the app opens its window at every login. There is no error and
no log. The only trace is `Status().Strategy` reporting `smappservice`.

A cross-platform app has no way to fix this today. It can't make Wails use a LaunchAgent, and it can't ask how it
was launched.

## Detailed Design

### 1. Arguments mean a LaunchAgent on macOS

In `darwinAutostart.enable`:

- No `Arguments`: unchanged. SMAppService for a bundled app on macOS 13+, otherwise a LaunchAgent.
- `Arguments` set: write the LaunchAgent plist with the arguments in `ProgramArguments`, then unregister any
  SMAppService registration so the app isn't launched twice. Enabling again without `Arguments` goes back to
  SMAppService and removes the LaunchAgent. `Status` and `Disable` already handle both mechanisms.
- `Arguments` set in a sandboxed app (`APP_SANDBOX_CONTAINER_ID` is set): the sandbox can't write to
  `~/Library/LaunchAgents`, so register with SMAppService as today and log a warning that the arguments can't be
  delivered and `LaunchedAtLogin` should be used instead.

### 2. `LaunchedAtLogin`

```go
// LaunchedAtLogin reports whether this process was started by the
// application's autostart registration. macOS only; on Windows and Linux it
// returns false, and apps pass Arguments and check os.Args instead.
func (am *AutostartManager) LaunchedAtLogin() bool
```

- **SMAppService**: inside `applicationDidFinishLaunching:`, before the event is dispatched, check whether
  `NSAppleEventManager.currentAppleEvent` is `kAEOpenApplication` with `keyAEPropData == keyAELaunchedAsLogInItem`.
  This is the check Electron has used for SMAppService since
  [electron#42411](https://github.com/electron/electron/pull/42411). It has to run synchronously in the callback,
  because the current Apple Event is only set there. Done in both the cgo and purego delegates. While registered,
  Wails also calls `[NSApp disableRelaunchOnLogin]`, or "Reopen windows when logging back in" restores the app
  first and the login item never launches it.
- **LaunchAgent**: the plist sets `EnvironmentVariables` → `WAILS_LAUNCHED_AT_LOGIN=1`. Wails reads it once at
  startup and unsets it so child processes don't inherit it.

The value is known once `ApplicationDidFinishLaunching` fires, which comes before `ApplicationStarted`. Starting
hidden looks like this:

```go
window := app.Window.NewWithOptions(application.WebviewWindowOptions{Hidden: true})

app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
    if !app.Autostart.LaunchedAtLogin() && !slices.Contains(os.Args, "--hidden") {
        window.Show()
    }
})

app.Autostart.EnableWithOptions(application.AutostartOptions{
    Arguments: argsForLogin(), // ["--hidden"] on Windows and Linux, nil on macOS
})
```

Apps that are fine with a LaunchAgent can pass `--hidden` on every platform and ignore `LaunchedAtLogin`.

### Docs

`features/autostart/basics.md`: document `LaunchedAtLogin` and the start-hidden pattern, describe what `Arguments`
does on each platform including the sandbox case, and correct the `Identifier` comment (SMAppService has no key,
so `Identifier` only names the LaunchAgent label).

## Non-Goals

- A `LaunchedAtLogin` signal on Windows or Linux. Neither OS reports it, and a Wails-injected marker argument would
  break apps that parse flags strictly. Apps keep passing their own argument, as they do today.
- `SMAppService.agent(plistName:)` with a plist inside the bundle. Its arguments are fixed at build time and it
  needs packaging changes.
- Skipping `activateIgnoringOtherApps` on a login launch. Worth doing once `LaunchedAtLogin` exists, but it's a
  separate change.

## Platform Considerations

- **macOS**: as above. A LaunchAgent written on macOS 13+ shows a one-time "Background Items Added" notification and
  is listed under System Settings → General → Login Items → Allow in the Background, not Open at Login.
- **Windows and Linux**: no change. `LaunchedAtLogin` returns false.
- **iOS, Android, server**: no change. `LaunchedAtLogin` returns false.

## Pros/Cons

### Pros

- An option the caller set is never silently ignored. Every platform either does what `Arguments` asks or, in the
  sandbox, says why it can't.
- Apps that want Apple's recommended mechanism get a supported way to start hidden without arguments.
- Uses the existing, tested LaunchAgent path and a launch check Electron has shipped since 2024.

### Cons

- Apps already passing `Arguments` on macOS 13+ move from SMAppService to a LaunchAgent (see Backwards
  Compatibility).
- `LaunchedAtLogin` is macOS-only, so cross-platform code checks two things.

## Alternatives Considered

- **Only add `LaunchedAtLogin`.** Leaves the silent drop in place, and the docs' own `--hidden` example keeps
  failing on macOS.
- **Only log a warning when `Arguments` is dropped.** Honest, but the caller still doesn't get what they asked for,
  and there is no way to get it.
- **Return an error when `Arguments` is set under SMAppService.** Breaks the common cross-platform call that passes
  `--hidden` for Windows and Linux. Those apps would lose autostart on macOS entirely.
- **An opt-in `Mac.Strategy` field to force a LaunchAgent.** Works, but adds public API to work around a default
  that is wrong. With this WEP, setting `Arguments` already says what the field would say.
- **A Wails-injected marker argument, so `LaunchedAtLogin` works everywhere.** Breaks apps whose flag parser
  rejects unknown flags. Electron rejected the same idea and tells Windows apps to pass their own argument
  ([electron#11575](https://github.com/electron/electron/issues/11575)).

Prior art: Electron's `setLoginItemSettings` takes `args` on Windows only and reports `wasOpenedAtLogin` on macOS
only. It has no Linux support. Tauri's autostart plugin uses a LaunchAgent by default on macOS, so arguments work
there.

## Backwards Compatibility

Apps that don't set `Arguments` see no change.

Apps on macOS 13+ that do set `Arguments` start getting them at login. After upgrading, the existing SMAppService
registration stays until the app next calls `Enable`/`EnableWithOptions`, which switches it to a LaunchAgent and
removes the SMAppService entry. Users then see the "Background Items Added" notification once, and the item moves
in System Settings. Sandboxed apps keep SMAppService and get a warning.

`LaunchedAtLogin` is new.

## Security and Privacy

None new. Wails already writes LaunchAgent plists to `~/Library/LaunchAgents` on the fallback path, with the same
argument validation. The environment variable carries no data and is unset at startup.

## Test Plan

- Unit tests: the plist contains the arguments and the environment variable; `enable` with `Arguments` picks the
  LaunchAgent even when SMAppService would be chosen; sandboxed apps keep SMAppService.
- On a bundled, signed app on macOS 13+, log out and back in for each case:
  - No `Arguments`: SMAppService, `LaunchedAtLogin` is true at login and false on a normal launch.
  - `Arguments` set: LaunchAgent, the arguments arrive, `LaunchedAtLogin` is true, and the old SMAppService entry
    is gone.
- Build both the cgo and purego (`-tags purego`, `CGO_ENABLED=0`) variants.

## Reference Implementation

https://github.com/wailsapp/wails/pull/6708

## Maintenance Plan

This feature will be maintained and supported by the implementor and the Wails developers.

## Conclusion

`Arguments` should do what it says on every platform. On macOS that needs a LaunchAgent, and apps that would rather
keep SMAppService get `LaunchedAtLogin` to start hidden without arguments.
