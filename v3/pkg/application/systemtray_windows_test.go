//go:build windows && !server

package application

import (
	"strings"
	"testing"
)

// Shell_NotifyIcon can fail with no last error, which %w would print as %!w(<nil>).
func TestShellNotifyFailureReadsWithoutALastError(t *testing.T) {
	message := shellNotifyFailure("NIM_ADD").Error()
	if !strings.HasPrefix(message, "ShellNotifyIcon NIM_ADD failed") || strings.Contains(message, "%!") {
		t.Fatalf("%q", message)
	}
}
