package constructor

import (
	"io/fs"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// The Files panel shows the project's folders as they are on disk, or the project as
// what it is made of: its interface, its Go by package, its assets, and how it is built.
// Its header chooses which.

const (
	filesViewFiles   = "files"
	filesViewProject = "project"
	projectFileLimit = 4000 // a project bigger than this shows its first files
)

// projectGroup is one of the parts a project is shown in, with how its files are told.
type projectGroup struct {
	id, label, icon string
	holds           func(rel string) bool
}

var projectGroups = []projectGroup{
	{"interface", "Interface", "layout-template", func(rel string) bool { return strings.HasSuffix(rel, ".view.json") }},
	{"go", "Go", "file-code", func(rel string) bool { return strings.HasSuffix(rel, ".go") }},
	{"assets", "Assets", "image", func(rel string) bool {
		ext := strings.ToLower(path.Ext(rel))
		return slices.Contains(imageExtensions, ext) || slices.Contains([]string{".svg", ".ico", ".ttf", ".otf", ".woff", ".woff2"}, ext) || strings.HasPrefix(rel, "assets/")
	}},
	{"build", "Build & config", "hammer", func(rel string) bool {
		base := path.Base(rel)
		return strings.HasPrefix(rel, "build/") || slices.Contains([]string{"go.mod", "go.sum", "wails.yaml", "wails.json", "Taskfile.yml", "Makefile"}, base) || strings.HasSuffix(base, ".yaml") || strings.HasSuffix(base, ".yml")
	}},
	{"other", "Other files", "files", func(string) bool { return true }},
}

// projectFiles is every file of the project below root, by path from it, but those
// filesSkipped keeps out of the tree.
func projectFiles(root string) []string {
	var files []string
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if p != root && slices.Contains(filesSkipped, d.Name()) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return nil
		}
		if len(files) >= projectFileLimit {
			return filepath.SkipAll
		}
		if rel, err := filepath.Rel(root, p); err == nil {
			files = append(files, filepath.ToSlash(rel))
		}
		return nil
	})
	slices.SortFunc(files, func(a, b string) int { return strings.Compare(strings.ToLower(a), strings.ToLower(b)) })
	return files
}

// projectNodes is the project's files in its parts. Go files are by package, each a
// folder; the rest sit in their part by name, with their folder beside it. A part is
// open unless it has been closed.
func projectNodes(files []string, closed map[string]bool) (nodes []fluidui.TreeNode, expanded []string) {
	parts := map[string][]string{}
	for _, rel := range files {
		for _, g := range projectGroups {
			if g.holds(rel) {
				parts[g.id] = append(parts[g.id], rel)
				break
			}
		}
	}
	for _, g := range projectGroups {
		members := parts[g.id]
		if len(members) == 0 {
			continue
		}
		id := "part:" + g.id
		icon, _ := lucide.Lookup(g.icon)
		nodes = append(nodes, fluidui.TreeNode{ID: id, Text: g.label, Icon: icon, Branch: true, Detail: itemCount(len(members))})
		if closed[id] {
			continue
		}
		expanded = append(expanded, id)
		if g.id == "go" {
			packages := map[string][]string{}
			var order []string
			for _, rel := range members {
				dir := path.Dir(rel)
				if _, seen := packages[dir]; !seen {
					order = append(order, dir)
				}
				packages[dir] = append(packages[dir], rel)
			}
			for _, dir := range order {
				pkg := "pkg:" + dir
				name := dir
				if dir == "." {
					name = "main"
				}
				nodes = append(nodes, fluidui.TreeNode{ID: pkg, Parent: id, Text: name, Icon: lucide.Package, Branch: true})
				if closed[pkg] {
					continue
				}
				expanded = append(expanded, pkg)
				for _, rel := range packages[dir] {
					nodes = append(nodes, projectFileNode(rel, pkg, false))
				}
			}
			continue
		}
		for _, rel := range members {
			nodes = append(nodes, projectFileNode(rel, id, true))
		}
	}
	return nodes, expanded
}

func projectFileNode(rel, parent string, folder bool) fluidui.TreeNode {
	base := path.Base(rel)
	node := fluidui.TreeNode{ID: "file:" + rel, Parent: parent, Text: base, Icon: fileIcon(base), Muted: strings.HasSuffix(base, "_gen.go") || strings.HasPrefix(base, ".")}
	if dir := path.Dir(rel); folder && dir != "." {
		node.Detail = dir
	}
	return node
}

func itemCount(n int) string {
	if n == 1 {
		return "1 file"
	}
	return strconv.Itoa(n) + " files"
}
