package datasource

import (
	"fmt"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// A data-source can follow another of its view, its master: it shows only the records
// whose reference points at the master's current record, as an invoice's lines follow
// the invoice chosen in a table, and none while nothing is chosen, when its views say
// what to choose. The canvas and Preview pick the same records from the samples
// (datalogic.Memory.ViewRowsFor).

// following is what a data-source follows: the field of its records that references
// the master's, by ID, and the key of the master's chosen record, "" while it has none.
type following struct {
	field  string
	key    fluidui.Ref[string]
	prompt string
}

// chosen is the key of the record data-source name's current holds, which the sources
// following it read: "" while it holds a record not yet stored, as a form's new one.
// It is made for whichever of the two connects first.
func (p *Project) chosen(name string) *fluidui.Property[string] {
	if p.choices == nil {
		p.choices = map[string]*fluidui.Property[string]{}
	}
	choice, ok := p.choices[name]
	if !ok {
		choice = fluidui.NewProperty("")
		p.choices[name] = choice
	}
	return choice
}

// choose keeps the key of source's chosen record in p.chosen(c.name), for the sources
// that follow it, until the connection is made again.
func choose[T any](p *Project, c *connection, source *Source[T], definition *dataobject.Object) {
	if c.stopChoosing != nil {
		c.stopChoosing()
		c.stopChoosing = nil
	}
	if definition == nil {
		return
	}
	key := definition.Key().ID
	keyOf := func(current T, rows []T) string {
		chosen := datalogic.Text(datalogic.Values(current)[key])
		if !dataobject.Chosen(chosen) {
			return ""
		}
		for _, row := range rows {
			if datalogic.Text(datalogic.Values(row)[key]) == chosen {
				return chosen
			}
		}
		return "" // a draft with its key, which nothing is stored under yet
	}
	choice, picked := p.chosen(c.name), fluidui.Computed2[T, []T](source.Current, source.Rows, keyOf)
	// The choice follows picked before it is first published: watching picked starts
	// from its value then, and would not tell of a change made a moment before. Each
	// publication reads picked as it is, under the choice's lock, so that an older key
	// cannot land after a newer one.
	publish := func() { choice.Update(func(string) string { return picked.Get() }) }
	c.stopChoosing = picked.Watch(func(string) { publish() })
	publish()
}

// follows is what the data-source c follows, if it follows one, and the arrangement it
// takes so that Go picks its records: the database is not asked again each time the
// master's record changes.
func (p *Project) follows(c *connection, definition *dataobject.Object) (*following, error) {
	if c.options.Follows == "" {
		return nil, nil
	}
	master := p.connections[c.options.Follows]
	if master == nil {
		return nil, fmt.Errorf("follows %s, which is no data-source of this view", c.options.Follows)
	}
	known := p.objects[master.object]
	if known == nil || known.definition == nil || definition == nil {
		return nil, fmt.Errorf("follows %s, whose object %s has no data file", master.name, master.object)
	}
	field, err := dataobject.FollowField(definition, known.definition, c.options.FollowsBy)
	if err != nil {
		return nil, err
	}
	return &following{field: field.ID, key: p.chosen(master.name), prompt: dataobject.ChoosePrompt(known.definition)}, nil
}

// waiting is what a view of a following source says while nothing is chosen.
func (f *following) waiting() fluidui.Ref[string] {
	return fluidui.Computed(f.key, func(key string) string {
		if key == "" {
			return f.prompt
		}
		return ""
	})
}

// keeps reports which of records follow the chosen key, by index.
func (f *following) keeps(values []map[string]any) []bool {
	key := f.key.Get()
	kept := make([]bool, len(values))
	if key == "" {
		return kept
	}
	for i, record := range values {
		kept[i] = datalogic.Text(record[f.field]) == key
	}
	return kept
}

// followQuery is the query a following source arranges its records with: its own, or
// one that keeps them all in their order when it has none.
func followQuery(logic *datalogic.Logic, arrangement datalogic.Arrangement, query *datalogic.Query) (*datalogic.Query, error) {
	if query != nil {
		return query, nil
	}
	if logic == nil {
		return nil, fmt.Errorf("follows another data-source, and has no data file to follow it by")
	}
	return logic.Query(arrangement)
}
