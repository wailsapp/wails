package term

import (
	"bytes"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/pterm/pterm"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/internal/debug"
)

// capture runs fn with colour disabled and returns everything pterm printed,
// restoring the global terminal state afterwards.
func capture(t *testing.T, fn func()) string {
	t.Helper()
	var buf bytes.Buffer
	profile := lipgloss.ColorProfile()
	output, color, raw, debugMessages := pterm.Output, pterm.PrintColor, pterm.RawOutput, pterm.PrintDebugMessages
	pterm.SetDefaultOutput(&buf)
	DisableColor()
	EnableOutput()
	defer func() {
		pterm.SetDefaultOutput(os.Stdout)
		pterm.Output, pterm.RawOutput, pterm.PrintDebugMessages = output, raw, debugMessages
		if color {
			pterm.EnableColor()
		}
		lipgloss.SetColorProfile(profile)
	}()
	fn()
	lines := strings.Split(pterm.RemoveColorFromString(buf.String()), "\n")
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], " \r")
	}
	return strings.Join(lines, "\n")
}

func golden(t *testing.T, path, got string) {
	t.Helper()
	if os.Getenv("UPDATE_GOLDEN") == "1" {
		require.NoError(t, os.WriteFile(path, []byte(got), 0o644))
		return
	}
	want, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, strings.ReplaceAll(string(want), "\r\n", "\n"), got)
}

func TestMessageOutputSnapshot(t *testing.T) {
	original := debug.LocalModulePath
	t.Cleanup(func() { debug.LocalModulePath = original })
	debug.LocalModulePath = "dev"

	got := capture(t, func() {
		Header("title")
		Section("section")
		Info("info")
		Info(errors.New("info error"))
		Info(42)
		Infof("n=%d", 1)
		Infof(errors.New("not a format"), 1)
		Warning("warning")
		Warningf("w=%s", "x")
		Error("error")
		Success("ok")
		Println("plain")
		logger := DefaultPtermLogger(nil)
		logger.Errorf("e %d", 1)
		logger.Warningf("w %d", 2)
		logger.Infof("i %d", 3)
		logger.Debugf("hidden")
		EnableDebug()
		logger.Debugf("d %d", 4)
		DisableDebug()
		logger.Debugf("hidden")
		logger.Statusf("ignored without spinner")
		(&PtermLogger{}).Errorf("discarded")
		(&PtermLogger{}).Warningf("discarded")
		(&PtermLogger{}).Infof("discarded")
		(&PtermLogger{}).Debugf("discarded")
		DisableOutput()
		Info("suppressed")
		EnableOutput()
	})
	golden(t, "testdata/messages.txt", got)
}

func TestSpinnerWithoutTerminal(t *testing.T) {
	t.Setenv("CI", "true")
	assert.False(t, IsTerminal())
	s := StartSpinner("x")
	assert.Nil(t, s.spinner)
	assert.NotPanics(t, func() { StopSpinner(s) })
	assert.NotNil(t, s.Logger())
}

func TestSpinnerStatus(t *testing.T) {
	spinner := &pterm.SpinnerPrinter{Style: &pterm.Style{}, MessageStyle: &pterm.Style{}}
	capture(t, func() {
		pterm.DisableOutput()
		(&PtermLogger{Spinner: spinner}).Statusf("step %d", 2)
		StopSpinner(Spinner{spinner})
	})
	assert.Equal(t, "step 2", spinner.Text)
}

func TestIconsStylesAndHyperlink(t *testing.T) {
	capture(t, func() {
		assert.Equal(t, "✓", StatusIcon(true))
		assert.Equal(t, "✗", StatusIcon(false))
		for status, want := range map[string]string{"ok": "✓", "warning": "!", "missing": "✗", "error": "✗", "other": "?"} {
			assert.Equal(t, want, StatusIconTri(status), status)
		}
		assert.Equal(t, "  a   1\n  bb  \n", RenderTable([][]string{{"a", "1"}, {}, {"bb"}}))
	})
	assert.Equal(t, "\x1b]8;;http://x\x1b\\\x1b[4mtext\x1b[0m\x1b]8;;\x1b\\", Hyperlink("http://x", "text"))
}
