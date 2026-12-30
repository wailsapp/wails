// Package modulename decides what a project's Go module may be called. wails3
// init and Constructor's New Project dialog both ask it, so a name the dialog
// accepts is one the command can make. It imports nothing outside the standard
// library, because pkg/fluidui links the dialog's package into applications.
package modulename

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Normalize lowercases name and turns everything but letters and digits into
// single dashes. The result can be empty.
func Normalize(name string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(name) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			b.WriteRune(r)
			dash = false
		} else if !dash {
			b.WriteRune('-')
			dash = true
		}
	}
	return strings.Trim(b.String(), "-")
}

// FromName is the module a project called name gets when nobody chooses one.
func FromName(name string) string {
	if module := Normalize(name); module != "" {
		return module
	}
	return "app"
}

// goOwned names what a go.mod refuses outright, or what the go command reads as
// something other than a module. Each was found by building a project with it.
var goOwned = []string{"go", "toolchain", "std", "cmd", "all", "tool", "work", "vendor", "C"}

// standardPackages lists the standard library's one-word import paths. A module
// with one of these names collides with the real package as soon as anything
// imports it, and everything imports most of them. A test holds this to go list.
var standardPackages = []string{
	"bufio", "bytes", "cmp", "context", "crypto", "embed", "encoding", "errors", "expvar", "flag", "fmt", "hash", "html",
	"image", "io", "iter", "log", "maps", "math", "mime", "net", "os", "path", "plugin", "reflect", "regexp", "runtime",
	"slices", "sort", "strconv", "strings", "structs", "sync", "syscall", "testing", "time", "unicode", "unique", "unsafe", "uuid", "weak",
}

var (
	pathElement   = regexp.MustCompile(`^[A-Za-z0-9._~-]+$`)
	windowsDevice = regexp.MustCompile(`(?i)^(con|prn|aux|nul|com[1-9]|lpt[1-9])$`)
	shortFileName = regexp.MustCompile(`~[0-9]+$`)
)

// Check reports what stops path working as a module, in words that suit a person
// who only typed a project name.
func Check(path string) error {
	if path == "" {
		return fmt.Errorf("a module path cannot be empty")
	}
	if slices.Contains(goOwned, path) {
		return fmt.Errorf("Go keeps the name %q for itself, so a project cannot use it. Try %q", path, path+"-app")
	}
	if slices.Contains(standardPackages, path) {
		return fmt.Errorf("%q is a package in Go's standard library, so a project cannot use it. Try %q", path, path+"-app")
	}
	if strings.HasPrefix(path, "-") {
		return fmt.Errorf("%q cannot start with a dash", path)
	}
	for _, element := range strings.Split(path, "/") {
		stem, _, _ := strings.Cut(element, ".")
		switch {
		case !pathElement.MatchString(element):
			return fmt.Errorf("%q can only use letters, digits and the marks - . _ ~ between slashes", path)
		case strings.HasSuffix(element, "."):
			return fmt.Errorf("%q cannot have a part that ends in a dot", path)
		case windowsDevice.MatchString(stem):
			return fmt.Errorf("Windows keeps the name %q for a device, so a project cannot use it. Try %q", element, element+"-app")
		case shortFileName.MatchString(stem):
			return fmt.Errorf("%q looks like a Windows short file name, which Go does not allow", element)
		}
	}
	return nil
}
