//go:build linux || darwin || windows

package glyphmask

import "github.com/ebitengine/purego"

func registerFunc(target any, symbol uintptr) { purego.RegisterFunc(target, symbol) }
