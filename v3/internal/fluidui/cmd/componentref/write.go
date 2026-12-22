package main

import (
	"bytes"
	"fmt"
	"html"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/componentref"
	"golang.org/x/image/webp"
)

// Where the pages and pictures go, inside the mpress site.
const (
	pageDir    = "content/experimental/fluidui/reference/components"
	pageSlug   = "experimental/fluidui/reference/components"
	pictureDir = "static/assets/fluidui/reference"
	// guidePictureDir holds the guides' pictures, such as the layout diagrams.
	guidePictureDir = "static/assets/fluidui/guides"
	pictureURL      = "/assets/fluidui/reference"
)

type writeOptions struct {
	Docs, UI string
	Only     []string
	Pictures bool
}

func write(o writeOptions) error {
	api, err := loadAPI(o.UI)
	if err != nil {
		return err
	}
	entries := componentref.Entries()
	for _, id := range o.Only {
		if _, ok := componentref.Lookup(id); !ok {
			return fmt.Errorf("no entry %q", id)
		}
	}
	if len(o.Only) == 0 {
		if err := writeIndex(o.Docs); err != nil {
			return err
		}
		if err := writeNav(o.Docs); err != nil {
			return err
		}
	}
	for _, e := range entries {
		if len(o.Only) > 0 && !slices.Contains(o.Only, e.ID) {
			continue
		}
		if o.Pictures {
			if err := picture(o.Docs, e.ID); err != nil {
				return err
			}
		}
		page, err := renderPage(o.Docs, e, api)
		if err != nil {
			return err
		}
		path := filepath.Join(o.Docs, pageDir, e.ID+".md")
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, page, 0o644); err != nil {
			return err
		}
		fmt.Println("wrote", path)
	}
	return nil
}

// picture draws an entry in both themes, each in its own process because a
// process can run one window, and keeps them as WebP.
func picture(docs, id string) error { return pictureIn(docs, pictureDir, id) }

// pictureIn is picture, written to dir under the site's static files.
func pictureIn(docs, dir, id string) error {
	self, err := os.Executable()
	if err != nil {
		return err
	}
	tmp, err := os.MkdirTemp("", "componentref-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	if err := os.MkdirAll(filepath.Join(docs, dir), 0o755); err != nil {
		return err
	}
	for _, theme := range []string{"light", "dark"} {
		png := filepath.Join(tmp, theme+".png")
		args := []string{"-capture", id, "-out", png}
		if theme == "dark" {
			args = append(args, "-dark")
		}
		cmd := exec.Command(self, args...)
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("%s (%s): %w", id, theme, err)
		}
		webp := filepath.Join(docs, dir, fmt.Sprintf("%s-%s.webp", id, theme))
		if out, err := exec.Command("cwebp", "-quiet", "-q", "86", png, "-o", webp).CombinedOutput(); err != nil {
			return fmt.Errorf("cwebp: %v: %s", err, out)
		}
	}
	return nil
}

func renderPage(docs string, e componentref.Entry, api *apiDocs) ([]byte, error) {
	source, err := e.Source()
	if err != nil {
		return nil, err
	}
	var b bytes.Buffer
	fmt.Fprintf(&b, "---\ntitle: %q\ndescription: %q\nslug: %q\nsourcePath: %q\n---\n\n",
		e.Name, e.Summary, pageSlug+"/"+e.ID, pageSlug+"/"+e.ID+".md")
	figure, err := pictureFigure(docs, e)
	if err != nil {
		return nil, err
	}
	b.WriteString(figure)
	b.WriteString("\n## Example\n\n")
	if e.Mount != nil {
		b.WriteString("This is the code that drew the picture above. It adds the component to a `*fluidui.UI`, under\nthe widget whose ID is `parent`.\n\n")
	} else {
		b.WriteString("This is the code that drew the picture above. It returns an `Element`, which you can put\nanywhere a window's tree takes one.\n\n")
	}
	fmt.Fprintf(&b, "```go\n%s\n```\n\n## API\n", source)
	for _, name := range e.API {
		section, err := api.section(name)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", e.ID, err)
		}
		b.WriteString("\n" + section)
	}
	if len(e.API) > 0 {
		fmt.Fprintf(&b, "\nTo read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui %s`, with any name above.\n", e.API[0])
	}
	return []byte(strings.ReplaceAll(b.String(), "\n\n\n", "\n\n")), nil
}

// indexPage lists every component under its group, each with its picture.
func indexPage() []byte {
	var b strings.Builder
	fmt.Fprintf(&b, "---\ntitle: %q\ndescription: %q\nslug: %q\nsourcePath: %q\n---\n\n",
		"Components", "Every FluidUI component, with a picture, an example and its API.", pageSlug, pageSlug+"/index.md")
	b.WriteString("Every component is in package `github.com/wailsapp/wails/v3/pkg/fluidui`, and looks right in\nevery skin. Each page shows one running, the Go that made it, and its API. To see them\nall at once, make the [component gallery](/experimental/fluidui/components/).\n")
	for _, g := range componentref.Groups() {
		if len(g.Entries) == 0 {
			continue
		}
		fmt.Fprintf(&b, "\n## %s\n\n@cards{cols=\"3\"}\n", g.Name)
		for i, e := range g.Entries {
			if i > 0 {
				b.WriteString("---\n")
			}
			fmt.Fprintf(&b, "[%s](/%s/%s/)\n", e.Name, pageSlug, e.ID)
			for _, theme := range []string{"dark", "light"} {
				fmt.Fprintf(&b, "![%s](%s/%s-%s.webp?theme=%s)\n", e.Alt, pictureURL, e.ID, theme, theme)
			}
		}
		b.WriteString("@end\n")
	}
	return []byte(b.String())
}

func writeIndex(docs string) error {
	path := filepath.Join(docs, pageDir, "index.md")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, indexPage(), 0o644)
}

// Lines in _nav.yaml between which the generator writes the reference's pages.
const (
	navBegin = "# Begin: written by internal/fluidui/cmd/componentref"
	navEnd   = "# End: written by internal/fluidui/cmd/componentref"
)

// navItems are the Components entries of the sidebar, indented to sit under
// the FluidUI Reference group.
func navItems(indent string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s%s\n%s- label: \"Components\"\n%s  link: \"/%s/\"\n", indent, navBegin, indent, indent, pageSlug)
	for _, g := range componentref.Groups() {
		if len(g.Entries) == 0 {
			continue
		}
		fmt.Fprintf(&b, "%s- label: %q\n%s  collapsed: true\n%s  items:\n", indent, g.Name, indent, indent)
		for _, e := range g.Entries {
			fmt.Fprintf(&b, "%s    - label: %q\n%s      link: \"/%s/%s/\"\n", indent, e.Name, indent, pageSlug, e.ID)
		}
	}
	fmt.Fprintf(&b, "%s%s\n", indent, navEnd)
	return b.String()
}

// updateNav replaces the generated part of _nav.yaml.
func updateNav(nav string) (string, error) {
	begin := strings.Index(nav, navBegin)
	end := strings.Index(nav, navEnd)
	if begin < 0 || end < begin {
		return "", fmt.Errorf("_nav.yaml has no %q ... %q block under FluidUI's Reference", navBegin, navEnd)
	}
	lineStart := strings.LastIndex(nav[:begin], "\n") + 1
	indent := nav[lineStart:begin]
	return nav[:lineStart] + navItems(indent) + nav[end+len(navEnd)+1:], nil
}

func writeNav(docs string) error {
	path := filepath.Join(docs, "content", "_nav.yaml")
	nav, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	updated, err := updateNav(string(nav))
	if err != nil {
		return err
	}
	return os.WriteFile(path, []byte(updated), 0o644)
}

// The pictures are shown larger than life, so a component reads at a glance:
// displayScale CSS pixels for each logical pixel. columnWidth is about the
// documentation's text column; a picture wider than it is marked wide, and the
// page's style shrinks it to fit the column, as it does any picture on a phone.
const (
	displayScale = 1.4
	columnWidth  = 680
)

// pictureFigure is the page's picture: the light and dark versions in a figure,
// sized from the picture files.
func pictureFigure(docs string, e componentref.Entry) (string, error) {
	file, err := os.Open(filepath.Join(docs, pictureDir, e.ID+"-light.webp"))
	if err != nil {
		return "", err
	}
	defer file.Close()
	config, err := webp.DecodeConfig(file)
	if err != nil {
		return "", fmt.Errorf("%s: %w", e.ID, err)
	}
	width := int(float64(config.Width) / pictureScale * displayScale)
	height := int(float64(config.Height) / pictureScale * displayScale)
	class := "component-shot"
	if width > columnWidth {
		class += " wide"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "<figure class=%q>\n", class)
	for _, theme := range []string{"dark", "light"} {
		fmt.Fprintf(&b, "<img src=\"%s/%s-%s.webp?theme=%s\" alt=\"%s\" width=\"%d\" height=\"%d\">\n",
			pictureURL, e.ID, theme, theme, html.EscapeString(e.Alt), width, height)
	}
	b.WriteString("</figure>\n")
	return b.String(), nil
}
