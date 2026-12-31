package viewdoc

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"
	"testing"
)

func TestStagesEndBeforeTheOutcomes(t *testing.T) {
	for _, c := range []struct {
		choices, want []string
	}{
		{[]string{"Lead", "Qualified", "Proposal", "Won", "Lost"}, []string{"Lead", "Qualified", "Proposal"}},
		{[]string{"To do", "Doing", "Done"}, []string{"To do", "Doing", "Done"}},
		{[]string{"To do", "Doing", "Done", "Cancelled"}, []string{"To do", "Doing"}},
		{[]string{"Booked", "Arrived", "Seen", "No-show"}, []string{"Booked", "Arrived", "Seen"}},
		{[]string{"Won", "Lost"}, nil},
		// The step before a final one names it, as Hired → on an offer, rather than
		// a Next stage that does not say where it goes.
		{[]string{"Applied", "Interview", "Offer", "Hired", "Rejected"}, []string{"Applied", "Interview", "Offer", "Hired"}},
	} {
		if got := Stages(c.choices); !slices.Equal(got, c.want) {
			t.Errorf("Stages(%v) = %v, want %v", c.choices, got, c.want)
		}
	}
}

func TestANextStageButtonMovesARowAlongItsStages(t *testing.T) {
	buttons, err := ParseRowButtons(Props{"rowActions": []any{"@next"}, "rowActionsSet": map[string]any{"next": map[string]any{"stage": "@next"}}})
	if err != nil {
		t.Fatal(err)
	}
	next := buttons[0]
	next.Choices = func(field string) []string {
		if field == "stage" {
			return []string{"To do", "Doing", "Done", "Cancelled"}
		}
		return nil
	}
	row := func(stage string) func(string) (string, bool) {
		return func(name string) (string, bool) { return stage, name == "stage" }
	}
	for _, c := range []struct{ stage, label, writes string }{
		{"To do", "Doing →", "Doing"},
		{"", "To do →", "To do"},
		{"Doing", "", ""},
		{"Done", "", ""},
		{"Cancelled", "", ""},
	} {
		shows := next.Shows(row(c.stage), nil)
		if shows != (c.label != "") {
			t.Errorf("on %q the button shows: %v", c.stage, shows)
			continue
		}
		if !shows {
			if _, err := next.Writes(row(c.stage), nil); err == nil {
				t.Errorf("on %q the button writes, with nowhere to go", c.stage)
			}
			continue
		}
		if got := next.LabelFor(row(c.stage)); got != c.label {
			t.Errorf("on %q the button reads %q, want %q", c.stage, got, c.label)
		}
		writes, err := next.Writes(row(c.stage), nil)
		if err != nil || writes["stage"] != c.writes {
			t.Errorf("on %q the button writes %v (%v), want %s", c.stage, writes, err, c.writes)
		}
	}
	if room, plain := next.Room(), buttonRoom("To do"+nextArrow); room <= plain {
		t.Errorf("the button keeps %v, no wider than its shortest stage's %v", room, plain)
	}
}

func TestStatusButtonsPutOutcomesLast(t *testing.T) {
	lines, set, shows := StatusButtons("Status", []string{"Booked", "No-show", "Arrived", "Seen"})
	if want := []string{"statusBooked = Booked", "statusArrived = Arrived", "statusSeen = Seen", "statusNoShow = No-show"}; !slices.Equal(lines, want) {
		t.Fatalf("lines %v, want %v", lines, want)
	}
	if got := set["statusNoShow"].(map[string]any)["status"]; got != "'No-show'" || shows["statusNoShow"] != "status != 'No-show'" {
		t.Fatalf("No-show writes %v and shows when %v", got, shows["statusNoShow"])
	}
}

// TestACanvasSaysANextStageHasNoStages: on the canvas, with the data file read, a Next
// stage button over a field with no stages is a problem.
func TestACanvasSaysANextStageHasNoStages(t *testing.T) {
	var window Window
	if err := json.Unmarshal([]byte(`{"id": "main", "width": 600, "height": 400, "root": {"id": "root", "type": "page", "children": [
		{"id": "pipeline", "type": "table", "props": {"columns": ["Name", "Stage"], "rowActions": ["next = @next"],
		 "rowActionsSet": {"next": {"stage": "@next"}}}, "bindings": {"rows": {"source": "deals.rows", "mode": "oneWay"}}}]}}`), &window); err != nil {
		t.Fatal(err)
	}
	_, issues, err := BuildWidgetsWithOptions(&window, "", RenderOptions{Design: true, SampleRows: true,
		BoundRows:  map[string][]map[string]string{"deals.rows": {{"name": "Acme", "stage": "Won"}}},
		BoundLists: map[string][]string{"deals.choices.stage": {"Won", "Lost"}}})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(issues, func(i Issue) bool {
		return i.NodeID == "pipeline" && strings.Contains(i.Message, "fewer than two stages")
	}) {
		t.Fatalf("no problem with the Next stage button: %v", issues)
	}
}

// TestStatusButtonsGiveDistinctChoicesDistinctIDs: choices in any script, and choices
// that differ only in their punctuation, each get a button of their own that the table
// can read, and adding them again adds nothing.
func TestStatusButtonsGiveDistinctChoicesDistinctIDs(t *testing.T) {
	for _, choices := range [][]string{{"待機", "完了"}, {"A-B", "A B"}, {"No-show", "No show"}, {"Café", "Cafe"}} {
		lines, set, shows := StatusButtons("status", choices)
		ids := map[string]string{}
		for _, line := range lines {
			id, choice, _ := strings.Cut(line, " = ")
			if earlier, taken := ids[id]; taken {
				t.Errorf("%v: %s and %s are both %s", choices, earlier, choice, id)
			}
			ids[id] = choice
			if got := set[id].(map[string]any)["status"]; got != quoteText(choice) || shows[id] != "status != "+quoteText(choice) {
				t.Errorf("%v: %s writes %v and shows when %v", choices, id, got, shows[id])
			}
		}
		if len(ids) != len(choices) || len(set) != len(choices) || len(shows) != len(choices) {
			t.Errorf("%v: %d buttons, %d writes and %d conditions for %d choices", choices, len(ids), len(set), len(shows), len(choices))
		}
		props := map[string]any{}
		if err := AddStatusButtons(props, "status", choices); err != nil {
			t.Fatal(err)
		}
		buttons, err := ParseRowButtons(Props(props))
		if err != nil {
			t.Errorf("%v: the table cannot read its buttons: %v", choices, err)
			continue
		}
		if len(buttons) != len(choices) {
			t.Errorf("%v: %d buttons", choices, len(buttons))
		}
		if err := AddStatusButtons(props, "status", choices); err != nil {
			t.Fatal(err)
		}
		if again := RenderList(props["rowActions"]); len(again) != len(choices) {
			t.Errorf("%v: adding the buttons again gives %v", choices, again)
		}
	}
}

// TestStatusButtonsKeepTheButtonsAViewWasSavedWith: a view saved when a button's ID
// kept only the ASCII of its choice has statusCaf for Café, and statusNoShow for No
// show. Adding the buttons again keeps each choice's button whatever its ID, adds one
// for a choice none writes, and gives that one an ID no button has.
func TestStatusButtonsKeepTheButtonsAViewWasSavedWith(t *testing.T) {
	for _, c := range []struct {
		saved   string
		choices []string
		want    map[string]string // choice → the ID of the one button that writes it
	}{
		{`{"rowActions": ["statusDraft = Draft", "statusCaf = Café"],
		   "rowActionsSet": {"statusDraft": {"status": "'Draft'"}, "statusCaf": {"status": "'Café'"}},
		   "rowActionsShowWhen": {"statusDraft": "status != 'Draft'", "statusCaf": "status != 'Café'"}}`,
			[]string{"Draft", "Café", "Paid"},
			map[string]string{"Draft": "statusDraft", "Café": "statusCaf", "Paid": "statusPaid"}},
		{`{"rowActions": ["statusNoShow = No show"],
		   "rowActionsSet": {"statusNoShow": {"status": "'No show'"}},
		   "rowActionsShowWhen": {"statusNoShow": "status != 'No show'"}}`,
			[]string{"No-show", "No show"},
			map[string]string{"No show": "statusNoShow", "No-show": "statusNoShow2"}},
	} {
		props := map[string]any{}
		if err := json.Unmarshal([]byte(c.saved), &props); err != nil {
			t.Fatal(err)
		}
		if err := AddStatusButtons(props, "status", c.choices); err != nil {
			t.Fatal(err)
		}
		buttons, err := ParseRowButtons(Props(props))
		if err != nil {
			t.Fatalf("%v: the table cannot read its buttons: %v", c.choices, err)
		}
		got := map[string]string{}
		for _, button := range buttons {
			choice := strings.Trim(button.Set["status"], "'")
			if earlier, twice := got[choice]; twice {
				t.Errorf("%v: %s and %s both write %s", c.choices, earlier, button.ID, choice)
			}
			got[choice] = button.ID
			if button.ShowWhen != "status != "+quoteText(choice) {
				t.Errorf("%v: %s shows when %q", c.choices, button.ID, button.ShowWhen)
			}
		}
		if len(buttons) != len(c.want) || !maps.Equal(got, c.want) {
			t.Errorf("%v: the buttons write %v, want %v", c.choices, got, c.want)
		}
	}
}
