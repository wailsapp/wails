package commands

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/viewgen"
)

// wails3 edit data simulate, and wails_data_simulate, say what a write of a data
// object's records would do, without a window and without writing anything: the
// record as it would be stored, with its computed values, what the rules set and
// said, the records they would create, or why it would be refused. It runs on the
// samples, held in memory as Constructor's Preview holds them, through the checks
// and rules the application runs.

// EditDataSimulateOptions are simulate's flags.
type EditDataSimulateOptions struct {
	Write  string `name:"write" description:"The write: create, update, save (update the record with the key, or else create one) or delete" default:"save"`
	Values string `name:"values" description:"The record's fields as a JSON object, by name or ID; an update names the key and only what changes, a delete only the key. - reads it from standard input" default:"{}"`
	Now    string `name:"now" description:"The time the write runs at, as 2027-01-15 or 2027-01-15 09:30: what its defaults, stamps, rules and computed values read as now. The time of day when left out"`
}

// EditDataSimulate prints what a write would do, as JSON.
func EditDataSimulate(options *EditDataSimulateOptions, object string) error {
	return editCodeCommand(func() error {
		values := options.Values
		if values == "-" {
			read, err := readAllStdin()
			if err != nil {
				return err
			}
			values = read
		}
		simulation, err := simulateData(".", object, options.Write, values, options.Now)
		if err != nil {
			return err
		}
		return printJSON(simulation)
	})
}

func readAllStdin() (string, error) {
	var buffer bytes.Buffer
	if _, err := buffer.ReadFrom(os.Stdin); err != nil {
		return "", err
	}
	return buffer.String(), nil
}

// simulateData checks the object is there and asks the application's code what the
// write does, at now, or at the time of day when it is empty.
func simulateData(root, object, write, values, now string) (map[string]any, error) {
	if _, err := viewgen.LoadObject(filepath.Join(root, viewsDirectory), object); err != nil {
		return nil, err
	}
	if !slices.Contains([]string{"create", "update", "save", "delete"}, write) {
		return nil, fmt.Errorf("%q is not a write: create, update, save or delete", write)
	}
	if strings.TrimSpace(values) == "" {
		values = "{}"
	}
	var fields map[string]any
	if err := json.Unmarshal([]byte(values), &fields); err != nil {
		return nil, fmt.Errorf("the values are not a JSON object of fields: %w", err)
	}
	if strings.TrimSpace(now) != "" {
		if _, ok := dataobject.ParseTime(now); !ok {
			return nil, fmt.Errorf("%q is not a time: give a day, 2027-01-15, or a day and a minute, 2027-01-15 09:30", now)
		}
	}
	output, err := dataSimulateTool(root, object, write, values, now)
	if err != nil {
		return nil, err
	}
	var simulation map[string]any
	if err := json.Unmarshal(output, &simulation); err != nil {
		return nil, fmt.Errorf("the simulation said something unexpected: %w: %s", err, bytes.TrimSpace(output))
	}
	return simulation, nil
}

// dataSimulateTool runs viewtool's -simulate in the project, which links the code an
// application runs its rules with, as dataLogicTool runs -data-logic. Tests replace it.
var dataSimulateTool = func(root, object, write, values, now string) ([]byte, error) {
	modules, err := toolModuleFlags(root)
	if err != nil {
		return nil, err
	}
	backend, environment := toolBackend(root)
	args := []string{viewToolMain, "-dir", viewsDirectory, "-simulate", object, "-write", write, "-values", values}
	if now != "" {
		args = append(args, "-now", now)
	}
	command := exec.Command("go", slices.Concat([]string{"run"}, modules, backend, args)...)
	command.Dir = root
	command.Env = slices.Concat(os.Environ(), toolTarget(runtime.GOOS), environment)
	var output, failure bytes.Buffer
	command.Stdout, command.Stderr = &output, &failure
	if err := command.Run(); err != nil {
		var said []string
		for _, line := range strings.Split(failure.String(), "\n") {
			if !toolNoise(line) {
				said = append(said, line)
			}
		}
		if len(said) == 0 {
			return nil, err
		}
		return nil, errors.New(strings.Join(said, "\n"))
	}
	return output.Bytes(), nil
}

type mcpDataSimulateInput struct {
	Path   string         `json:"path,omitempty" jsonschema:"Project directory within the allowed root"`
	Object string         `json:"object" jsonschema:"The data file's name, such as task"`
	Write  string         `json:"write,omitempty" jsonschema:"create, update, save (update the record with the key, or else create one) or delete; save when left out"`
	Values map[string]any `json:"values,omitempty" jsonschema:"The record's fields, by name or ID. An update names the key and only what changes; a delete only the key"`
	Now    string         `json:"now,omitempty" jsonschema:"The time the write runs at, 2027-01-15 or 2027-01-15 09:30, to try it on another day; the time of day when left out"`
}

func (s *mcpServer) addDataSimulateTool(server *mcp.Server, readOnly *mcp.ToolAnnotations) {
	mcp.AddTool(server, &mcp.Tool{Name: "wails_data_simulate", Description: "Say what a write of a data object's records would do, without writing anything: it runs on the samples, in memory as Constructor's Preview holds them, through the field checks and rules the application runs. The answer has the record as it was (before) and as it would be stored (record), computed values included, what the rules set, the rules that ran, the notices they would show, their log lines, the records they would create (created) and any problems, or refused with the field and message when a check or a rule would stop it. now runs it on another day than today, as its defaults, stamps, rules and computed values read the time. Use it to check a rule or a computed value does what was meant before building, and wails_data_preview for the samples themselves.", Annotations: readOnly}, s.dataSimulate)
}

func (s *mcpServer) dataSimulate(_ context.Context, _ *mcp.CallToolRequest, in mcpDataSimulateInput) (*mcp.CallToolResult, map[string]any, error) {
	root, err := s.viewProject(in.Path)
	if err != nil {
		return nil, nil, err
	}
	write := in.Write
	if write == "" {
		write = "save"
	}
	values, err := json.Marshal(in.Values)
	if err != nil {
		return nil, nil, err
	}
	if in.Values == nil {
		values = []byte("{}")
	}
	simulation, err := simulateData(root, in.Object, write, string(values), in.Now)
	if err != nil {
		return nil, nil, err
	}
	return nil, simulation, nil
}
