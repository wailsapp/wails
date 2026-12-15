package term

import (
	"os"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
	"github.com/pterm/pterm"
	"github.com/wailsapp/wails/v3/internal/generator/config"
	"github.com/wailsapp/wails/v3/internal/version"
	"golang.org/x/term"
)

func Header(header string) {
	brandStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#CE0000"))

	mutedStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#666666"))

	pterm.Println(brandStyle.Render("Wails") + mutedStyle.Render(" "+version.String()+" ›") + " " + header)
}

func IsTerminal() bool {
	return term.IsTerminal(int(os.Stdout.Fd())) && (os.Getenv("CI") != "true")
}

var plainOutput bool

// PlainWhenPiped leaves colour, links and animation out of what follows when standard
// output is not a terminal or NO_COLOR is set, so that a report can be read from a file
// or pasted in an issue. It is for commands whose output is read by people: a tool that
// parses output should not depend on the prefixes this removes.
func PlainWhenPiped() {
	if term.IsTerminal(int(os.Stdout.Fd())) && os.Getenv("NO_COLOR") == "" {
		return
	}
	plainOutput = true
	pterm.DisableStyling()
}

// Plain reports that PlainWhenPiped took effect.
func Plain() bool { return plainOutput }

type Spinner struct {
	spinner *pterm.SpinnerPrinter
}

func (s Spinner) Logger() config.Logger {
	return DefaultPtermLogger(s.spinner)
}

func StartSpinner(text string) Spinner {
	if !IsTerminal() {
		return Spinner{}
	}
	spinner, err := pterm.DefaultSpinner.Start(text)
	if err != nil {
		return Spinner{}
	}
	spinner.RemoveWhenDone = true
	return Spinner{spinner}
}

func StopSpinner(s Spinner) {
	if s.spinner != nil {
		_ = s.spinner.Stop()
	}
}

func output(input any, printer pterm.PrefixPrinter) {
	switch v := input.(type) {
	case string:
		printer.Println(v)
	case error:
		printer.Println(v.Error())
	default:
		printer.Printfln("%v", v)
	}
}

func outputf(input any, printer pterm.PrefixPrinter, args ...any) {
	if format, ok := input.(string); ok {
		printer.Printfln(format, args...)
		return
	}
	output(input, printer)
}

func Info(input any) {
	output(input, pterm.Info)
}

func Infof(input any, args ...interface{}) {
	outputf(input, pterm.Info, args...)
}

func Warning(input any) {
	output(input, pterm.Warning)
}

func Warningf(input any, args ...any) {
	outputf(input, pterm.Warning, args...)
}

func Error(input any) {
	output(input, pterm.Error)
}

func Success(input any) {
	output(input, pterm.Success)
}

func Section(s string) {
	pterm.Println(SectionStyle.Render("# " + s))
}

func DisableColor() {
	pterm.DisableColor()
	lipgloss.SetColorProfile(termenv.Ascii)
}

func EnableOutput() {
	pterm.EnableOutput()
}

func DisableOutput() {
	pterm.DisableOutput()
}

func EnableDebug() {
	pterm.EnableDebugMessages()
}

func DisableDebug() {
	pterm.DisableDebugMessages()
}

func Println(s string) {
	pterm.Println(s)
}

func Hyperlink(url, text string) string {
	if plainOutput {
		return text
	}

	// OSC 8 sequence to start a clickable link
	linkStart := "\x1b]8;;"

	// OSC 8 sequence to end a clickable link
	linkEnd := "\x1b]8;;\x1b\\"

	// ANSI escape code for underline
	underlineStart := "\x1b[4m"

	// ANSI escape code to reset text formatting
	resetFormat := "\x1b[0m"

	return linkStart + url + "\x1b\\" + underlineStart + text + resetFormat + linkEnd
}
