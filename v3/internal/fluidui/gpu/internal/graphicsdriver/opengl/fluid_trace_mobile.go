//go:build android || ios

package opengl

func traceNativeFrameSync() func() { return func() {} }
