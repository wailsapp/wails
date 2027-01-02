//go:build js

package fileexplorer

import (
	"context"
	"errors"
	"syscall"
)

func explorerBinArgs(context.Context, string, bool) (string, []string, error) {
	return "", nil, errors.New("a page cannot open a file manager")
}

func sysProcAttr(string, bool) *syscall.SysProcAttr { return nil }
