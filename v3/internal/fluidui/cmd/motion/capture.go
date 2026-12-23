package main

import "fmt"

func validateCapture(frames, captureUpdate, width, height int) error {
	if frames < 1 || frames > 600 || captureUpdate < 1 || captureUpdate > frames {
		return fmt.Errorf("--capture requires 1–600 bounded updates and a capture update within that limit")
	}
	if width < 1 || height < 1 || width > 1360 || height > 880 {
		return fmt.Errorf("--capture is limited to a 1360×880 GPU target")
	}
	return nil
}
