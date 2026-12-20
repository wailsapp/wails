//go:build cef && !server && darwin

package application

import (
	"os/exec"
	"testing"
)

// CEF builds have a fork of their own, which os/exec uses.
func TestStartsPrograms(t *testing.T) {
	for i := 0; i < 20; i++ {
		out, err := exec.Command("/bin/echo", "hello").Output()
		if err != nil || string(out) != "hello\n" {
			t.Fatalf("output %q, error %v", out, err)
		}
		failing := exec.Command("/bin/echo")
		failing.Dir = "/no/such/folder"
		if failing.Run() == nil {
			t.Fatal("a program started in a folder that does not exist")
		}
	}
}
