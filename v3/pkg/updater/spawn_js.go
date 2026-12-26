//go:build js

package updater

import (
	"errors"
	"fmt"
	"os/exec"
)

func applyDetachAttrs(*exec.Cmd) {}

func wrapHelperSpawnError(err error) error {
	return fmt.Errorf("updater: spawn helper: %w", err)
}

func startHelper(*exec.Cmd) error {
	return errors.New("processes cannot be started in the browser")
}
