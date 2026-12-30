//go:build !production

package constructor

import (
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewtrace"
)

func TestARebuildRecordSaysWhatWasKept(t *testing.T) {
	e := (&Editor{}).bind()
	kept := &viewtrace.Item{Record: viewtrace.Record{Kind: viewtrace.KindRebuild, Phase: viewtrace.PhaseApplied, Reason: "kept 3 values and 1 widget states from the build before"}, Run: 2}
	if got := timelineName(kept); got != "rebuild" {
		t.Fatalf("name %q", got)
	}
	if detail := e.timeline.recordDetail(kept); !strings.Contains(detail, "Kept     yes") || !strings.Contains(detail, "kept 3 values") {
		t.Fatalf("detail:\n%s", detail)
	}
	refused := &viewtrace.Item{Record: viewtrace.Record{Kind: viewtrace.KindRebuild, Phase: viewtrace.PhaseRefused, Name: "title.value", Reason: "its type changed from int to string"}, Run: 2}
	if got := timelineName(refused); got != "title.value not kept" {
		t.Fatalf("name %q", got)
	}
	if detail := e.timeline.recordDetail(refused); !strings.Contains(detail, "Property title.value") || !strings.Contains(detail, "Kept     no") {
		t.Fatalf("detail:\n%s", detail)
	}
}
