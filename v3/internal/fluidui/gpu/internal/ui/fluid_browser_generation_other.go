//go:build !js

package ui

func (*UserInterface) GraphicsContextGeneration() uint64 { return 0 }
