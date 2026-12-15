package application

import "testing"

func TestIsDarkModeBeforeRunAsksTheSystem(t *testing.T) {
	saved := darkModeBeforeRun
	t.Cleanup(func() { darkModeBeforeRun = saved })
	em := &EnvironmentManager{app: &App{}}

	darkModeBeforeRun = func() bool { return true }
	if !em.IsDarkMode() {
		t.Fatal("a dark desktop read as light before Run")
	}
	darkModeBeforeRun = func() bool { return false }
	if em.IsDarkMode() {
		t.Fatal("a light desktop read as dark before Run")
	}
	darkModeBeforeRun = nil
	if em.IsDarkMode() {
		t.Fatal("a platform with nothing to ask has to say false")
	}
}
