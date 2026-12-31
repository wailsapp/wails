package main

import (
	"io"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/leaanthony/clir"
)

// Each data command's usage line, which its --help prints and an agent reads to call
// it, names every flag the command takes.
func TestEachDataCommandsUsageNamesEveryFlag(t *testing.T) {
	app := clir.NewCli("wails3", "", "v3")
	addEditDataCommands(app.NewSubCommand("edit", ""))
	names := commandsIn(helpOf(t, app, "edit", "data"))
	if len(names) < 20 {
		t.Fatalf("wails3 edit data lists %d commands: %v", len(names), names)
	}
	flag := regexp.MustCompile(`(?m)^  -([a-z][a-z0-9-]*)`)
	for _, name := range names {
		help := helpOf(t, app, "edit", "data", name)
		// The usage line ends the command's description, on its title line.
		_, description, _ := strings.Cut(help, "wails3 edit data "+name+" - ")
		description, _, _ = strings.Cut(description, "\n")
		at := strings.LastIndex(description, "wails3 edit data "+name)
		if at < 0 {
			t.Errorf("%s's help has no usage line:\n%s", name, help)
			continue
		}
		usage := description[at:]
		// Run with no arguments, a command refuses with its usage, which must name
		// them all too. Every command but list takes at least one argument.
		var refusal string
		if name != "list" {
			fresh := clir.NewCli("wails3", "", "v3")
			addEditDataCommands(fresh.NewSubCommand("edit", ""))
			err := fresh.Run("edit", "data", name)
			if err == nil || !strings.HasPrefix(err.Error(), "usage: wails3 edit data "+name) {
				t.Errorf("%s with no arguments gave %v, not its usage", name, err)
			} else {
				refusal = err.Error()
			}
		}
		for _, found := range flag.FindAllStringSubmatch(help, -1) {
			if found[1] == "help" {
				continue
			}
			named := regexp.MustCompile(`--` + regexp.QuoteMeta(found[1]) + `(?:[^a-z0-9-]|$)`)
			if !named.MatchString(usage) {
				t.Errorf("%s takes --%s, which its usage line leaves out: %s", name, found[1], usage)
			}
			if refusal != "" && !named.MatchString(refusal) {
				t.Errorf("%s takes --%s, which its usage error leaves out: %s", name, found[1], refusal)
			}
		}
	}
}

// helpOf is what the command at path prints for --help.
func helpOf(t *testing.T, app *clir.Cli, path ...string) string {
	t.Helper()
	read, write, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = write
	done := make(chan string)
	go func() {
		printed, _ := io.ReadAll(read)
		done <- string(printed)
	}()
	_ = app.Run(append(path, "-help")...)
	os.Stdout = stdout
	write.Close()
	return <-done
}

// commandsIn are the commands a help lists under Available commands.
func commandsIn(help string) []string {
	_, list, found := strings.Cut(help, "Available commands:")
	if !found {
		return nil
	}
	var names []string
	for _, line := range strings.Split(list, "\n") {
		if !strings.HasPrefix(line, "   ") {
			if len(names) > 0 && strings.TrimSpace(line) == "" {
				break
			}
			continue
		}
		if fields := strings.Fields(line); len(fields) > 0 {
			names = append(names, fields[0])
		}
	}
	return names
}
