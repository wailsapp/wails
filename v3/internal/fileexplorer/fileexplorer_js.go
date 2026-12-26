//go:build js

package fileexplorer

import (
	"context"
	"errors"
	"syscall"
)

func explorerBinArgs(context.Context, string, bool) (string, []string, error) {
	return "", nil, errors.New("file explorer is not available in the browser")
}

func sysProcAttr(string, bool) *syscall.SysProcAttr { return nil }
