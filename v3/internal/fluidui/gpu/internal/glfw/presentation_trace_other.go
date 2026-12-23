//go:build !(freebsd || linux || netbsd) || android

package glfw

func TraceNativeFrameSync() func() { return func() {} }
