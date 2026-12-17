// Package clipboard adapts the desktop's text clipboard without retaining a
// native window handle. Native calls and commands run only for explicit actions.
package clipboard

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"runtime"
	"time"
)

var ErrUnavailable = errors.New("no desktop text clipboard available")

type command struct {
	name string
	args []string
}
type runner func(command, string, bool) (string, error)

// Clipboard implements the renderer's text Clipboard interface. On Linux it
// uses wl-clipboard under Wayland, or xclip/xsel under X11; macOS uses pbcopy;
// Windows uses the Unicode Win32 clipboard.
type Clipboard struct {
	read, write  command
	run          runner
	readNative   func() (string, error)
	writeNative  func(string) error
	readFormats  func([]string) (string, []byte, error)
	writeFormats func(map[string][]byte) error
}

func New() *Clipboard {
	if c := platformClipboard(); c != nil {
		return c
	}
	return choose(runtime.GOOS, os.Getenv("WAYLAND_DISPLAY") != "", os.Getenv("DISPLAY") != "", exec.LookPath)
}

func choose(platform string, wayland, x11 bool, lookup func(string) (string, error)) *Clipboard {
	c := &Clipboard{run: runCommand}
	exists := func(name string) bool { _, err := lookup(name); return err == nil }
	switch {
	case platform == "darwin" && exists("pbcopy") && exists("pbpaste"):
		c.read, c.write = command{name: "pbpaste"}, command{name: "pbcopy"}
	case platform == "linux" && wayland && exists("wl-copy") && exists("wl-paste"):
		c.read, c.write = command{"wl-paste", []string{"--no-newline", "--type", "text"}}, command{"wl-copy", []string{"--type", "text/plain;charset=utf-8"}}
	case platform == "linux" && x11 && exists("xclip"):
		c.read, c.write = command{"xclip", []string{"-selection", "clipboard", "-out"}}, command{"xclip", []string{"-selection", "clipboard", "-in"}}
	case platform == "linux" && x11 && exists("xsel"):
		c.read, c.write = command{"xsel", []string{"--clipboard", "--output"}}, command{"xsel", []string{"--clipboard", "--input"}}
	}
	return c
}

func (c *Clipboard) ReadText() (string, error) {
	if c != nil && c.readNative != nil {
		return c.readNative()
	}
	if c == nil || c.read.name == "" {
		return "", ErrUnavailable
	}
	return c.run(c.read, "", true)
}
func (c *Clipboard) WriteText(value string) error {
	if c != nil && c.writeNative != nil {
		return c.writeNative(value)
	}
	if c == nil || c.write.name == "" {
		return ErrUnavailable
	}
	_, err := c.run(c.write, value, false)
	return err
}
func runCommand(cmd command, value string, read bool) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	process := exec.CommandContext(ctx, cmd.name, cmd.args...)
	if runtime.GOOS == "darwin" {
		// pbcopy/pbpaste derive their text encoding from the locale. Finder and
		// other GUI launchers need not provide Terminal's UTF-8 environment.
		process.Env = append(os.Environ(), "LC_ALL=en_US.UTF-8")
	}
	process.WaitDelay = 100 * time.Millisecond
	process.Stdin = bytes.NewBufferString(value)
	if read {
		result, err := process.Output()
		return string(result), err
	}
	// Nil stdout/stderr connect directly to the null device. An io.Writer
	// such as io.Discard makes os/exec pipes that a forked clipboard owner
	// could inherit and keep open after its launching process exits.
	return "", process.Run()
}

// ReadFormats prefers native multi-format exchange and preserves plain-text
// behaviour for command-based clipboard providers.
func (c *Clipboard) ReadFormats(preferred []string) (string, []byte, error) {
	if c != nil && c.readFormats != nil {
		return c.readFormats(preferred)
	}
	value, err := c.ReadText()
	return "text/plain", []byte(value), err
}
func (c *Clipboard) WriteFormats(formats map[string][]byte) error {
	if c != nil && c.writeFormats != nil {
		return c.writeFormats(formats)
	}
	return c.WriteText(string(formats["text/plain"]))
}
