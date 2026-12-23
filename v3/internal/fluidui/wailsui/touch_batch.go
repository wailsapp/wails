package wailsui

import "github.com/wailsapp/wails/v3/internal/fluidui/gpu"

// splitTouchBatch takes from input what one frame can show. A game sees touches
// as the fingers down at the frame, so a tap that lands and lifts between two
// frames would never be seen. A release of a touch that went down in this batch
// waits for the next frame, with everything after it, so the order holds.
func splitTouchBatch(input []gpu.HostInput) (now, later []gpu.HostInput) {
	var landed map[int]bool
	for i, e := range input {
		if e.Kind != "touch" {
			continue
		}
		if e.Down {
			if landed == nil {
				landed = map[int]bool{}
			}
			landed[e.Key] = true
		} else if landed[e.Key] {
			return input[:i:i], input[i:]
		}
	}
	return input, nil
}
