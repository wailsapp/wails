package ui

import "github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/atlas"

func (u *UserInterface) GraphicsContextGeneration() uint64 { return atlas.BrowserGraphicsGeneration() }
