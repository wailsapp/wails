package commands

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/features"
	"github.com/wailsapp/wails/v3/internal/viewgen"
)

// An agent, the CLI and a direct change make a field money the same way, and its
// currency is chosen once: a price that becomes money takes the euros the project's
// other money is in, a currency given is written as its code, and a field that stops
// being money loses it. A time of day is a type a field takes too.
func TestSetFieldMakesMoneyInTheProjectsCurrency(t *testing.T) {
	t.Setenv(features.FluidUIEnv, "1")
	inProcessDataLogic(t)
	server, agent := dataMCPProject(t)
	_, direct := dataMCPProject(t)
	_, cli := dataMCPProject(t)
	ctx := context.Background()
	auth := mcpAuthInput{Token: "test"}
	for _, root := range []string{agent, direct, cli} {
		_, err := newObject(root, "fee", []viewgen.FieldSpec{{Name: "Amount", Type: "float64"}})
		require.NoError(t, err)
		_, err = viewgen.UpdateObject(filepath.Join(root, viewsDirectory), "fee", func(o *dataobject.Object) error {
			amount, _ := o.Field("amount")
			amount.Type, amount.Currency = dataobject.TypeMoney, "EUR"
			return nil
		})
		require.NoError(t, err)
		_, err = newObject(root, "product", []viewgen.FieldSpec{{Name: "Price", Type: "float64"}, {Name: "Cost", Type: "float64"}, {Name: "Opens", Type: "string"}})
		require.NoError(t, err)
	}
	money, clock, number := dataobject.TypeMoney, dataobject.TypeTimeOfDay, "float64"
	_, _, err := server.dataSetField(ctx, nil, mcpDataSetFieldInput{mcpAuthInput: auth, Object: "product", Field: "price", Type: &money})
	require.NoError(t, err)
	_, _, err = server.dataSetField(ctx, nil, mcpDataSetFieldInput{mcpAuthInput: auth, Object: "product", Field: "cost", Type: &money, Currency: strPtr("usd")})
	require.NoError(t, err)
	_, _, err = server.dataSetField(ctx, nil, mcpDataSetFieldInput{mcpAuthInput: auth, Object: "product", Field: "cost", Type: &number})
	require.NoError(t, err)
	_, _, err = server.dataSetField(ctx, nil, mcpDataSetFieldInput{mcpAuthInput: auth, Object: "product", Field: "opens", Type: &clock})
	require.NoError(t, err)
	_, _, err = server.dataSetField(ctx, nil, mcpDataSetFieldInput{mcpAuthInput: auth, Object: "product", Field: "price", Currency: strPtr("GPB")})
	require.ErrorContains(t, err, "did you mean GBP?")

	_, err = viewgen.UpdateObject(filepath.Join(direct, viewsDirectory), "product", func(o *dataobject.Object) error {
		price, _ := o.Field("price")
		price.Type, price.Currency = dataobject.TypeMoney, "EUR"
		opens, _ := o.Field("opens")
		opens.Type = dataobject.TypeTimeOfDay
		return nil
	})
	require.NoError(t, err)

	working, err := os.Getwd()
	require.NoError(t, err)
	require.NoError(t, os.Chdir(cli))
	defer func() { require.NoError(t, os.Chdir(working)) }()
	require.NoError(t, EditDataSetField(&EditDataSetFieldOptions{Type: "money"}, "product", "price"))
	require.NoError(t, EditDataSetField(&EditDataSetFieldOptions{Type: "money", Currency: "USD"}, "product", "cost"))
	require.NoError(t, EditDataSetField(&EditDataSetFieldOptions{Type: "float64"}, "product", "cost"))
	require.NoError(t, EditDataSetField(&EditDataSetFieldOptions{Type: "timeOfDay"}, "product", "opens"))
	require.NoError(t, os.Chdir(working))

	written := viewFiles(t, agent)
	require.Equal(t, viewFiles(t, direct), written, "the tool and a direct change wrote different files")
	require.Equal(t, viewFiles(t, cli), written, "the CLI and a direct change wrote different files")
	require.Contains(t, written["data/product.data.json"], `"currency": "EUR"`)
	require.NotContains(t, written["data/product.data.json"], "USD")
}
