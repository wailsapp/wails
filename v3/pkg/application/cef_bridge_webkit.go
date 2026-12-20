//go:build cef && !server && !windows

package application

// cefBridgeInstall publishes the bridge as WKWebView's message handler. Both
// macOS and Linux look for it there: the system webview is WKWebView on one
// and WebKitGTK on the other, and WebKitGTK registers a script message handler
// called "external", so the runtime takes the same branch on both.
//
// It is handed a function named "post" and a reference to window named "w".
// Chromium has no window.webkit, so nothing is being shadowed.
const cefBridgeInstall = `    w.webkit = w.webkit || {};
    w.webkit.messageHandlers = w.webkit.messageHandlers || {};
    w.webkit.messageHandlers.external = { postMessage: post };`
