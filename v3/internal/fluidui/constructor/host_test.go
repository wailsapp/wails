package constructor

import (
	"slices"
	"testing"
)

func TestHostSaysWhatItLeftOut(t *testing.T) {
	h := Host{OnBuild: func() {}, Agents: nil}
	missing := h.Missing()
	if slices.Contains(missing, "OnBuild") || !slices.Contains(missing, "OnRun") || !slices.Contains(missing, "Agents") {
		t.Fatalf("missing %v", missing)
	}
	if slices.Contains(missing, "ToolHost") || slices.Contains(missing, "FollowFiles") {
		t.Fatalf("not hooks, but listed: %v", missing)
	}
}

// The editor embeds its Host: a host can hand over a whole one, and each field still
// reads as the editor's own.
func TestAWholeHostCanBeGiven(t *testing.T) {
	e, _, _ := quickFixture(t)
	built := false
	e.Host = Host{OnBuild: func() { built = true }}
	e.OnBuild()
	if !built || e.Host.OnBuild == nil {
		t.Fatal("the host's OnBuild did not run")
	}
}
