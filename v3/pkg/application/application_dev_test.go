//go:build !production

package application

import "testing"

// A dev session stops an application that never says it is ready, so one with no webview
// to say so has to say it itself.
func TestAnApplicationWithoutAWebviewDoesNotWaitForOne(t *testing.T) {
	gpu := &WebviewWindow{options: WebviewWindowOptions{NativeContent: &NativeContentOptions{}}}
	web := &WebviewWindow{}
	if awaitsWebview(nil) {
		t.Error("a tray-only application waits")
	}
	if awaitsWebview([]Window{gpu, gpu}) {
		t.Error("GPU windows wait")
	}
	if !awaitsWebview([]Window{gpu, web}) {
		t.Error("a webview beside a GPU window does not wait")
	}
}
