package commands

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/viewgen"
)

// inProcessSimulate runs -simulate's code in the test, as inProcessDataLogic runs
// -data-logic's, rather than compiling viewtool in the project.
func inProcessSimulate(t *testing.T) {
	t.Helper()
	before := dataSimulateTool
	dataSimulateTool = func(root, object, write, values, now string) ([]byte, error) {
		files, err := filepath.Glob(filepath.Join(root, viewsDirectory, dataobject.Folder, "*"+dataobject.Extension))
		if err != nil {
			return nil, err
		}
		var objects []*dataobject.Object
		for _, file := range files {
			content, err := os.ReadFile(file)
			if err != nil {
				return nil, err
			}
			parsed, err := dataobject.Parse(strings.TrimSuffix(filepath.Base(file), dataobject.Extension), content)
			if err != nil {
				return nil, err
			}
			objects = append(objects, parsed)
		}
		given := map[string]any{}
		if err := json.Unmarshal([]byte(values), &given); err != nil {
			return nil, err
		}
		var at time.Time
		if now != "" {
			at, _ = dataobject.ParseTime(now)
		}
		simulation, err := datalogic.SimulateAt(at, objects, object, write, given)
		if err != nil {
			return nil, err
		}
		return json.Marshal(simulation)
	}
	t.Cleanup(func() { dataSimulateTool = before })
}

// wails_data_simulate says what a write would do on the samples, by the rules the
// application runs, and writes nothing.
func TestAnAgentSimulatesAWrite(t *testing.T) {
	inProcessDataLogic(t)
	inProcessSimulate(t)
	server, root := dataMCPProject(t)
	ctx := context.Background()
	auth := mcpAuthInput{Token: "test"}
	_, err := newObject(root, "shift", []viewgen.FieldSpec{{Name: "Name", Type: "string"}, {Name: "Capacity", Type: "int"}, {Name: "Booked", Type: "int"}, {Name: "Stage", Type: "string"}})
	require.NoError(t, err)
	_, _, err = server.dataSetSamples(ctx, nil, mcpDataSamplesInput{mcpAuthInput: auth, Object: "shift", Samples: []map[string]any{{"name": "Morning", "capacity": float64(4), "booked": float64(1)}}})
	require.NoError(t, err)
	_, _, err = server.dataSetComputed(ctx, nil, mcpDataComputedInput{mcpAuthInput: auth, Object: "shift", Name: "PlacesLeft", Expr: "capacity - booked"})
	require.NoError(t, err)
	_, _, err = server.dataSetRule(ctx, nil, mcpDataRuleInput{mcpAuthInput: auth, Object: "shift", Rule: mcpDataRule{Name: "Full", On: []string{"update"},
		Conditions: []any{map[string]any{"type": "equals", "left": "${event.booked}", "right": "${event.capacity}"}},
		Actions:    []any{map[string]any{"type": "record.set", "params": map[string]any{"field": "stage", "value": "Full"}}}}})
	require.NoError(t, err)
	before := viewFiles(t, root)

	_, sim, err := server.dataSimulate(ctx, nil, mcpDataSimulateInput{Object: "shift", Write: "update", Values: map[string]any{"id": "shift-1", "booked": 4}})
	require.NoError(t, err)
	require.Equal(t, "0", sim["record"].(map[string]any)["placesLeft"], "%v", sim)
	require.Equal(t, "Full", sim["set"].(map[string]any)["stage"])
	require.Equal(t, []any{"shift: Full"}, sim["rules"])
	require.Equal(t, before, viewFiles(t, root), "a simulation writes nothing")

	// now runs the write on another day, which the answer says.
	_, sim, err = server.dataSimulate(ctx, nil, mcpDataSimulateInput{Object: "shift", Write: "create", Values: map[string]any{"name": "Late"}, Now: "2027-01-15 09:30"})
	require.NoError(t, err)
	require.Equal(t, "2027-01-15 09:30", sim["now"], "%v", sim)
	_, _, err = server.dataSimulate(ctx, nil, mcpDataSimulateInput{Object: "shift", Now: "soon"})
	require.ErrorContains(t, err, "is not a time")

	_, _, err = server.dataSimulate(ctx, nil, mcpDataSimulateInput{Object: "shift", Write: "rename"})
	require.ErrorContains(t, err, "not a write")
	_, _, err = server.dataSimulate(ctx, nil, mcpDataSimulateInput{Object: "nothing"})
	require.Error(t, err)
	_, err = simulateData(root, "shift", "create", "[1]", "")
	require.ErrorContains(t, err, "JSON object")
}
