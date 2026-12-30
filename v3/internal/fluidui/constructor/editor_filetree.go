package constructor

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/wailsapp/wails/v3/internal/fluidui/workspaces"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
	"github.com/wailsapp/wails/v3/pkg/fluidui/syntax"
	_ "golang.org/x/image/bmp" // decoders for pictures the Files panel previews
	_ "golang.org/x/image/webp"
)

// The Files panel is the project as a tree, every file in it, as an IDE shows one.
// Go opens in the Go editor, other text in the same editor without the Go tooling,
// and an image as a picture.
const (
	filesTree  = "files:tree"
	codeImage  = "code:image"
	filesEvery = 2 * time.Second // how often an open folder is looked at again

	plainLimit = 2 << 20 // text larger than this is not opened
)

// filesSkipped are folders that are the tools' rather than the project's.
var filesSkipped = []string{".git", ".wails", "node_modules", ".idea", ".cache", ".DS_Store"}

var imageExtensions = []string{".png", ".jpg", ".jpeg", ".gif", ".webp", ".bmp"}

type fileTree struct {
	view     *fluidui.TreeView
	root     string
	entries  map[string][]fileEntry // by folder, from the project's root ("")
	expanded map[string]bool
	listed   time.Time
	shown    string // what the tree last showed, to rebuild only for a change
	// project shows the project by what it is made of, not its folders; files are all
	// its files then, and closed the parts and packages closed in it.
	project bool
	files   []string
	closed  map[string]bool
}

type fileEntry struct {
	name string
	dir  bool
}

func (e *Editor) mountFilesTree(host string) error {
	t := &e.code.tree
	t.entries, t.expanded = map[string][]fileEntry{}, map[string]bool{"": true}
	var err error
	t.view, err = e.UI.AddTreeView(fluidui.TreeViewOptions{ID: filesTree, Parent: host, Bounds: fluidui.Rect{W: 4, H: 4}, RowHeight: 24, FixedRowHeight: true, TextSize: 13, Indent: 14, Guides: true,
		OnActivate: e.chooseTreeFile,
		OnSelect:   e.chooseTreeFile,
		OnExpand: func(change fluidui.TreeExpansion) {
			if strings.HasPrefix(change.ID, "part:") || strings.HasPrefix(change.ID, "pkg:") {
				if t.closed == nil {
					t.closed = map[string]bool{}
				}
				t.closed[change.ID] = !change.Expanded
				return
			}
			folder := strings.TrimPrefix(change.ID, "dir:")
			t.expanded[folder] = change.Expanded
			if change.Expanded {
				t.listed = time.Time{} // look now
			}
		},
		RowTooltip: func(id string) string {
			if rel, ok := strings.CutPrefix(id, "file:"); ok {
				return rel
			}
			return ""
		},
	})
	if err != nil {
		return err
	}
	e.widgets[filesTree] = t.view.Root()
	t.view.Root().ScrollArea = workspaces.Firm()
	return nil
}

// chooseTreeFile opens a file chosen in the tree, once the tree is done with its event.
func (e *Editor) chooseTreeFile(id string) {
	rel, ok := strings.CutPrefix(id, "file:")
	if !ok || e.code.panel != nil && rel == e.code.fileShown() {
		return
	}
	e.code.moveTo = rel
}

// listFolder is a folder's entries: folders first, then files, by name.
func listFolder(path string) []fileEntry {
	items, err := os.ReadDir(path)
	if err != nil {
		return nil
	}
	var entries []fileEntry
	for _, item := range items {
		name := item.Name()
		if slices.Contains(filesSkipped, name) {
			continue
		}
		dir := item.IsDir()
		if item.Type()&os.ModeSymlink != 0 {
			if info, err := os.Stat(filepath.Join(path, name)); err == nil {
				dir = info.IsDir()
			}
		}
		entries = append(entries, fileEntry{name: name, dir: dir})
	}
	slices.SortFunc(entries, func(a, b fileEntry) int {
		if a.dir != b.dir {
			if a.dir {
				return -1
			}
			return 1
		}
		return strings.Compare(strings.ToLower(a.name), strings.ToLower(b.name))
	})
	return entries
}

// syncFilesTree keeps the tree true to the project's folders that are open, and the
// file in the editor chosen in it.
func (e *Editor) syncFilesTree() bool {
	t := &e.code.tree
	if t.view == nil || !e.goCode() {
		return false
	}
	root, err := ProjectDirectory(e.Path)
	if err != nil {
		return false
	}
	if root != t.root {
		t.root, t.entries, t.expanded = root, map[string][]fileEntry{}, map[string]bool{"": true}
		t.listed = time.Time{}
	}
	current := ""
	if e.code.panel != nil {
		current = e.code.fileShown()
		// The open file's folders are open, so it can be seen where it is.
		for folder := filepath.ToSlash(filepath.Dir(current)); folder != "." && folder != "/" && folder != ""; folder = filepath.ToSlash(filepath.Dir(folder)) {
			if !t.expanded[folder] {
				t.expanded[folder], t.listed = true, time.Time{}
			}
		}
	}
	if t.project {
		if time.Since(t.listed) >= filesEvery {
			t.listed, t.files = time.Now(), projectFiles(root)
		}
		nodes, expanded := projectNodes(t.files, t.closed)
		key := fmt.Sprint("project", nodes, expanded, current)
		if key == t.shown {
			return false
		}
		t.shown = key
		e.filesShown = strings.Join(t.files, "\x00") + "\x01" + current
		e.reportBuild(t.view.SetTree(nodes, expanded))
		if current != "" {
			_ = t.view.Select("file:" + current)
		}
		return true
	}
	if time.Since(t.listed) >= filesEvery {
		t.listed = time.Now()
		for folder, open := range t.expanded {
			if open {
				t.entries[folder] = listFolder(filepath.Join(root, filepath.FromSlash(folder)))
			}
		}
	}
	var nodes []fluidui.TreeNode
	var expanded, names []string
	var add func(folder string)
	add = func(folder string) {
		parent := ""
		if folder != "" {
			parent = "dir:" + folder
		}
		for _, entry := range t.entries[folder] {
			rel := entry.name
			if folder != "" {
				rel = folder + "/" + entry.name
			}
			if entry.dir {
				node := fluidui.TreeNode{ID: "dir:" + rel, Parent: parent, Text: entry.name, Icon: lucide.Folder, Branch: true, Muted: strings.HasPrefix(entry.name, ".")}
				if t.expanded[rel] {
					node.Icon = lucide.FolderOpen
					expanded = append(expanded, node.ID)
				}
				nodes = append(nodes, node)
				if t.expanded[rel] {
					add(rel)
				}
				continue
			}
			names = append(names, rel)
			nodes = append(nodes, fluidui.TreeNode{ID: "file:" + rel, Parent: parent, Text: entry.name, Icon: fileIcon(entry.name), Muted: strings.HasSuffix(entry.name, "_gen.go") || strings.HasPrefix(entry.name, ".")})
		}
	}
	add("")
	key := fmt.Sprint(nodes, expanded, current)
	if key == t.shown {
		return false
	}
	t.shown = key
	e.filesShown = strings.Join(names, "\x00") + "\x01" + current
	e.reportBuild(t.view.SetTree(nodes, expanded))
	if current != "" {
		_ = t.view.Select("file:" + current)
	}
	return true
}

func fileIcon(name string) lucide.Icon {
	switch ext := strings.ToLower(filepath.Ext(name)); {
	case ext == ".go":
		return lucide.FileCode
	case slices.Contains(imageExtensions, ext), ext == ".svg", ext == ".ico":
		return lucide.FileImage
	case ext == ".json", ext == ".yaml", ext == ".yml", ext == ".toml", name == "go.mod", name == "go.sum":
		return lucide.FileCog
	case ext == ".sh", ext == ".bash":
		return lucide.FileTerminal
	case ext == ".md", ext == ".txt":
		return lucide.FileText
	}
	return lucide.File
}

// syntaxFor colours a file by its kind.
func syntaxFor(name string) syntax.Language {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".go":
		return syntax.Go
	case ".json":
		return syntax.JSON
	case ".js", ".mjs", ".cjs", ".jsx":
		return syntax.JavaScript
	case ".ts", ".tsx":
		return syntax.TypeScript
	case ".py":
		return syntax.Python
	case ".sh", ".bash", ".zsh":
		return syntax.Shell
	case ".sql":
		return syntax.SQL
	case ".diff", ".patch":
		return syntax.Diff
	}
	return syntax.Plain
}

// openProjectFile opens a file of the project in the Editor panel, by its kind.
func (e *Editor) openProjectFile(rel string) {
	if strings.EqualFold(filepath.Ext(rel), ".go") {
		e.moveToFile(filepath.FromSlash(rel), 0, codeFileVerb)
		return
	}
	root, err := ProjectDirectory(e.Path)
	if err != nil {
		e.Status = err.Error()
		return
	}
	path := filepath.Join(root, filepath.FromSlash(rel))
	switch ext := strings.ToLower(filepath.Ext(rel)); {
	case slices.Contains(imageExtensions, ext):
		e.showImageFile(path)
	case ext == ".svg":
		e.showSVGFile(path)
	default:
		e.showPlainFile(path)
	}
}

func contentHash(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:8])
}

// showPlainFile opens text that is not Go: the same editor, without gopls, the
// compiler or breakpoints, written back exactly as typed.
func (e *Editor) showPlainFile(path string) {
	info, err := os.Stat(path)
	if err != nil {
		e.Status = err.Error()
		return
	}
	if info.Size() > plainLimit {
		e.Status = fmt.Sprintf("%s is %s: too large to open here. Open in system editor opens it.", filepath.Base(path), byteSize(info.Size()))
		return
	}
	data, err := os.ReadFile(path)
	if err != nil {
		e.Status = err.Error()
		return
	}
	if bytes.IndexByte(data[:min(len(data), 8000)], 0) >= 0 || !utf8.Valid(data) {
		e.Status = fmt.Sprintf("%s is not text (%s)", filepath.Base(path), byteSize(info.Size()))
		return
	}
	text := string(data)
	e.code.mountPanel(&codePanel{view: e.Path, target: e.projectPath(path), file: true, plain: true, tabs: strings.Contains(text, "\t"),
		method: MethodCode{SourceLocation: SourceLocation{File: path, Line: 1}, Source: text, Hash: contentHash(data)}, shown: plainShown(text)}, 0)
	e.Status = e.projectPath(path)
}

// plainShown is a text file as the editor shows it: tabs as spaces, which a text
// field cannot draw.
func plainShown(text string) string { return strings.ReplaceAll(text, "\t", codeIndent) }

// plainStored is the editor's text as the file keeps it. A file indented with tabs
// gets its tabs back at the start of lines; any other keeps what was typed, so YAML
// and JSON indentation are left alone.
func plainStored(text string, tabs bool) string {
	if !tabs {
		return text
	}
	lines := strings.SplitAfter(text, "\n")
	for i, line := range lines {
		body := strings.TrimLeft(line, " ")
		indent := len(line) - len(body)
		lines[i] = strings.Repeat("\t", indent/len(codeIndent)) + strings.Repeat(" ", indent%len(codeIndent)) + body
	}
	return strings.Join(lines, "")
}

// writePlain saves a text file, unless it changed on disk since it was read.
func (e *Editor) writePlain() error {
	panel, source := e.code.panel, e.widgets[codeSource]
	path := panel.method.File
	if current, err := os.ReadFile(path); err == nil && contentHash(current) != panel.method.Hash {
		return errCodeChanged
	}
	data := []byte(plainStored(source.Text, panel.tabs))
	mode := os.FileMode(0o644)
	if info, err := os.Stat(path); err == nil {
		mode = info.Mode().Perm()
	}
	if err := writeFileAtomic(path, data, mode); err != nil {
		return err
	}
	panel.method.Source, panel.method.Hash, panel.shown = string(data), contentHash(data), source.Text
	return nil
}

// writeFileAtomic replaces a file by renaming a finished copy over it, so a failed
// write never leaves half a file.
func writeFileAtomic(path string, data []byte, mode os.FileMode) error {
	temp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".*")
	if err != nil {
		return err
	}
	name := temp.Name()
	defer os.Remove(name)
	if _, err := temp.Write(data); err != nil {
		temp.Close()
		return err
	}
	if err := temp.Chmod(mode); err != nil {
		temp.Close()
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	return os.Rename(name, path)
}

// syncPlain follows a text file changed on disk while nothing in the editor is unsaved.
func (e *Editor) syncPlain() {
	panel := e.code.panel
	data, err := os.ReadFile(panel.method.File)
	if err != nil || contentHash(data) == panel.method.Hash {
		return
	}
	if e.code.dirty() {
		e.setCodeMessage(filepath.Base(panel.method.File) + " changed on disk. Your text is kept, and Save asks which version to keep.")
		return
	}
	text := string(data)
	panel.method.Source, panel.method.Hash, panel.shown, panel.tabs = text, contentHash(data), plainShown(text), strings.Contains(text, "\t")
	e.widgets[codeSource].Text = panel.shown
}

// showImageFile shows a picture in the Editor panel, with its size.
func (e *Editor) showImageFile(path string) {
	bitmap, err := fluidui.LoadBitmap(path)
	if err != nil {
		e.Status = fmt.Sprintf("%s could not be shown: %v", filepath.Base(path), err)
		return
	}
	info, _ := os.Stat(path)
	size := ""
	if info != nil {
		size = " · " + byteSize(info.Size())
	}
	width, height := bitmap.Size()
	e.code.mountPanel(&codePanel{view: e.Path, target: e.projectPath(path), file: true, image: bitmap,
		imageInfo: fmt.Sprintf("%d × %d%s", width, height, size), method: MethodCode{SourceLocation: SourceLocation{File: path, Line: 1}}}, 0)
	e.Status = e.projectPath(path)
}

// showSVGFile previews an SVG as the picture it draws, and opens it as the text it is
// when the preview cannot read it.
func (e *Editor) showSVGFile(path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		e.Status = err.Error()
		return
	}
	bitmap, width, height, err := renderSVG(data, e.Theme.Foreground)
	if err != nil {
		e.showPlainFile(path)
		e.Status = fmt.Sprintf("%s opens as text: %v", filepath.Base(path), err)
		return
	}
	e.code.mountPanel(&codePanel{view: e.Path, target: e.projectPath(path), file: true, image: bitmap,
		imageInfo: fmt.Sprintf("SVG %g × %g · %s", width, height, byteSize(int64(len(data)))), method: MethodCode{SourceLocation: SourceLocation{File: path, Line: 1}}}, 0)
	e.Status = e.projectPath(path)
}

// paintCodeImage draws the panel's picture whole, on a checkerboard that shows where
// it is clear, and at its own size when that fits.
func (e *Editor) paintCodeImage(r *fluidui.Renderer, b fluidui.Rect) {
	panel := e.code.panel
	if panel == nil || panel.image == nil {
		return
	}
	r.Fill(b, 6, e.Theme.Muted)
	cell := 10.
	light := e.Theme.Background
	for y := 0.; y < b.H; y += cell {
		for x := 0.; x < b.W; x += cell {
			if int(x/cell+y/cell)%2 == 0 {
				r.Fill(fluidui.Rect{X: b.X + x, Y: b.Y + y, W: min(cell, b.W-x), H: min(cell, b.H-y)}, 0, light)
			}
		}
	}
	width, height := panel.image.Size()
	box := b.Inset(16)
	scale := min(1, min(box.W/float64(width), box.H/float64(height)))
	shown := fluidui.Rect{W: float64(width) * scale, H: float64(height) * scale}
	shown.X, shown.Y = box.X+(box.W-shown.W)/2, box.Y+(box.H-shown.H)/2
	_ = r.DrawBitmap(shown, panel.image, fluidui.ImageContain, 0)
}

func byteSize(size int64) string {
	switch {
	case size >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(size)/(1<<20))
	case size >= 1<<10:
		return fmt.Sprintf("%.0f KB", float64(size)/(1<<10))
	}
	return fmt.Sprintf("%d bytes", size)
}
