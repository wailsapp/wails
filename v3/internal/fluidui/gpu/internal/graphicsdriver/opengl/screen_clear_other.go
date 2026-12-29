//go:build !linux || android

package opengl

const nativeBackbufferClear = false

func nativeClearColor(r, g, b, a float32) error { return nil }
