package wailsui

import (
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
)

func TestSplitTouchBatchHoldsATapsReleaseForTheNextFrame(t *testing.T) {
	down := gpu.HostInput{Kind: "touch", Key: 1, Down: true}
	up := gpu.HostInput{Kind: "touch", Key: 1}
	key := gpu.HostInput{Kind: "key", Key: 3, Down: true}

	now, later := splitTouchBatch([]gpu.HostInput{down, up, key})
	if len(now) != 1 || now[0] != down || len(later) != 2 || later[0] != up || later[1] != key {
		t.Fatalf("a tap in one batch: now %v, later %v", now, later)
	}
	now, later = splitTouchBatch(later)
	if len(now) != 2 || later != nil {
		t.Fatalf("the release in the next batch: now %v, later %v", now, later)
	}
	if now, later := splitTouchBatch([]gpu.HostInput{up, down}); len(now) != 2 || later != nil {
		t.Fatalf("a release of a touch from an earlier frame goes now: now %v, later %v", now, later)
	}
}
