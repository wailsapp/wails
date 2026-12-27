package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const dataLogicProduct = `{
  "version": 1,
  "name": "Product",
  "table": "product",
  "fields": [
    {"id": "id", "name": "ID", "type": "string", "key": true},
    {"id": "name", "name": "Name", "type": "string"},
    {"id": "qty", "name": "Qty", "type": "float64"},
    {"id": "price", "name": "Price", "type": "float64"}
  ],
  "computed": [{"id": "value", "name": "Value", "expr": "round(qty * price, 2)"}],
  "samples": [{"name": "Cable", "qty": 12, "price": 4.5}]
}`

// -data-logic works an object's computed values out over its samples, from its data
// file or from standard input, as the canvas does.
func TestDataLogicWorksOutComputedValuesOverTheSamples(t *testing.T) {
	folder := t.TempDir()
	if err := os.MkdirAll(filepath.Join(folder, "data"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, "data", "product.data.json"), []byte(dataLogicProduct), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, fromInput := range []bool{false, true} {
		var out bytes.Buffer
		if err := runDataLogic(folder, "product", fromInput, strings.NewReader(dataLogicProduct), &out); err != nil {
			t.Fatal(err)
		}
		var result dataLogicResult
		if err := json.Unmarshal(out.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		if len(result.Computed) != 1 || result.Computed[0] != "value" {
			t.Fatalf("computed = %v", result.Computed)
		}
		if len(result.Samples) != 1 || result.Samples[0]["value"] != "54" || result.Samples[0]["name"] != "Cable" {
			t.Fatalf("samples = %v", result.Samples)
		}
	}
}

// An expression that names no field is refused with the reason the application gives.
func TestDataLogicRefusesAnExpressionTheApplicationCannotRun(t *testing.T) {
	broken := strings.Replace(dataLogicProduct, "round(qty * price, 2)", "round(qty * cost, 2)", 1)
	var out bytes.Buffer
	err := runDataLogic(t.TempDir(), "product", true, strings.NewReader(broken), &out)
	if err == nil || !strings.Contains(err.Error(), "computed Value") || !strings.Contains(err.Error(), "qty, price") {
		t.Fatalf("err = %v", err)
	}
	if out.Len() != 0 {
		t.Fatalf("a refusal printed a result: %s", out.String())
	}
}

// A computed value that reads another object, a total of the records that refer to
// this one or a lookup through a reference, is checked with the project's other data
// files, as the app and wails3 edit check compile it, and worked out over their
// samples. Checked alone, as it was, every lookup and total was refused, so an agent
// could not add one through wails3 edit data computed.
func TestDataLogicReadsTheProjectsOtherObjects(t *testing.T) {
	folder := t.TempDir()
	write := func(name, content string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Join(folder, "data"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(folder, "data", name+".data.json"), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	shop := `{"version": 1, "name": "Shop", "table": "shops", "fields": [
	  {"id": "id", "name": "ID", "type": "int", "key": true},
	  {"id": "name", "name": "Name", "type": "string"}],
	  "computed": [{"id": "bought", "name": "Bought", "expr": "count(purchases)"}, {"id": "spent", "name": "Spent", "expr": "sum(purchases.amount)"}],
	  "samples": [{"id": 1, "name": "Corner"}]}`
	purchase := `{"version": 1, "name": "Purchase", "table": "purchases", "fields": [
	  {"id": "id", "name": "ID", "type": "int", "key": true},
	  {"id": "shop", "name": "Shop", "type": "int", "references": "shop", "display": "name"},
	  {"id": "amount", "name": "Amount", "type": "float64"}],
	  "computed": [{"id": "where", "name": "Where", "expr": "shop.name"}],
	  "samples": [{"id": 1, "shop": 1, "amount": 2.5}, {"id": 2, "shop": 1, "amount": 4}]}`
	write("shop", shop)
	write("purchase", purchase)
	var out bytes.Buffer
	if err := runDataLogic(folder, "shop", true, strings.NewReader(shop), &out); err != nil {
		t.Fatalf("a total of another object's records is refused: %v", err)
	}
	var result dataLogicResult
	if err := json.Unmarshal(out.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if len(result.Samples) != 1 || result.Samples[0]["bought"] != "2" || result.Samples[0]["spent"] != "6.5" {
		t.Fatalf("the totals over the samples are %v", result.Samples)
	}
	out.Reset()
	if err := runDataLogic(folder, "purchase", false, nil, &out); err != nil {
		t.Fatalf("a lookup through a reference is refused: %v", err)
	}
	misspelt := strings.Replace(shop, "count(purchases)", "count(purchses)", 1)
	if err := runDataLogic(folder, "shop", true, strings.NewReader(misspelt), &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "purchses") {
		t.Fatalf("a total of nothing says %v", err)
	}
}

// A change tried from standard input is refused when it breaks another object's rule
// or computed value that reads it through a reference, as taking away the field an
// order's rule reads of its customer does. What another object had wrong already is
// not the change's to answer for.
func TestDataLogicRefusesAChangeThatBreaksAnotherObject(t *testing.T) {
	folder := t.TempDir()
	if err := os.MkdirAll(filepath.Join(folder, "data"), 0o755); err != nil {
		t.Fatal(err)
	}
	customer := `{"version": 1, "name": "Customer", "table": "customers", "fields": [
	  {"id": "id", "name": "ID", "type": "string", "key": true}, {"id": "name", "name": "Name", "type": "string"},
	  {"id": "tier", "name": "Tier", "type": "string"}, {"id": "note", "name": "Note", "type": "string"}]}`
	order := `{"version": 1, "name": "Order", "table": "orders", "fields": [
	  {"id": "id", "name": "ID", "type": "int", "key": true},
	  {"id": "customer", "name": "Customer", "type": "string", "references": "customer", "display": "name"}],
	  "rules": [{"id": "gold", "name": "A gold customer's order", "on": ["create"],
	    "conditions": [{"type": "equals", "left": "${event.customer.tier}", "right": "Gold"}],
	    "actions": [{"type": "notification.send", "params": {"title": "A gold order"}}]}]}`
	for name, content := range map[string]string{"customer": customer, "order": order} {
		if err := os.WriteFile(filepath.Join(folder, "data", name+".data.json"), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	withoutTier := strings.Replace(customer, `{"id": "tier", "name": "Tier", "type": "string"}, `, "", 1)
	err := runDataLogic(folder, "customer", true, strings.NewReader(withoutTier), &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "order.data.json: rule gold") || !strings.Contains(err.Error(), "${event.customer.tier} reads nothing") {
		t.Fatalf("taking away the tier an order's rule reads says %v", err)
	}
	withoutNote := strings.Replace(customer, `, {"id": "note", "name": "Note", "type": "string"}`, "", 1)
	if err := runDataLogic(folder, "customer", true, strings.NewReader(withoutNote), &bytes.Buffer{}); err != nil {
		t.Fatalf("taking away a field nothing reads is refused: %v", err)
	}
	broken := strings.Replace(order, "${event.customer.tier}", "${event.customer.grade}", 1)
	if err := os.WriteFile(filepath.Join(folder, "data", "order.data.json"), []byte(broken), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := runDataLogic(folder, "customer", true, strings.NewReader(withoutTier), &bytes.Buffer{}); err != nil {
		t.Fatalf("an order's rule broken already is laid on the customer's change: %v", err)
	}
}
