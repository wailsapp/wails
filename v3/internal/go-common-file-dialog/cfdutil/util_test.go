//go:build !windows

package cfdutil

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/wailsapp/wails/v3/internal/go-common-file-dialog/cfd"
)

func TestHelpersPropagateUnsupported(t *testing.T) {
	const message = "common file dialogs are only available on windows"
	_, err := ShowOpenFileDialog(cfd.DialogConfig{})
	assert.EqualError(t, err, message)
	files, err := ShowOpenMultipleFilesDialog(cfd.DialogConfig{})
	assert.EqualError(t, err, message)
	assert.Nil(t, files)
	_, err = ShowPickFolderDialog(cfd.DialogConfig{})
	assert.EqualError(t, err, message)
	_, err = ShowSaveFileDialog(cfd.DialogConfig{})
	assert.EqualError(t, err, message)
}
