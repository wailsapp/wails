package importer_test

import (
	"database/sql"
	"encoding/json"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
	"testing/fstest"

	"github.com/wailsapp/wails/v3/internal/fluidui/constructor/importer"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/data"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view/datasource"
)

// bookingTables are customers, seeded, and their bookings: a deposit in euros, the time
// of day the booking starts and the customer it is for.
const bookingTables = `"database": {"seedSampleRows": true, "tables": [
	{"id": "customers", "columns": [{"name": "name", "type": "text", "required": true}],
	 "sampleRows": [{"name": "Ada Lovelace"}, {"name": "Grace Hopper"}]},
	{"id": "bookings", "columns": [
		{"name": "customer", "type": "reference", "references": "customers", "display": "name", "required": true},
		{"name": "deposit", "type": "real", "format": "money"}, {"name": "starts", "type": "time"}]}]}`

// A Database form of money, a time of day and a reference edits each with the control a
// made view's form has: the amount typed with its currency's placeholder, the time typed
// HH:MM in a date field's time mode, and the customer chosen from a select of the
// customers there are. A person fills it in and saves, in process, through the
// data-source on a database, and the database holds the record: the amount in euros,
// the time as 09:30 and the customer's key.
func TestAnImportedFormSavesMoneyATimeAndAReference(t *testing.T) {
	result, err := importer.Convert(project(`{"id": "book", "type": "database-form", "props": {"source": "bookings", "submitLabel": "Book",
		"fields": [{"column": "customer"}, {"column": "deposit"}, {"column": "starts"}]}}`, bookingTables, `"config": {"currency": "EUR"}`),
		nil, importer.Options{Name: "Starter", Data: importer.NewObjects()})
	if err != nil {
		t.Fatal(err)
	}
	for id, want := range map[string]string{
		"book-customer": `{"id":"book-customer","type":"select","props":{"label":"Customer","placeholder":"Choose customer"},` +
			`"bindings":{"items":{"source":"bookings.options.customer","mode":"oneWay"},"value":{"source":"bookings.current.customer","mode":"twoWay"}}}`,
		"book-deposit": `{"id":"book-deposit","type":"input","props":{"label":"Deposit","placeholder":"€0.00"},` +
			`"bindings":{"value":{"source":"bookings.current.deposit","mode":"twoWay"}}}`,
		"book-starts": `{"id":"book-starts","type":"date","props":{"label":"Starts","mode":"time"},` +
			`"bindings":{"value":{"source":"bookings.current.starts","mode":"twoWay"}}}`,
	} {
		encoded, _ := json.Marshal(node(t, result, "main.view.json", id))
		if string(encoded) != want {
			t.Errorf("%s is\n%s\nwant\n%s", id, encoded, want)
		}
	}
	path := filepath.Join(t.TempDir(), "app.db")
	db, err := data.OpenFile(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	b := view.NewBindings()
	datasource.Open(b, "imported", db)
	page, err := view.LoadView(viewFiles(result), result.Main(), b)
	if err != nil {
		t.Fatal(err)
	}
	w := showImported(t, page)
	pool, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	w.until("the customers to choose from", func() bool { return len(w.options("book-customer")) == 2 })
	w.choose("book-customer", "Grace Hopper")
	w.typeInto("book-deposit", "€12.50")
	w.typeInto("book-starts", "9:30")
	w.press("book-submit")
	stored := func() (customer int, deposit float64, starts string, err error) {
		err = pool.QueryRow(`SELECT customer, deposit, starts FROM bookings`).Scan(&customer, &deposit, &starts)
		return
	}
	w.until("the booking in the database", func() bool { _, _, _, err := stored(); return err == nil })
	customer, deposit, starts, err := stored()
	if err != nil || customer != 2 || deposit != 12.5 || starts != "09:30" {
		t.Fatalf("the database holds customer %d, deposit %v, starts %q (%v); want customer 2, 12.5 and 09:30", customer, deposit, starts, err)
	}
}

// A booking must be for a customer. Sent with none chosen, the form's select still
// says Choose customer, nothing is written, and the save's refusal shows under the
// select, as a field's does. Choosing one and sending it again saves it.
func TestAnImportedFormRefusesABookingWithNoCustomer(t *testing.T) {
	result, err := importer.Convert(project(`{"id": "book", "type": "database-form", "props": {"source": "bookings", "submitLabel": "Book",
		"fields": [{"column": "customer"}, {"column": "deposit"}]}}`, bookingTables, `"config": {"currency": "EUR"}`),
		nil, importer.Options{Name: "Starter", Data: importer.NewObjects()})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "app.db")
	db, err := data.OpenFile(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	b := view.NewBindings()
	datasource.Open(b, "imported", db)
	page, err := view.LoadView(viewFiles(result), result.Main(), b)
	if err != nil {
		t.Fatal(err)
	}
	w := showImported(t, page)
	pool, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	count := func() int {
		var n int
		if pool.QueryRow(`SELECT count(*) FROM bookings`).Scan(&n) != nil {
			return -1
		}
		return n
	}
	w.until("the customers to choose from", func() bool { return len(w.options("book-customer")) == 2 })
	// What the select shows: the option it holds, or its placeholder when it holds none.
	shown := func() string {
		control, _ := w.host.Lookup(viewdoc.WidgetID("book-customer") + "::control")
		for _, option := range control.Options {
			if option.Value == control.Choice {
				return option.Label
			}
		}
		return control.Placeholder
	}
	if got := shown(); got != "Choose customer" {
		t.Fatalf("a new booking's customer shows %q, want Choose customer", got)
	}
	w.typeInto("book-deposit", "€12.50")
	w.press("book-submit")
	message := func() string {
		line, _ := w.host.Lookup(viewdoc.WidgetID("book-customer") + "::error")
		if line == nil || line.Hidden {
			return ""
		}
		return line.Text
	}
	w.until("the refusal by the customer", func() bool { return message() == "Customer is required" })
	if n := count(); n != 0 {
		t.Fatalf("a booking with no customer was written: %d bookings", n)
	}
	if got := shown(); got != "Choose customer" {
		t.Fatalf("after the refusal the customer shows %q, want Choose customer", got)
	}
	w.choose("book-customer", "Ada Lovelace")
	if got := message(); got != "" {
		t.Fatalf("choosing a customer left %q under it", got)
	}
	w.press("book-submit")
	w.until("the booking in the database", func() bool { return count() == 1 })
}

// options are what a select offers, by their labels.
func (w *importedWindow) options(id string) []string {
	control, found := w.host.Lookup(viewdoc.WidgetID(id) + "::control")
	if !found {
		return nil
	}
	var labels []string
	for _, option := range control.Options {
		labels = append(labels, option.Label)
	}
	return labels
}

// choose picks a select's option by its label, as a person does with the keyboard:
// it opens the list, goes to the first option and down to the one labelled, and
// presses Enter.
func (w *importedWindow) choose(id, label string) {
	w.t.Helper()
	control, found := w.host.Lookup(viewdoc.WidgetID(id) + "::control")
	if !found {
		w.t.Fatalf("no select %s", id)
	}
	at := slices.IndexFunc(control.Options, func(option fluidui.SelectOption) bool { return option.Label == label })
	if at < 0 {
		w.t.Fatalf("%s offers no %s: %v", id, label, w.options(id))
	}
	w.press(id)
	if !w.host.SelectOpen(control.ID) {
		w.t.Fatalf("pressing %s did not open it", id)
	}
	w.host.KeyDown(fluidui.KeyHome, false)
	for range at {
		w.host.KeyDown(fluidui.KeyDown, false)
	}
	w.host.KeyDown(fluidui.KeyEnter, false)
	w.settle()
	if value, _ := w.host.SelectValue(control.ID); value != control.Options[at].Value {
		w.t.Fatalf("%s chose %q, want %s's %q", id, value, label, control.Options[at].Value)
	}
}

// A Database form's Pick many picks the records a link table links its record to, with
// the toggle-group of many a made view's form has: saving a recipe that picks milk
// keeps one recipe ingredient for it, with the quantity's default.
func TestAnImportedPickManySavesTheLinksItPicks(t *testing.T) {
	result, err := importer.Convert(corpus(t)["dogfood10-meals"], nil, importer.Options{Name: "Starter", Data: importer.NewObjects()})
	if err != nil {
		t.Fatal(err)
	}
	files := viewFiles(result)
	main := result.Main()
	files[main] = &fstest.MapFile{Data: hoisted(t, files[main].Data, "database-form_3")}
	path := filepath.Join(t.TempDir(), "app.db")
	db, err := data.OpenFile(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	b := view.NewBindings()
	datasource.Open(b, "imported", db)
	page, err := view.LoadView(files, main, b)
	if err != nil {
		t.Fatal(err)
	}
	w := showImported(t, page)
	picker := viewdoc.WidgetID("database-form_3-recipe-ingredient")
	milk := -1
	w.until("the ingredients to pick", func() bool {
		for i := 0; ; i++ {
			option, found := w.host.Lookup(picker + "::option" + strconv.Itoa(i))
			if !found {
				return false
			}
			if option.Text == "Milk" {
				milk = i
				return true
			}
		}
	})
	w.typeInto("database-form_3-name", "Overnight oats")
	w.typeInto("database-form_3-minutes", "15")
	w.press("database-form_3-recipe-ingredient::option" + strconv.Itoa(milk))
	w.press("database-form_3-submit")
	pool, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	var picked []string
	w.until("the recipe's ingredients", func() bool {
		rows, err := pool.Query(`SELECT i.name, l.qty FROM recipe_ingredients l JOIN recipes r ON r.id = l.recipe JOIN ingredients i ON i.id = l.ingredient WHERE r.name = 'Overnight oats'`)
		if err != nil {
			return false
		}
		defer rows.Close()
		picked = nil
		for rows.Next() {
			var name string
			var qty float64
			if rows.Scan(&name, &qty) == nil {
				picked = append(picked, name+" "+strconv.FormatFloat(qty, 'f', -1, 64))
			}
		}
		return len(picked) > 0
	})
	if !slices.Equal(picked, []string{"Milk 1"}) {
		t.Fatalf("saving Overnight oats linked %v, want Milk 1", picked)
	}
}

// hoisted is a view with the node id moved out of whatever holds it, a dialog, to the
// top of its page, where a test can fill it in.
func hoisted(t *testing.T, file []byte, id string) []byte {
	t.Helper()
	var project viewdoc.Project
	if err := json.Unmarshal(file, &project); err != nil {
		t.Fatal(err)
	}
	root := project.Windows[0].Root
	var found *viewdoc.Node
	var take func(*viewdoc.Node)
	take = func(n *viewdoc.Node) {
		for i, child := range n.Children {
			if child.ID == id {
				found = child
				n.Children = slices.Delete(n.Children, i, i+1)
				return
			}
			take(child)
		}
	}
	take(root)
	if found == nil {
		t.Fatalf("no node %s", id)
	}
	root.Children = append([]*viewdoc.Node{found}, root.Children...)
	encoded, err := json.Marshal(project)
	if err != nil {
		t.Fatal(err)
	}
	return encoded
}
