package datasource_test

import "testing"

// Gifts are recorded with gift aid or without it; one sample leaves it unwritten.
const giftData = `{
  "version": 1, "name": "Gift", "table": "gift",
  "fields": [
    {"id": "id", "name": "ID", "type": "string", "key": true},
    {"id": "donor", "name": "Donor", "type": "string", "required": true},
    {"id": "gift_aid", "name": "GiftAid", "label": "Gift aid", "type": "bool"},
    {"id": "thanked", "name": "Thanked", "type": "bool", "default": "true"}
  ],
  "samples": [
    {"donor": "Ada", "gift_aid": true, "thanked": false},
    {"donor": "Brook"}
  ],
  "seed": true
}`

// TestAYesOrNoLeftUnwrittenReadsTheSameEverywhere: a sample that leaves a yes or no
// out reads as the field's default, or No, on the canvas as in the application, and
// an expression reads Yes and No as yes and no on both.
func TestAYesOrNoLeftUnwrittenReadsTheSameEverywhere(t *testing.T) {
	table := `{"columns": ["Donor", "Gift aid", "Thanked"], "rowActions": ["Thank"], "rowActionsSet": {"thank": {"thanked": "true"}},
	  "rowActionsShowWhen": {"thank": "not thanked"}}`
	files := viewFiles(`{"version": 1, "name": "Gifts", "requires": ["wails.native-views/1"], "windows": [{"id": "main", "name": "Gifts", "width": 900, "height": 560,
  "root": {"id": "content", "type": "page", "children": [
    {"id": "gifts", "type": "data-source", "props": {"object": "gift", "order": "donor"}},
    {"id": "given", "type": "table", "props": `+table+`, "bindings": {"rows": {"source": "gifts.rows", "mode": "oneWay"}}}
  ]}}]}`, map[string]string{"gift": giftData})
	w := tableInApp(t, files, "app.view.json")
	sameTable(t, table, w.table("given"), tableOnCanvas(t, files, "app.view.json", "given", nil), "Ada | Yes | No [Thank]\nBrook | No | Yes\n")
	w.pressRow("given", 0, "thank")
	w.until("Ada thanked", func() bool { return w.table("given").String() == "Ada | Yes | Yes\nBrook | No | Yes\n" })
}
