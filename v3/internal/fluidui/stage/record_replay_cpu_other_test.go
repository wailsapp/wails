//go:build !linux && !darwin && !windows

package stage

import "time"

const hasThreadCPU = false

func threadCPU() time.Duration { panic("thread CPU clock unavailable") }
