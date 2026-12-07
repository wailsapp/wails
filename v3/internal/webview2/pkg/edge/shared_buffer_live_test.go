//go:build windows

package edge

import (
	"testing"
	"time"
)

// Exercise the actual COM vtables, mapping, and JS-to-native visibility. A
// cross-build cannot validate these or the UINT64 calling convention on x86.
func TestLiveSharedBufferRoundTrip(t *testing.T) {
	lockWebView2Thread(t)
	e := embedLive(t, newLiveTestWindow(t))
	defer e.Close()
	if !e.SupportsSharedBuffers() {
		t.Skip("installed WebView2 has no shared-buffer interfaces")
	}
	mapping, err := e.CreateSharedBuffer(16)
	if err != nil {
		t.Fatal(err)
	}
	defer mapping.Close()
	mapping.Bytes[15] = 42
	messages := make(chan string, 2)
	e.MessageCallback = func(message string, _ *ICoreWebView2, _ *ICoreWebView2WebMessageReceivedEventArgs) {
		messages <- message
	}
	e.NavigateToString(`<script>
	chrome.webview.addEventListener("sharedbufferreceived", event => {
	    const buffer = event.getBuffer(), bytes = new Uint8Array(buffer);
	    const valid = bytes.length === 16 && bytes[15] === 42;
	    bytes[0] = 73;
	    chrome.webview.releaseBuffer(buffer);
	    chrome.webview.postMessage(valid ? "updated" : "invalid mapping");
	});
	chrome.webview.postMessage("ready");
	</script>`)
	expect := func(want string) {
		t.Helper()
		if !pumpUntil(10*time.Second, func() bool { return len(messages) > 0 }) {
			t.Fatalf("timed out waiting for %s", want)
		}
		if got := <-messages; got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	}
	expect("ready")
	if err = mapping.Post("{}"); err != nil {
		t.Fatal(err)
	}
	expect("updated")
	if mapping.Bytes[0] != 73 {
		t.Fatal("JavaScript write did not reach native mapping")
	}
}
