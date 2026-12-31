//go:build !linux

package gallery

import "errors"

func threadInstructions(func()) (uint64, error) { return 0, errors.ErrUnsupported }
