//go:build cef && !server && windows

package application

// cefBridgeInstall publishes the bridge as WebView2's, which is what the
// runtime looks for on Windows. It is handed a function named "post" and a
// reference to window named "w".
//
// Chromium does define window.chrome, so only the webview property is added to
// it, and only when a real WebView2 has not already provided one - the guard
// at the top of the script returns early in that case.
const cefBridgeInstall = `    w.chrome = w.chrome || {};
    w.chrome.webview = w.chrome.webview || {};
    w.chrome.webview.postMessage = post;`
