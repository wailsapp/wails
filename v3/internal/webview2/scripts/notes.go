package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"updater/generator/types"
)

// Each SDK release has its own page under release-notes/sdk/, named after
// the version with dots replaced by dashes.
const (
	notesRawURL = "https://raw.githubusercontent.com/MicrosoftDocs/edge-developer/main/microsoft-edge/webview2/release-notes/sdk/%s.md"
	notesWebURL = "https://learn.microsoft.com/microsoft-edge/webview2/release-notes/sdk/%s"
)

// ReleaseNotes is one SDK release as recorded in pkg/edge/version_map.go.
type ReleaseNotes struct {
	SDKVersion     string
	ReleaseNotes   string
	RuntimeVersion string
	Notes          string
}

func (n *ReleaseNotes) Summary() string {
	return fmt.Sprintf("Version: %s\nRuntime Version: %s\nRelease Notes URL: %s\n\nNotes:\n%s\n",
		n.SDKVersion, n.RuntimeVersion, n.ReleaseNotes, n.Notes)
}

func FetchReleaseNotes(version string) (*ReleaseNotes, error) {
	page := strings.ReplaceAll(version, ".", "-")
	data, err := downloadBytes(fmt.Sprintf(notesRawURL, page))
	if err != nil {
		return nil, err
	}
	return parseReleaseNotes(version, fmt.Sprintf(notesWebURL, page), string(data))
}

// The pages say either "requires WebView2 158.0.4370.26 or later" or
// "requires WebView2 [Runtime 154.0.4258.31 (Sep. 28, 2026)](../runtime/154.md) or later".
var runtimeRequirement = regexp.MustCompile(`requires WebView2 (?:\[Runtime )?(\d+\.\d+\.\d+\.\d+)`)

func parseReleaseNotes(version, url, page string) (*ReleaseNotes, error) {
	notes := &ReleaseNotes{SDKVersion: version, ReleaseNotes: url}
	if m := runtimeRequirement.FindStringSubmatch(page); m != nil {
		notes.RuntimeVersion = m[1]
	} else {
		return nil, fmt.Errorf("no minimum runtime version on the %s release notes page", version)
	}
	// Body: after the front matter and title, before "## See also".
	body := page
	if strings.HasPrefix(body, "---") {
		if end := strings.Index(body[3:], "\n---"); end >= 0 {
			body = body[3+end+4:]
		}
	}
	// Drop the page title: the first level-1 heading, on the first line or
	// right after the front matter.
	body = strings.TrimLeft(body, "\n")
	if strings.HasPrefix(body, "# ") {
		if _, rest, ok := strings.Cut(body, "\n"); ok {
			body = rest
		} else {
			body = ""
		}
	}
	if index := strings.Index(body, "## See also"); index >= 0 {
		body = body[:index]
	}
	lines := strings.Split(body, "\n")
	kept := lines[:0]
	for _, line := range lines {
		if strings.HasPrefix(strings.TrimSpace(line), "<!-- ===") {
			continue
		}
		kept = append(kept, line)
	}
	notes.Notes = strings.TrimSpace(strings.Join(kept, "\n"))
	return notes, nil
}

// readVersionMap parses the entries of an existing version_map.go.
func readVersionMap(path string) (map[string]*ReleaseNotes, error) {
	entries := map[string]*ReleaseNotes{}
	source, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return entries, nil
	}
	if err != nil {
		return nil, err
	}
	file, err := parser.ParseFile(token.NewFileSet(), path, source, 0)
	if err != nil {
		return nil, err
	}
	var parseErr error
	ast.Inspect(file, func(n ast.Node) bool {
		kv, ok := n.(*ast.KeyValueExpr)
		if !ok {
			return true
		}
		key, ok := kv.Key.(*ast.BasicLit)
		value, isLit := kv.Value.(*ast.CompositeLit)
		if !ok || !isLit || key.Kind != token.STRING {
			return true
		}
		version, err := strconv.Unquote(key.Value)
		if err != nil {
			parseErr = err
			return false
		}
		entry := &ReleaseNotes{SDKVersion: version}
		for _, element := range value.Elts {
			field, ok := element.(*ast.KeyValueExpr)
			if !ok {
				continue
			}
			name, _ := field.Key.(*ast.Ident)
			lit, _ := field.Value.(*ast.BasicLit)
			if name == nil || lit == nil {
				continue
			}
			text, err := strconv.Unquote(lit.Value)
			if err != nil {
				parseErr = fmt.Errorf("%s.%s: %w", version, name.Name, err)
				return false
			}
			switch name.Name {
			case "SDKVersion":
				entry.SDKVersion = text
			case "ReleaseNotes":
				entry.ReleaseNotes = text
			case "RuntimeVersion":
				entry.RuntimeVersion = text
			case "Notes":
				entry.Notes = text
			}
		}
		entries[version] = entry
		return false
	})
	return entries, parseErr
}

// updateVersionMap adds (or refreshes) one release in version_map.go,
// keeping every entry already recorded there.
func updateVersionMap(path string, notes *ReleaseNotes) error {
	entries, err := readVersionMap(path)
	if err != nil {
		return err
	}
	before := len(entries)
	entries[notes.SDKVersion] = notes
	if len(entries) < before {
		return fmt.Errorf("refusing to shrink the version map from %d entries", before)
	}
	versions := make([]string, 0, len(entries))
	for v := range entries {
		versions = append(versions, v)
	}
	release := func(v string) string { base, _, _ := strings.Cut(v, "-"); return base }
	sort.Slice(versions, func(a, b int) bool {
		c, err := CompareBrowserVersions(release(versions[a]), release(versions[b]))
		if err != nil || c == 0 {
			return versions[a] > versions[b]
		}
		return c == 1
	})

	var b bytes.Buffer
	b.WriteString(types.WelshLine + "\n")
	b.WriteString("// Code generated by v3/internal/webview2/scripts from the WebView2 SDK release notes. DO NOT EDIT.\n\n")
	b.WriteString("//go:build windows\n\n")
	b.WriteString("package edge\n\n")
	b.WriteString("type Version struct {\n\tSDKVersion string\n\tReleaseNotes string\n\tRuntimeVersion string\n\tNotes string\n}\n\n")
	b.WriteString("var versionMapping = map[string]Version{\n")
	for _, v := range versions {
		e := entries[v]
		fmt.Fprintf(&b, "\t%q: {\n", v)
		fmt.Fprintf(&b, "\t\tSDKVersion: %q,\n", e.SDKVersion)
		fmt.Fprintf(&b, "\t\tReleaseNotes: %q,\n", e.ReleaseNotes)
		fmt.Fprintf(&b, "\t\tRuntimeVersion: %q,\n", e.RuntimeVersion)
		fmt.Fprintf(&b, "\t\tNotes: %s,\n", goStringLiteral(e.Notes))
		b.WriteString("\t},\n")
	}
	b.WriteString("}\n")
	formatted, err := format.Source(b.Bytes())
	if err != nil {
		return err
	}
	return writeFileAtomic(path, formatted)
}

// goStringLiteral keeps multi-line notes readable as a raw string when it
// can be one.
func goStringLiteral(s string) string {
	if !strings.Contains(s, "`") && !strings.Contains(s, "\r") {
		return "`" + s + "`"
	}
	return strconv.Quote(s)
}
