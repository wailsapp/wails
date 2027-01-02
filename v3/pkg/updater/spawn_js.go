//go:build js

package updater

import (
	"errors"
	"os/exec"
)

func applyDetachAttrs(*exec.Cmd) {}

func wrapHelperSpawnError(err error) error { return err }

// A page cannot replace itself. Reloading it gets the version its host has.
func startHelper(*exec.Cmd) error {
	return errors.New("updater: a page cannot start the update helper")
}
