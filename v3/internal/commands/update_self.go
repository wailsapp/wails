package commands

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/pterm/pterm"
	"github.com/wailsapp/wails/v3/internal/github"
	"github.com/wailsapp/wails/v3/internal/term"
	"github.com/wailsapp/wails/v3/internal/version"
)

type UpdateOptions struct {
	Nightly  bool `name:"nightly" description:"Switch to the latest nightly CLI"`
	Stable   bool `name:"stable" description:"Switch to the latest stable CLI"`
	NoColour bool `name:"n" description:"Disable colour output"`
}

// Update replaces this CLI installation while retaining its release channel.
func Update(options *UpdateOptions) error {
	executable, err := os.Executable()
	if err != nil {
		return fmt.Errorf("locate running CLI executable: %w", err)
	}
	return updateCLIInPlace(options, version.String(), executable)
}

func cliUpdateChannel(options *UpdateOptions, current string) (string, error) {
	if options.Nightly && options.Stable {
		return "", errors.New("choose either -nightly or -stable, not both")
	}
	if options.Nightly {
		return "nightly", nil
	}
	if options.Stable {
		return "stable", nil
	}
	parsed, err := github.NewSemanticVersion(current)
	if err != nil {
		return "", fmt.Errorf("cannot determine the current release channel: %w; choose -nightly or -stable", err)
	}
	if parsed.Version.Prerelease != "" {
		return "nightly", nil
	}
	return "stable", nil
}

func updateCLIInPlace(options *UpdateOptions, current, executable string) error {
	channel, err := cliUpdateChannel(options, current)
	if err != nil {
		return err
	}
	if options.NoColour {
		term.DisableColor()
	}
	term.Header("Update CLI")
	pterm.Printf("Checking the %s channel...\n", channel)
	var target *github.SemanticVersion
	if channel == "nightly" {
		target, err = github.GetLatestNightly()
	} else {
		target, err = github.GetLatestStableRelease()
	}
	if err != nil {
		return fmt.Errorf("check %s CLI updates: %w", channel, err)
	}
	if target.String() == strings.TrimPrefix(current, "v") {
		pterm.Println("You're up to date!")
		return nil
	}
	if !options.Nightly && !options.Stable {
		installed, err := github.NewSemanticVersion(current)
		if err != nil {
			return err
		}
		if !target.Version.GreaterThan(installed.Version) {
			pterm.Println("You're up to date!")
			return nil
		}
	}
	if err := installCLIInPlace(executable, "v"+target.String()); err != nil {
		return err
	}
	pterm.Printf("Updated CLI to v%s (%s).\n", target, channel)
	return nil
}

func installCLIInPlace(executable, targetVersion string) error {
	target, err := filepath.EvalSymlinks(executable)
	if err != nil {
		return fmt.Errorf("locate CLI executable: %w", err)
	}
	info, err := os.Stat(target)
	if err != nil {
		return err
	}
	stage, err := os.MkdirTemp(filepath.Dir(target), ".wails3-update-*")
	if err != nil {
		return fmt.Errorf("create update staging directory beside %s: %w", target, err)
	}
	defer os.RemoveAll(stage)
	cmd := exec.Command("go", "install", "github.com/wailsapp/wails/v3/cmd/wails3@"+targetVersion)
	cmd.Dir = stage
	cmd.Env = append(os.Environ(), "GOBIN="+stage, "GOWORK=off", "GOOS="+runtime.GOOS, "GOARCH="+runtime.GOARCH)
	pterm.Printf("Building Wails CLI %s...\n", targetVersion)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("build CLI update: %w\n%s", err, output)
	}
	name := "wails3"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	staged := filepath.Join(stage, name)
	if err := os.Chmod(staged, info.Mode().Perm()); err != nil {
		return fmt.Errorf("prepare CLI update: %w", err)
	}
	if err := replaceCLIExecutable(target, staged); err != nil {
		return fmt.Errorf("replace CLI at %s: %w", target, err)
	}
	return nil
}

func replaceCLIExecutable(target, staged string) error {
	if runtime.GOOS == "windows" {
		return replaceCLIWithBackup(target, staged)
	}
	return os.Rename(staged, target)
}

// Windows permits renaming a running executable but cannot overwrite its image.
func replaceCLIWithBackup(target, staged string) error {
	backup := target + ".wails-update-old"
	if err := os.Remove(backup); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("remove previous CLI backup (close older CLI processes first): %w", err)
	}
	if err := os.Rename(target, backup); err != nil {
		return err
	}
	if err := os.Rename(staged, target); err != nil {
		return errors.Join(err, os.Rename(backup, target))
	}
	// The old image can remain locked until this process exits.
	_ = os.Remove(backup)
	return nil
}
