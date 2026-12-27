package commands

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/flags"
	"github.com/wailsapp/wails/v3/internal/viewgen"
)

// An agent makes a field reference another object's records, and says which of that
// object's fields shows for one, through wails_data_set_field or set-field. Both
// write the same file, through viewgen.ApplyFieldSettings: the field takes the type of
// the object's key and the display is kept by ID. A target with no data file is refused
// with the objects there are, and so is a display the target has no field for.
func TestAnAgentMakesAFieldAReference(t *testing.T) {
	server, agent := dataMCPProject(t)
	_, cli := dataMCPProject(t)
	ctx := context.Background()
	auth := mcpAuthInput{Token: "test"}
	working, err := os.Getwd()
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.Chdir(working) })
	for _, root := range []string{agent, cli} {
		require.NoError(t, os.Chdir(root))
		require.NoError(t, EditDataNew(&EditDataNewOptions{Fields: "name!,town"}, "customer"))
		require.NoError(t, EditDataNew(&EditDataNewOptions{Fields: "buyer:int,total:float64"}, "order"))
		require.NoError(t, os.Chdir(working))
	}
	text := func(s string) *string { return &s }

	_, made, err := server.dataSetField(ctx, nil, mcpDataSetFieldInput{mcpAuthInput: auth, Object: "order", Field: "buyer", References: text("customer"), Display: text("Name")})
	require.NoError(t, err)
	require.Equal(t, "order", made["object"])
	require.NoError(t, os.Chdir(cli))
	// customer.data.json, as wails_data_suggest's holds names it, is customer.
	err = EditDataSetField(&EditDataSetFieldOptions{References: "customer.data.json", Display: "Name"}, "order", "buyer")
	require.NoError(t, os.Chdir(working))
	require.NoError(t, err)
	require.Equal(t, viewFiles(t, cli), viewFiles(t, agent), "the tool and the CLI wrote different files")

	order, err := viewgen.LoadObject(filepath.Join(agent, viewsDirectory), "order")
	require.NoError(t, err)
	buyer, _ := order.Field("buyer")
	require.Equal(t, "customer", buyer.References)
	require.Equal(t, "name", buyer.Display, "the display is kept by its ID")
	require.Equal(t, "string", buyer.Type, "a reference holds the key of the record, and customer's key is a string")
	objects, err := viewgen.Objects(filepath.Join(agent, viewsDirectory))
	require.NoError(t, err)
	require.NoError(t, dataobject.Check(objects), "the project holds together, as wails3 edit check reads it")

	_, err = setField(agent, "order", "total", viewgen.FieldSettings{References: text("supplier")})
	require.ErrorContains(t, err, "references supplier, and there is no supplier.data.json. The objects are customer, order")
	_, err = setField(agent, "order", "buyer", viewgen.FieldSettings{Display: text("phone"), References: text("customer")})
	require.ErrorContains(t, err, "Customer has no field phone to show for its records: it has Name, Town")
	_, err = setField(agent, "order", "total", viewgen.FieldSettings{Display: text("name")})
	require.Error(t, err, "a display needs a reference")

	_, _, err = server.dataSetField(ctx, nil, mcpDataSetFieldInput{mcpAuthInput: auth, Object: "order", Field: "buyer", References: text("")})
	require.NoError(t, err)
	require.NoError(t, os.Chdir(cli))
	err = EditDataSetField(&EditDataSetFieldOptions{Clear: "references"}, "order", "buyer")
	require.NoError(t, os.Chdir(working))
	require.NoError(t, err)
	require.Equal(t, viewFiles(t, cli), viewFiles(t, agent), "taking the reference away, the tool and the CLI wrote different files")
	order, err = viewgen.LoadObject(filepath.Join(agent, viewsDirectory), "order")
	require.NoError(t, err)
	buyer, _ = order.Field("buyer")
	require.Empty(t, buyer.References)
	require.Empty(t, buyer.Display, "the display goes with the reference")
}

// wails3 edit check, run in a project as a person runs it, accepts a reference that
// set-field wrote.
func TestEditCheckAcceptsAReferenceSetField(t *testing.T) {
	if testing.Short() {
		t.Skip("compiles the toolkit")
	}
	goenv, err := exec.Command("go", "env", "GOENV").Output()
	require.NoError(t, err)
	t.Setenv("GOENV", strings.TrimSpace(string(goenv)))
	cleanGit(t)
	root := initNative(t, t.TempDir(), func(options *flags.Init) {
		options.TemplateName, options.SkipGoModTidy, options.NoGit = "fluid-views", false, true
	})
	require.NoError(t, os.Chdir(root))
	require.NoError(t, EditDataNew(&EditDataNewOptions{Fields: "name!"}, "customer"))
	require.NoError(t, EditDataNew(&EditDataNewOptions{Fields: "buyer,total:float64"}, "order"))
	require.NoError(t, EditDataSetField(&EditDataSetFieldOptions{References: "customer", Display: "name"}, "order", "buyer"))
	require.NoError(t, EditCheck(&EditCheckOptions{}))
	require.Error(t, EditDataSetField(&EditDataSetFieldOptions{References: "supplier"}, "order", "total"))

	// The check reads references: one written by hand to an object there is none of
	// is refused.
	file := filepath.Join(viewsDirectory, dataobject.Folder, "order"+dataobject.Extension)
	content, err := os.ReadFile(file)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(file, []byte(strings.Replace(string(content), `"references": "customer"`, `"references": "supplier"`, 1)), 0o644))
	require.Error(t, EditCheck(&EditCheckOptions{}))
}
