//go:build linux

package packagemanager

import "testing"

func TestInstallAllCommands(t *testing.T) {
	list := DependencyList{
		{Name: "req", InstallCommand: "install req"},
		{Name: "opt", InstallCommand: "install opt", Optional: true},
		{Name: "have", InstallCommand: "install have", Installed: true},
	}
	if got := list.InstallAllRequiredCommand(); got != "  - req: install req\n" {
		t.Errorf("required = %q", got)
	}
	if got := list.InstallAllOptionalCommand(); got != "  - opt: install opt\n" {
		t.Errorf("optional = %q", got)
	}
}
