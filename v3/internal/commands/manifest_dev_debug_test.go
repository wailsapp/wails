package commands

import (
	"slices"
	"testing"
)

func TestADebugRunListensOnThisComputerOnly(t *testing.T) {
	for _, address := range []string{"127.0.0.1:2345", "[::1]:2345", "localhost:40000"} {
		if err := checkDebugAddress(address); err != nil {
			t.Errorf("%s: %v", address, err)
		}
	}
	for _, address := range []string{"0.0.0.0:2345", "192.168.1.5:2345", ":2345", "127.0.0.1", "127.0.0.1:0", "127.0.0.1:99999", "example.com:2345"} {
		if err := checkDebugAddress(address); err == nil {
			t.Errorf("%s was allowed", address)
		}
	}
}

func TestDelveHoldsTheAppForTheDebugger(t *testing.T) {
	launch := &debugLaunch{delve: "/go/bin/dlv", address: "127.0.0.1:2345"}
	got := launch.arguments("/p/.wails/dev/app", []string{"--flag", "value"})
	want := []string{"exec", "--headless", "--listen=127.0.0.1:2345", "--api-version=2", "--accept-multiclient", "/p/.wails/dev/app", "--", "--flag", "value"}
	if !slices.Equal(got, want) {
		t.Fatalf("arguments %q, want %q", got, want)
	}
	if slices.Contains(got, "--continue") {
		t.Fatal("--continue would run the app before its breakpoints are set")
	}
	if got := launch.arguments("/p/app", nil); slices.Contains(got, "--") {
		t.Fatalf("no application arguments, but %q", got)
	}
}

func TestDebugNeedsAWakeProjectOnThisComputer(t *testing.T) {
	keepDevEnvironment(t)
	if err := Dev(&DevOptions{Debug: "127.0.0.1:2345", Target: "ios/arm64"}); err == nil {
		t.Fatal("a debug run was allowed for a phone or a project without wails.yaml")
	}
}
