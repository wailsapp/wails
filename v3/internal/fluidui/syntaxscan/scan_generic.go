//go:build (!amd64 && !arm64) || purego

package syntaxscan

func IndexAny(s string, a, b, c byte) int { return indexAnyGo(s, a, b, c) }
