package commands

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/internal/features"
)

// productsView names a product's fields and its computed value in a table, a stat and
// a data-source.
const productsView = `{"version": 1, "windows": [{"id": "main", "width": 400, "height": 300, "root": {"id": "root", "type": "page", "children": [
	{"id": "data", "type": "data-source", "props": {"object": "product", "name": "products", "where": "qty > 0"}},
	{"id": "table", "type": "table", "props": {"columns": ["Qty", "Value"], "sortBy": "value", "highlight": [{"where": "qty < 2", "tone": "warning"}]},
	 "bindings": {"rows": {"source": "products.rows", "mode": "oneWay"}}},
	{"id": "stat", "type": "stat", "props": {"aggregate": "sum", "expression": "qty * price"},
	 "bindings": {"rows": {"source": "products.rows", "mode": "oneWay"}}}
]}}]}`

// An agent's renames follow into every place a view names the field or the computed
// value, and its removals say where they are still used, as the Data tab's do.
func TestAnAgentsRenamesReachEveryPlaceAViewNamesThem(t *testing.T) {
	t.Setenv(features.FluidUIEnv, "1")
	inProcessDataLogic(t)
	server, root := dataMCPProject(t)
	ctx := context.Background()
	auth := mcpAuthInput{Token: "test"}
	_, _, err := server.dataNew(ctx, nil, mcpDataNewInput{mcpAuthInput: auth, Object: "product", Fields: "qty:float64,price:float64"})
	require.NoError(t, err)
	_, _, err = server.dataSetComputed(ctx, nil, mcpDataComputedInput{mcpAuthInput: auth, Object: "product", Name: "Value", Expr: "qty * price"})
	require.NoError(t, err)
	view := filepath.Join(root, viewsDirectory, "products.view.json")
	require.NoError(t, os.WriteFile(view, []byte(productsView), 0o644))
	read := func() string {
		data, err := os.ReadFile(view)
		require.NoError(t, err)
		return string(data)
	}

	_, _, err = server.dataRenameField(ctx, nil, mcpDataRenameFieldInput{mcpAuthInput: auth, Object: "product", Field: "qty", Name: "Stock"})
	require.NoError(t, err)
	for _, want := range []string{`"where": "stock > 0"`, `"columns": ["Stock", "Value"]`, `"where": "stock < 2"`, `"expression": "stock * price"`} {
		require.Contains(t, read(), want)
	}
	_, _, err = server.dataRenameComputed(ctx, nil, mcpDataRenameComputedInput{mcpAuthInput: auth, Object: "product", Computed: "Value", Name: "Worth"})
	require.NoError(t, err)
	require.Contains(t, read(), `"columns": ["Stock", "Worth"], "sortBy": "worth"`)

	before := read()
	_, _, err = server.dataRemoveComputed(ctx, nil, mcpDataRemoveComputedInput{mcpAuthInput: auth, Object: "product", Name: "Worth"})
	require.ErrorContains(t, err, "products.view.json (table, columns)")
	require.ErrorContains(t, err, "products.view.json (table, sortBy)")
	_, _, err = server.dataRemoveField(ctx, nil, mcpDataRemoveFieldInput{mcpAuthInput: auth, Object: "product", Field: "price"})
	require.ErrorContains(t, err, "a computed value, a rule or a schedule uses Price")
	require.Equal(t, before, read(), "a refused removal changed the view")
	_, done, err := server.dataRemoveComputed(ctx, nil, mcpDataRemoveComputedInput{mcpAuthInput: auth, Object: "product", Name: "Worth", Force: true})
	require.NoError(t, err, "a forced removal goes")
	require.Contains(t, done["problems"], "products.view.json (table, columns) still names Worth, which has gone, so it shows nothing there")
	require.Equal(t, before, read(), "a removal changed the view")
}

// rename-computed is a command, as rename-field is, and what it refuses is not written.
func TestRenameComputedIsACommand(t *testing.T) {
	t.Setenv(features.FluidUIEnv, "1")
	inProcessDataLogic(t)
	_, root := dataMCPProject(t)
	t.Chdir(root)
	require.NoError(t, EditDataNew(&EditDataNewOptions{Fields: "qty:float64"}, "product"))
	require.NoError(t, EditDataComputed(&EditDataComputedOptions{}, "product", "Double", "qty * 2"))
	written := viewFiles(t, ".")
	require.Error(t, EditDataRenameComputed("product", "Double", "Qty"), "a name a field has")
	require.Error(t, EditDataRenameComputed("product", "Triple", "Twice"), "a value there is not")
	require.Equal(t, written, viewFiles(t, "."))
	require.NoError(t, EditDataRenameComputed("product", "Double", "Twice"))
	data, err := os.ReadFile(filepath.Join(viewsDirectory, "data", "product.data.json"))
	require.NoError(t, err)
	require.True(t, strings.Contains(string(data), `"name": "Twice"`) && strings.Contains(string(data), `"id": "double"`), string(data))
}
