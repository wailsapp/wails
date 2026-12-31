package datasource

import (
	"testing"
	"testing/fstest"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view"
)

// The key a data-source's chosen record publishes, for the sources that follow it,
// is the one it holds once the publishing has begun: a record deleted just as it is
// first published, here by what hears it, leaves the choice empty, rather than
// naming a record that has gone until something else changes.
func TestAChoiceGoneAsItIsPublishedIsNoLongerChosen(t *testing.T) {
	project := Open(view.NewBindings(), "test", scheduleDatabase(t))
	files := fstest.MapFS{"data/order" + dataobject.Extension: {Data: []byte(`{"version": 1, "name": "Order", "table": "orders", "fields": [
	  {"id": "id", "name": "ID", "type": "string", "key": true},
	  {"id": "number", "name": "Number", "type": "string"}
	], "seed": true, "samples": [{"id": "o1", "number": "A-100"}, {"id": "o2", "number": "A-101"}]}`)}}
	if problems := project.Prepare(files, ".", []view.DataSource{{Node: "orders", Name: "orders", Object: "order"}}, false); len(problems) > 0 {
		t.Fatal(problems)
	}
	source := sourceOf(t, project, "order")
	first, err := source.Store.Get("o1")
	if err != nil {
		t.Fatal(err)
	}
	source.Current.Set(first)
	c := &connection{name: "picked"}
	choice := project.chosen(c.name)
	deleted := false
	t.Cleanup(choice.Watch(func(key string) {
		if key == "o1" && !deleted {
			deleted = true
			if err := source.Store.Delete(first); err != nil {
				t.Error(err)
			}
		}
	}))
	choose(project, c, source, project.objects["order"].definition)
	t.Cleanup(c.stopChoosing)
	if !deleted {
		t.Fatal("the choice never published o1")
	}
	if got := choice.Get(); got != "" {
		t.Fatalf("with o1 deleted as it was published the choice is %q", got)
	}
}
