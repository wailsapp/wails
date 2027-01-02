package pulse

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/report"
)

func TestSkippedStepShowsReasonInStreamingAndSkeletonModes(t *testing.T) {
	reason := "Needs NSIS. Install NSIS and package again."

	t.Run("streaming mode promotes reason below skipped line", func(t *testing.T) {
		var buf bytes.Buffer
		r := New(&buf, report.Normal)
		r.BuildStart("package", "windows/amd64", 1)
		id := r.StepStart("package:nsis", "Package nsis")
		r.StepInfo(id, reason)
		r.StepEnd(id, report.StatusSkipped, 0)
		r.BuildEnd(time.Second, true)

		out := buf.String()
		if !strings.Contains(out, "skipped") {
			t.Fatalf("expected skipped status in output:\n%s", out)
		}
		if !strings.Contains(out, reason) {
			t.Fatalf("expected skip reason %q in output:\n%s", reason, out)
		}
	})

	t.Run("skeleton mode keeps reason below skipped row", func(t *testing.T) {
		var buf bytes.Buffer
		r := New(&buf, report.Normal)
		r.BuildStart("package", "windows/amd64", 1)
		r.mu.Lock()
		r.skeleton = true
		r.slots = []*stepRow{{idx: 1, status: stepPending}}
		r.mu.Unlock()

		id := r.StepStart("package:nsis", "Package nsis")
		r.StepInfo(id, reason)
		r.StepEnd(id, report.StatusSkipped, 0)

		r.mu.Lock()
		rows := r.buildSkeletonRowsLocked()
		r.mu.Unlock()
		joined := strings.Join(rows, "\n")
		if len(rows) != 2 {
			t.Fatalf("expected 2 rows (skipped step + reason), got %d:\n%s", len(rows), joined)
		}
		if !strings.Contains(rows[0], "skipped") {
			t.Fatalf("expected skipped status on row 0, got %q", rows[0])
		}
		if !strings.Contains(rows[1], reason) {
			t.Fatalf("expected skip reason on row 1, got %q", rows[1])
		}
	})

	t.Run("skipped step without detail adds no extra line", func(t *testing.T) {
		var buf bytes.Buffer
		r := New(&buf, report.Normal)
		r.BuildStart("package", "windows/amd64", 1)
		r.mu.Lock()
		r.skeleton = true
		r.slots = []*stepRow{{idx: 1, status: stepPending}}
		r.mu.Unlock()

		id := r.StepStart("package:nsis", "Package nsis")
		r.StepEnd(id, report.StatusSkipped, 0)

		r.mu.Lock()
		rows := r.buildSkeletonRowsLocked()
		r.mu.Unlock()
		if len(rows) != 1 {
			t.Fatalf("expected 1 row when no skip detail is set, got %d: %q", len(rows), rows)
		}
	})
}
