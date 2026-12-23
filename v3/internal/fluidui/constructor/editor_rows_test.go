package constructor

import (
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func viewFields(names ...string) []ViewField {
	fields := make([]ViewField, len(names))
	for i, name := range names {
		fields[i] = ViewField{Name: name, Type: viewdoc.KindString}
	}
	return fields
}

func TestRowKeyGoesByWhatIdentifiesARowAndNeverByItsText(t *testing.T) {
	for _, tc := range []struct {
		structure string
		fields    []string
		want      string
	}{
		{"Note", []string{"title", "id"}, "id"},
		{"Note", []string{"title", "uuid"}, "uuid"},
		{"Note", []string{"title", "guid", "userID"}, "guid"},
		{"Note", []string{"userID", "noteID"}, "noteID"},
		{"Note", []string{"title", "ownerId"}, "ownerId"},
		{"Note", []string{"title", "owner_id"}, "owner_id"},
		{"Note", []string{"title", "slug"}, "slug"},
		{"Note", []string{"title", "body"}, ""},
		{"Note", []string{"valid", "paid"}, ""}, // ending in id is not being one
	} {
		if got := rowKeyField(tc.structure, viewFields(tc.fields...)); got != tc.want {
			t.Fatalf("%v: got %q, want %q", tc.fields, got, tc.want)
		}
	}
}

func TestRowNames(t *testing.T) {
	for name, want := range map[string]string{"Notes": "Note", "Entries": "Entry", "Boxes": "Box", "Dishes": "Dish", "Addresses": "Address", "Data": "DataRow"} {
		if got := singular(name); got != want {
			t.Fatalf("singular(%s) = %s", name, got)
		}
	}
	for name, want := range map[string]string{"Note": "Notes", "Entry": "Entries", "Box": "Boxes", "Day": "Days"} {
		if got := plural(name); got != want {
			t.Fatalf("plural(%s) = %s", name, got)
		}
	}
}

// rowsFixture opens a list in a view whose manifest has a Note and nothing using it.
func rowsFixture(t *testing.T) (*Editor, *fakeCode, string) {
	t.Helper()
	e, code, _ := quickFixture(t)
	code.manifest.Structs = []ViewStruct{{Name: "Note", Fields: []ViewField{{"id", "string"}, {"title", "string"}, {"body", "string"}}}}
	code.manifest.Properties = append(code.manifest.Properties,
		ViewProperty{Name: "notes.items", Type: "[]Note", Fields: code.manifest.Structs[0].Fields},
		ViewProperty{Name: "notes.current", Type: "Note", Fields: code.manifest.Structs[0].Fields},
		ViewProperty{Name: "notes.other", Type: "Task"})
	code.manifest.Actions = append(code.manifest.Actions, "notes.pick", "notes.finish")
	code.manifest.ActionArgs = map[string]string{"notes.pick": "Note", "notes.finish": "Task"}
	code.writeManifest()
	e.LoadViewManifest(code.dir)
	typeSearch(t, e, "list")
	editorClick(t, e, "palette:list")
	return e, code, e.Document.Selected
}

func TestBindingRowsDoesItAllInOneUndo(t *testing.T) {
	e, _, id := rowsFixture(t)
	if err := e.Document.SetBinding(id, "items", "notes.other2", viewdoc.BindingOneWay); err != nil {
		t.Fatal(err)
	}
	if err := e.Document.SetBinding(id, "value", "notes.caption", viewdoc.BindingTwoWay); err != nil {
		t.Fatal(err)
	}
	steps := len(e.Document.undo)
	if err := e.applyBinding(id, "rows", "notes.items", viewdoc.BindingOneWay); err != nil {
		t.Fatal(err)
	}
	if len(e.Document.undo) != steps+1 {
		t.Fatalf("binding rows took %d steps", len(e.Document.undo)-steps)
	}
	node := e.Document.Node(id)
	bindings, _ := node.Bindings()
	if bindings["rows"].Source != "notes.items" || bindings["items"].Source != "" || bindings["value"].Source != "" {
		t.Fatalf("bindings = %+v: the text form should be gone", bindings)
	}
	if node.Props["rowKey"] != "id" {
		t.Fatalf("rowKey = %v", node.Props["rowKey"])
	}
	if len(node.Children) != 1 || len(node.Children[0].Children) != 1 || node.Children[0].Children[0].Props["text"] != "{row.title}" {
		t.Fatalf("no row to repeat: %+v", node.Children)
	}
	e.Document.Undo()
	if len(e.Document.Node(id).Children) != 0 {
		t.Fatal("undo left the row behind")
	}
	if bindings, _ := e.Document.Node(id).Bindings(); bindings["items"].Source == "" {
		t.Fatal("undo did not restore the text form")
	}
}

func TestAKeyAPersonChoseSurvivesBindingRowsAgain(t *testing.T) {
	e, _, id := rowsFixture(t)
	if err := e.applyBinding(id, "rows", "notes.items", viewdoc.BindingOneWay); err != nil {
		t.Fatal(err)
	}
	if err := e.Document.Update(id, "key", func(n *viewdoc.Node) { n.Props["rowKey"] = "body" }); err != nil {
		t.Fatal(err)
	}
	if err := e.applyBinding(id, "rows", "notes.items", viewdoc.BindingOneWay); err != nil {
		t.Fatal(err)
	}
	if got := e.Document.Node(id).Props["rowKey"]; got != "body" {
		t.Fatalf("rowKey = %v", got)
	}
}

func TestAStructWithNoIDLeavesTheKeyEmptyAndSaysSo(t *testing.T) {
	e, code, id := rowsFixture(t)
	code.manifest.Properties = append(code.manifest.Properties, ViewProperty{Name: "notes.tags", Type: "[]Tag", Fields: []ViewField{{"label", "string"}}})
	code.writeManifest()
	e.LoadViewManifest(code.dir)
	if err := e.applyBinding(id, "rows", "notes.tags", viewdoc.BindingOneWay); err != nil {
		t.Fatal(err)
	}
	if got := e.Document.Node(id).Props["rowKey"]; got != "" {
		t.Fatalf("a field that only looks like text became the key: %v", got)
	}
	if !strings.Contains(e.Status, "no ID") {
		t.Fatalf("status = %q", e.Status)
	}
	if issues := listIssues(e.Document.Node(id), e.manifest); !slices.ContainsFunc(issues, func(i bindingIssue) bool { return strings.Contains(i.Message, "row key") }) {
		t.Fatalf("issues = %+v", issues)
	}
}

func TestSelectedOffersOnlyWhatARowIsMadeOf(t *testing.T) {
	e, _, id := rowsFixture(t)
	options := func() map[string]fluidui.SelectOption {
		found := map[string]fluidui.SelectOption{}
		for _, option := range e.quickOptions(id) {
			found[option.Value] = option
		}
		return found
	}
	if option := options()[quickBinding+"selected"]; !option.Disabled {
		t.Fatal("Selected is offered with no rows to choose from")
	}
	if err := e.applyBinding(id, "rows", "notes.items", viewdoc.BindingOneWay); err != nil {
		t.Fatal(err)
	}
	if option := options()[quickBinding+"selected"]; option.Disabled {
		t.Fatal("Selected stayed disabled")
	}
	if _, offered := options()[quickBinding+"items"]; offered {
		t.Fatal("a list of rows offered items")
	}
	target := viewdoc.BindingTarget{Name: "selected", Kind: viewdoc.KindRow}
	if got := e.propertiesFor(id, target); !slices.Equal(got, []string{"notes.current"}) {
		t.Fatalf("selected offers %v", got)
	}
}

func TestListMenuLeadsWithRecords(t *testing.T) {
	e, _, id := rowsFixture(t)
	var values []string
	for _, option := range e.quickOptions(id) {
		if strings.HasPrefix(option.Value, quickBinding) {
			values = append(values, strings.TrimPrefix(option.Value, quickBinding))
		}
	}
	if !slices.Equal(values[:4], []string{"rows", "selected", "items", "value"}) {
		t.Fatalf("menu order = %v", values)
	}
}

func TestRowsAreOfferedBeforeAnyStructExists(t *testing.T) {
	e, _, _ := quickFixture(t)
	typeSearch(t, e, "list")
	editorClick(t, e, "palette:list")
	if !slices.ContainsFunc(e.quickOptions(e.Document.Selected), func(o fluidui.SelectOption) bool { return o.Value == quickBinding+"rows" }) {
		t.Fatal("rows are hidden until the code has some, which leaves a person on items")
	}
}

func TestNewRowsNameAStructAfterThemselves(t *testing.T) {
	e, code, id := rowsFixture(t)
	q := &quickBind{view: e.Path, nodeID: id, target: "rows", kind: viewdoc.KindRows, query: "recipes"}
	if !e.quickCreate(q, "") {
		t.Fatalf("not created: %s", q.note)
	}
	if !slices.Contains(code.calls, "property notes.Recipes []Recipe") {
		t.Fatalf("calls = %v", code.calls)
	}
	q = &quickBind{view: e.Path, nodeID: id, target: "rows", kind: viewdoc.KindRows}
	if !e.quickCreate(q, "Note") {
		t.Fatalf("not created: %s", q.note)
	}
	if !slices.Contains(code.calls, "property notes.Notes []Note") {
		t.Fatalf("calls = %v", code.calls)
	}
}

func TestSelectedIsCreatedAsTheRowsStruct(t *testing.T) {
	e, code, id := rowsFixture(t)
	if err := e.applyBinding(id, "rows", "notes.items", viewdoc.BindingOneWay); err != nil {
		t.Fatal(err)
	}
	e.requestQuick(id, "selected", false, fluidui.Rect{})
	q := e.code.pending
	e.code.pending = nil
	if q.takes != "Note" {
		t.Fatalf("takes = %q", q.takes)
	}
	if name := e.suggestedName(q); name != "Selected" {
		t.Fatalf("suggested %q", name)
	}
	q.suggested = "Selected"
	if !e.quickCreate(q, "") {
		t.Fatalf("not created: %s", q.note)
	}
	if !slices.Contains(code.calls, "property notes.Selected Note") {
		t.Fatalf("calls = %v", code.calls)
	}
}

func TestAControlInARowHasFieldsWhereOthersHaveBindings(t *testing.T) {
	e, _, id := rowsFixture(t)
	if err := e.applyBinding(id, "rows", "notes.items", viewdoc.BindingOneWay); err != nil {
		t.Fatal(err)
	}
	text := e.Document.Node(id).Children[0].Children[0]
	options := e.quickOptions(text.ID)
	if !slices.ContainsFunc(options, func(o fluidui.SelectOption) bool { return o.Value == quickRowField && !o.Disabled }) {
		t.Fatalf("no row field offered: %+v", options)
	}
	if slices.ContainsFunc(options, func(o fluidui.SelectOption) bool { return strings.HasPrefix(o.Value, quickBinding) }) {
		t.Fatalf("a row is built from its value, so a binding would be refused: %+v", options)
	}
	e.requestRowField(text.ID, fluidui.Rect{})
	q := e.code.pending
	e.code.pending = nil
	var shown []string
	for _, item := range e.quickItems(q) {
		shown = append(shown, item.Text)
	}
	if !slices.Equal(shown, []string{"{row.id}", "{row.title}", "{row.body}"}) {
		t.Fatalf("offered %v", shown)
	}
	e.setRowField(text.ID, "body")
	if got := e.Document.Node(text.ID).Props["text"]; got != "{row.body}" {
		t.Fatalf("text = %v", got)
	}
}

func TestARowFieldThatIsNotThereIsReported(t *testing.T) {
	e, _, id := rowsFixture(t)
	if err := e.applyBinding(id, "rows", "notes.items", viewdoc.BindingOneWay); err != nil {
		t.Fatal(err)
	}
	text := e.Document.Node(id).Children[0].Children[0].ID
	if err := e.Document.Update(text, "typo", func(n *viewdoc.Node) { n.Props["text"] = "{row.titel}" }); err != nil {
		t.Fatal(err)
	}
	issues := listIssues(e.Document.Node(id), e.manifest)
	if !slices.ContainsFunc(issues, func(i bindingIssue) bool { return strings.Contains(i.Message, `"titel"`) }) {
		t.Fatalf("issues = %+v", issues)
	}
}

func TestActionsThatTakeARowAreOfferedOnlyWhereThereIsOne(t *testing.T) {
	e, _, id := rowsFixture(t)
	if got := e.actionsFor("save"); slices.Contains(got, "notes.pick") || slices.Contains(got, "notes.finish") {
		t.Fatalf("a button offers %v", got)
	}
	if err := e.applyBinding(id, "rows", "notes.items", viewdoc.BindingOneWay); err != nil {
		t.Fatal(err)
	}
	got := e.actionsFor(id)
	if !slices.Contains(got, "notes.pick") || slices.Contains(got, "notes.finish") {
		t.Fatalf("a list of notes offers %v", got)
	}
	e.requestQuick(id, "click", true, fluidui.Rect{})
	if q := e.code.pending; q == nil || q.takes != "Note" {
		t.Fatalf("a new click action would not take the row: %+v", q)
	}
	e.code.pending = nil
	// A control in a row is given the row too, which is how a row gets a Delete.
	row := e.Document.Node(id).Children[0].ID
	button, err := e.Document.Add(row, -1, "button")
	if err != nil {
		t.Fatal(err)
	}
	e.requestQuick(button, "click", true, fluidui.Rect{})
	if q := e.code.pending; q == nil || q.takes != "Note" {
		t.Fatalf("a button in a row would not take the row: %+v", q)
	}
	e.code.pending = nil
}

func TestALibraryClickWithAListSelectedLandsBesideIt(t *testing.T) {
	e, _, id := rowsFixture(t)
	if canHold(e.Document.Node(id), "text") {
		t.Fatal("a list of text would lose what it shows to a first child")
	}
	parent := e.Document.Parent(id).ID
	typeSearch(t, e, "input")
	editorClick(t, e, "palette:input")
	if e.Document.Parent(e.Document.Selected).ID != parent {
		t.Fatalf("the input went into %s", e.Document.Parent(e.Document.Selected).ID)
	}
	e.Document.Select(id, false)
	if err := e.applyBinding(id, "rows", "notes.items", viewdoc.BindingOneWay); err != nil {
		t.Fatal(err)
	}
	if canHold(e.Document.Node(id), "text") {
		t.Fatal("a second child of a list is never drawn")
	}
	if err := e.Document.Remove(e.Document.Node(id).Children[0].ID); err != nil {
		t.Fatal(err)
	}
	if !canHold(e.Document.Node(id), "text") {
		t.Fatal("a list of rows with no row could not take one")
	}
}

func TestATextListSaysWhatItCannotDo(t *testing.T) {
	e, code, id := rowsFixture(t)
	code.manifest.Properties = append(code.manifest.Properties, ViewProperty{Name: "notes.lines", Type: viewdoc.KindList})
	code.writeManifest()
	e.LoadViewManifest(code.dir)
	if err := e.Document.SetBinding(id, "items", "notes.lines", viewdoc.BindingOneWay); err != nil {
		t.Fatal(err)
	}
	e.inspectorDirty = true
	e.Tick()
	layoutEditor(t, e, fluidui.Rect{W: 1440, H: 900})
	if !strings.Contains(editorInfo(e, "inspector:list:use-rows").Text, "Bind rows") {
		t.Fatalf("no way out of a text list: %+v", editorInfo(e, "inspector:list:use-rows"))
	}
	e.requestQuick(id, "items", false, fluidui.Rect{})
	q := e.code.pending
	e.code.pending = nil
	if !strings.Contains(e.quickNoteText(&quickBind{nodeID: id, target: "value", query: q.query}), "Same text, same row") {
		t.Fatal("binding value did not warn")
	}
}

// A picture in a row names a field of the row as its source, as a text shows one.
func TestAPictureInARowShowsARowField(t *testing.T) {
	e, _, id := rowsFixture(t)
	if err := e.applyBinding(id, "rows", "notes.items", viewdoc.BindingOneWay); err != nil {
		t.Fatal(err)
	}
	row := e.Document.Node(id).Children[0]
	for _, kind := range []string{"image", "avatar"} {
		picture, err := e.Document.Add(row.ID, 0, kind)
		if err != nil {
			t.Fatal(err)
		}
		options := e.quickOptions(picture)
		if !slices.ContainsFunc(options, func(o fluidui.SelectOption) bool { return o.Value == quickRowField && !o.Disabled }) {
			t.Fatalf("a row's %s is offered no field: %+v", kind, options)
		}
		e.setRowField(picture, "body")
		if got := e.Document.Node(picture).Props["src"]; got != "{row.body}" {
			t.Fatalf("a row's %s shows %v", kind, got)
		}
	}
}

// Outside a row, an image's picture and a stat's value and change bind to Go.
func TestTheInspectorBindsPicturesAndStats(t *testing.T) {
	e, _, _ := quickFixture(t)
	for kind, want := range map[string][]string{"image": {"src"}, "avatar": {"src"}, "stat": {"value", "delta"}} {
		id, err := e.Document.Add(e.Document.CurrentWindow().Root.ID, 0, kind)
		if err != nil {
			t.Fatal(err)
		}
		var names []string
		for _, target := range e.inspectorTargets(e.Document.Node(id)) {
			names = append(names, target.Name)
		}
		for _, name := range want {
			if !slices.Contains(names, name) {
				t.Errorf("a %s offers %v, not %s", kind, names, name)
			}
		}
	}
	if label := bindLabel("image", "src"); label != "Bind src (the picture)…" {
		t.Errorf("label %q", label)
	}
}

// A badge in a row takes its variant and its background from fields of the row, from
// the Inspector, and the Connections graph shows each field it reads.
func TestARowsBadgeLooksAsItsFieldsSay(t *testing.T) {
	e, _, id := rowsFixture(t)
	if err := e.applyBinding(id, "rows", "notes.items", viewdoc.BindingOneWay); err != nil {
		t.Fatal(err)
	}
	row := e.Document.Node(id).Children[0]
	badge, err := e.Document.Add(row.ID, 0, "badge")
	if err != nil {
		t.Fatal(err)
	}
	selectForBinding(t, e, badge)
	if !hasWidget(e, "inspector:rowlook") || hasWidget(e, "inspector:rowlook:variant") {
		t.Fatal("a row's badge is offered nothing for how it looks")
	}
	changeSelect(t, e, "inspector:rowlook", "variant")
	if !hasWidget(e, "inspector:rowlook:variant") {
		t.Fatal("choosing the variant offered no field")
	}
	changeSelect(t, e, "inspector:rowlook:variant", "title")
	changeSelect(t, e, "inspector:rowlook", "style.background")
	changeSelect(t, e, "inspector:rowlook:style.background", "body")
	node := e.Document.Node(badge)
	if node.Props["variant"] != "{row.title}" || node.Style["background"] != "{row.body}" {
		t.Fatalf("props %v, style %v", node.Props, node.Style)
	}
	var reads []string
	for _, link := range e.wiringLinks() {
		if link.component == badge && link.row {
			reads = append(reads, link.entry+"="+link.target+":"+link.value)
		}
	}
	slices.Sort(reads)
	if want := []string{"style.background=notes.items.body:string", "variant=notes.items.title:string"}; !slices.Equal(reads, want) {
		t.Fatalf("the graph reads %v", reads)
	}
	// Cutting the wire takes the field out, so the default shows, in one undo.
	for _, link := range e.wiringLinks() {
		if link.component == badge && link.entry == "variant" {
			e.cutWire([]wireLink{link})
		}
	}
	if _, still := e.Document.Node(badge).Props["variant"]; still {
		t.Fatal("cutting the wire left the variant")
	}
	e.Document.Undo()
	if e.Document.Node(badge).Props["variant"] != "{row.title}" {
		t.Fatal("undo did not bring it back")
	}
	// The file is no mistake to the running application or the check.
	for _, issue := range listIssues(e.Document.Node(id), e.manifest) {
		t.Errorf("issue: %+v", issue)
	}
}

// Outside a row, how a badge looks binds to Go from one choice, which is not a row of
// its own for each style value.
func TestTheInspectorOffersHowItLooksInOnePlace(t *testing.T) {
	e, _, _ := quickFixture(t)
	id, err := e.Document.Add(e.Document.CurrentWindow().Root.ID, 0, "badge")
	if err != nil {
		t.Fatal(err)
	}
	selectForBinding(t, e, id)
	if !hasWidget(e, "inspector:binding:look") || hasWidget(e, "inspector:binding:style.background") || hasWidget(e, "inspector:binding:variant") {
		t.Fatal("the look is not offered in one place")
	}
	w, _ := e.UI.Lookup("inspector:binding:look")
	var offered []string
	for _, option := range w.Options {
		offered = append(offered, option.Value)
	}
	if !slices.Contains(offered, "variant") || !slices.Contains(offered, "style.background") {
		t.Fatalf("offered %v", offered)
	}
	if err := e.Document.SetBinding(id, "variant", "notes.caption", viewdoc.BindingOneWay); err != nil {
		t.Fatal(err)
	}
	selectForBinding(t, e, id)
	if !hasWidget(e, "inspector:binding:variant") {
		t.Fatal("a bound variant has no row")
	}
	for _, o := range e.quickOptions(id) {
		if strings.Contains(o.Label, "style.") {
			t.Fatalf("the menu offers %q", o.Label)
		}
	}
}
