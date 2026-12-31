# Wails Enhancement Proposal (WEP)

## Allowed URL schemes for Browser.OpenURL

**WEP Number**: (leave blank, assigned on acceptance)  
**Status**: Draft  
**Author**: Lea Anthony (leaanthony)  
**Created**: 2026-12-31  
**Discussion**: https://github.com/wailsapp/wails/pull/6577  
**Implementor**: not yet agreed  
**Target**: Wails v3

## Summary

Add `application.Options.AllowedURLSchemes`: the URL schemes the frontend may open with `Browser.OpenURL`. When it is not set, the list is `http`, `https` and `mailto`, which is the set proposed in #6577.

```go
app := application.New(application.Options{
    AllowedURLSchemes: []string{"http", "https", "mailto", "tel"},
})
```

## Motivation

A URL passed to the operating system's handler can start a program, whichever one registered its scheme. Today the frontend may open any scheme except `javascript`, `data`, `file` and `ftp`, so script running in the webview can reach all of those handlers.

#6577 replaces that denylist with a fixed list of `http`, `https` and `mailto`. That is a safer default, but it leaves no way for an application that needs `tel:`, `ssh:`, `steam:` or its own scheme to ask for it. This option is that way.

## Detailed Design

- New field: `AllowedURLSchemes []string` on `application.Options`.
- Nil or empty means `http`, `https` and `mailto`.
- A non-empty list **replaces** the default. To add a scheme, list the defaults too. An application can also narrow the list, for example to `https` only.
- Entries are compared without regard to case. A trailing `:` or `://` is ignored, so `tel`, `tel:` and `TEL` are the same.
- No scheme is permanently blocked. `javascript`, `data`, `file` and `ftp`, which are refused today, are not in the default list but are allowed if the application lists them. A URL with no scheme is always refused.
- The other checks are unchanged and apply to every scheme, listed or not: control characters, dangerous Unicode, shell metacharacters, and a host for `http` and `https`.
- `ValidateAndSanitizeURL(rawURL)` keeps its signature and applies the default list. The runtime message processor applies the application's list.
- `app.Browser.OpenURL` in Go is not restricted. Go code is part of the application and already decides what to run.
- The English documentation for `Browser.OpenURL` describes the default and the option.

## Non-Goals

- Asking the user to confirm before a URL is opened.
- Filtering by host, path or any other part of the URL.
- Separate lists per window.
- Restricting `OpenFile`, or `OpenURL` called from Go.
- Registering the application as a handler for a scheme.

## Platform Considerations

The check happens in Go before the URL reaches the operating system, so it behaves the same on every platform. Which program then opens an allowed scheme, and what happens when none is registered, is up to the platform and does not change.

## Pros/Cons

Pros:

- Safe by default, with an explicit opt-in that is visible in the application's source.
- Applications broken by the new default need one line to recover.

Cons:

- One more option.
- Because the list replaces the default, leaving out `https` by mistake stops web links opening.

## Alternatives Considered

- **A fixed allowlist (#6577 alone).** Simplest, but applications that need another scheme have to write their own bound method in Go.
- **Keep the denylist.** Nothing breaks, but every new handler a user installs is reachable from the frontend.
- **A list that extends the default.** Harder to get wrong when adding a scheme, but an application could not narrow the list.
- **A callback that approves each URL.** More flexible, and a lot more to get right for a case a list covers.

## Backwards Compatibility

The option itself is additive. The change in behaviour comes from the default: frontend calls that open other schemes, such as `tel:` or a custom scheme, start to fail. If #6577 is released before this option, those applications have no opt-out until it lands. Releasing the two together avoids that.

## Security and Privacy

The default reduces what script in the webview can start. Each scheme an application adds gives that script access to whatever program handles it on the user's machine, so applications should add only the schemes they use. The option is set in Go and cannot be changed from the frontend.

Listing `javascript`, `data`, `file` or `ftp` goes further than what is possible today. In particular, `file` lets script in the webview open any local file with its registered program, which can run an executable on some systems. The documentation will say so.

The shell metacharacter check also applies to added schemes, so some valid URLs are refused even when the scheme is listed: a `tel:` URL containing `;`, a `file:` URL with a space written literally rather than as `%20`, or a `data:` URL with a `;base64` marker or literal `<` and `>`. Relaxing that check is not part of this proposal.

## Test Plan

- Table tests for the default list, a replaced list, case and trailing-colon handling, opting in to `javascript`, `data`, `file` and `ftp`, and a URL with no scheme.
- Runtime call tests showing that a configured scheme is accepted and an unlisted one is refused.
- The existing URL validator snapshots, updated for the new default.

## Reference Implementation

None yet. #6577 changes the default only.

## Maintenance Plan

The change is small and sits beside the existing URL validator, maintained with it.

## Conclusion

`http`, `https` and `mailto` work without configuration, and an application that needs more says so in one place.
