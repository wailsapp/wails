package commands

import (
	"github.com/wailsapp/wails/v3/internal/doctor"
	"github.com/wailsapp/wails/v3/internal/flags"
	"github.com/wailsapp/wails/v3/internal/term"
)

func Doctor(options *flags.Doctor) error {
	term.PlainWhenPiped()
	return doctor.Run(options.JSON)
}
