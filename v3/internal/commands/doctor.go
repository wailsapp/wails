package commands

import (
	"github.com/wailsapp/wails/v3/internal/doctor"
	"github.com/wailsapp/wails/v3/internal/flags"
)

// runDoctor is replaced in tests: the real report depends on the machine.
var runDoctor = doctor.Run

func Doctor(options *flags.Doctor) error {
	// JSON is for programs to read, so nothing may follow it on stdout (#6780).
	if options.JSON {
		DisableFooter = true
	}
	return runDoctor(options.JSON)
}
