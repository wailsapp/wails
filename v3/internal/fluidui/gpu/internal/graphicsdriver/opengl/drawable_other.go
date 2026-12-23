//go:build !linux || android

package opengl

const nativeFrameSync = false

func nativeDrawableHeight(fallback int) int { return fallback }

func nativeDrawableSize(width, height int) (int, int) { return width, height }

func nativeTraceSkippedPresent(width, height, actualWidth, actualHeight int) {}
