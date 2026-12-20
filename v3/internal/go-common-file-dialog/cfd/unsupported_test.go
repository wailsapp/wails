//go:build !windows

package cfd

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestConstructorsAreUnsupported(t *testing.T) {
	check := func(dialog any, err error) {
		t.Helper()
		assert.Nil(t, dialog)
		assert.EqualError(t, err, "common file dialogs are only available on windows")
	}
	check(NewOpenFileDialog(DialogConfig{}))
	check(NewOpenMultipleFilesDialog(DialogConfig{}))
	check(NewSelectFolderDialog(DialogConfig{}))
	check(NewSelectMultipleFoldersDialog(DialogConfig{}))
	check(NewSaveFileDialog(DialogConfig{}))
}
