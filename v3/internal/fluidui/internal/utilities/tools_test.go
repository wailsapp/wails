package utilities

import (
	"context"
	"encoding/json"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"strings"
	"testing"
	"time"
)

func awaitTool(t *testing.T, poll func() bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if poll() {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("tool worker did not finish")
}

func TestDiffToolRealTextEdits(t *testing.T) {
	d, err := NewDiffTool()
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if err = d.UI.Focus("before"); err != nil {
		t.Fatal(err)
	}
	d.UI.TextInput("alpha\nbeta\ngamma\n")
	if err = d.UI.Focus("after"); err != nil {
		t.Fatal(err)
	}
	d.UI.TextInput("alpha\nchanged\ngamma\n")
	awaitTool(t, d.Poll)
	if !strings.Contains(d.status.Text, "+1 added") || d.Diff.ChangeCount() != 1 {
		t.Fatal(d.status.Text)
	}
	d.navigate(1)
	if d.change != 0 {
		t.Fatal("change navigation")
	}
	if err = d.UI.Layout(fluidui.Rect{W: 680, H: 420}); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"before", "after", "diff"} {
		b, _ := d.UI.Bounds(id)
		if b.W < 50 || b.H < 20 {
			t.Fatalf("unusable %s: %+v", id, b)
		}
	}
}

func TestJSONInspectorFormatsCurrentSource(t *testing.T) {
	j, err := NewJSONTool()
	if err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	_ = j.UI.Focus("source")
	j.UI.TextInput(`{"n":9007199254740993,"list":[true,null,"hello"],"a/b":{"~key":1}}`)
	awaitTool(t, j.Poll)
	if !strings.Contains(j.Preview.Text(), "9007199254740993") {
		t.Fatal("JSON number lost precision")
	}
	if err = j.Tree.Select("root/a~1b/~0key"); err != nil {
		t.Fatal(err)
	}
	j.selectValue("root/a~1b/~0key")
	if j.Preview.Text() != "1" {
		t.Fatal("wrong selected value", j.Preview.Text())
	}
	// Formatting cannot use a previous valid parse over a more recent source.
	j.input.Text = `{"new": [1,2]}`
	j.reformat(false)
	awaitTool(t, j.Poll)
	if !strings.Contains(j.input.Text, "\n") || strings.Contains(j.input.Text, "9007199254740993") {
		t.Fatal(j.input.Text)
	}
	j.reformat(true)
	awaitTool(t, j.Poll)
	if j.input.Text != `{"new":[1,2]}` {
		t.Fatal(j.input.Text)
	}
	j.input.Text = "{"
	j.Parse()
	awaitTool(t, j.Poll)
	if j.Preview.Text() != "" || !strings.HasPrefix(j.status.Text, "Invalid JSON:") {
		t.Fatal("invalid document retained old results")
	}
}

func TestJSONParserValidationAndStableTree(t *testing.T) {
	for _, invalid := range []string{"", `{"x":}`, "true false", strings.Repeat("[", 130) + "0" + strings.Repeat("]", 130)} {
		if _, err := parseJSON(context.Background(), invalid); err == nil {
			t.Fatalf("accepted %q", invalid)
		}
	}
	doc, err := parseJSON(context.Background(), `{"z":2,"a":[1,2],"big":12345678901234567890}`)
	if err != nil {
		t.Fatal(err)
	}
	if doc.nodes[1].ID != "root/a" {
		t.Fatal("object children are not deterministic")
	}
	if value := doc.values["root/big"].(json.Number).String(); value != "12345678901234567890" {
		t.Fatal(value)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err = parseJSON(ctx, "{}"); err == nil {
		t.Fatal("cancelled parsing succeeded")
	}
}

func TestLatestTaskDiscardsCancelledResult(t *testing.T) {
	task := newLatestTask[string]()
	defer task.cancel()
	entered, release := make(chan struct{}), make(chan struct{})
	task.submit(func(context.Context) (string, error) { close(entered); <-release; return "old", nil })
	<-entered
	task.submit(func(context.Context) (string, error) { return "new", nil })
	close(release)
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		value, err, ready := task.poll()
		if ready {
			if err != nil || value != "new" {
				t.Fatal(value, err)
			}
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("current task did not complete")
}
