package utilities

import (
	"context"
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"
)

const previewLimit = 1 << 20
const directoryLimit = 20000

type fileResult struct {
	generation   uint64
	directory    bool
	path         string
	nodes        []fluidui.TreeNode
	text, detail string
	err          error
}

// readDirectory reads one level only. Expanding a directory queues its own read;
// symlinks remain leaves so a cycle cannot recursively traverse the filesystem.
func readDirectory(ctx context.Context, path string) ([]fluidui.TreeNode, error) {
	dir, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer dir.Close()
	var nodes []fluidui.TreeNode
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		entries, err := dir.ReadDir(256)
		for _, entry := range entries {
			if len(nodes) >= directoryLimit {
				return nil, fmt.Errorf("directory exceeds %d entries", directoryLimit)
			}
			label := entry.Name()
			if entry.Type()&os.ModeSymlink != 0 {
				label += " →"
			}
			nodes = append(nodes, fluidui.TreeNode{ID: filepath.Join(path, entry.Name()), Parent: path, Text: label, Branch: entry.IsDir()})
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
	}
	slices.SortStableFunc(nodes, func(a, b fluidui.TreeNode) int {
		if a.Branch != b.Branch {
			if a.Branch {
				return -1
			}
			return 1
		}
		return strings.Compare(strings.ToLower(a.Text), strings.ToLower(b.Text))
	})
	return nodes, nil
}

func readPreview(ctx context.Context, path string) (string, string, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return "", "", err
	}
	// Do not open FIFOs, devices, sockets or links: opening can block before a
	// context can be checked. File picking here is for regular file previews.
	if !info.Mode().IsRegular() {
		return "", "", fmt.Errorf("preview requires a regular file (%s)", info.Mode().Type())
	}
	file, err := os.Open(path)
	if err != nil {
		return "", "", err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, previewLimit+1))
	if err != nil {
		return "", "", err
	}
	if err = ctx.Err(); err != nil {
		return "", "", err
	}
	truncated := len(data) > previewLimit
	if truncated {
		data = data[:previewLimit]
		for len(data) > 0 && !utf8.Valid(data) && len(data) > previewLimit-4 {
			data = data[:len(data)-1]
		}
	}
	if strings.IndexByte(string(data), 0) >= 0 || !utf8.Valid(data) {
		return "", "", fmt.Errorf("binary or non-UTF-8 file; text preview unavailable")
	}
	detail := fmt.Sprintf("%s · %d bytes", info.ModTime().Format("2006-01-02 15:04"), info.Size())
	if truncated {
		detail += " · preview limited to 1 MiB"
	}
	return string(data), detail, nil
}
