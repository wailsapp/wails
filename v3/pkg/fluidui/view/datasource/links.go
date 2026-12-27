package datasource

import (
	"slices"
	"strings"
	"sync"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// A data-source's records can pick many records of another object through a link
// object (dataobject.Links): a students source picks courses through enrolment. For
// each link it registers what a form's choice of many binds:
//
//	students.picks.enrolment          the courses the record being edited picks, by
//	                                  key, comma-separated, as a multiple
//	                                  toggle-group holds them
//	students.picks.enrolment.options  the courses there are, key|title, for its items
//
// Saving the record writes its enrolments in the same transaction: one for each
// course picked that has none, and the enrolment of each course no longer picked
// deleted (datalogic.SaveLinks). A link record that is refused keeps the record
// unsaved too.

// picking is what a source holds of its links.
type picking struct {
	links   []dataobject.Link
	options map[string]fluidui.Ref[[]string]
	// linked are the link objects' records, held as other objects' values hold them,
	// by link name: what a record picks is read from them, with no wait for the
	// database, as a form changes its record on the render thread.
	linked map[string]*relatedTable

	mu sync.Mutex
	// picks are what the record being edited picks through each link, and loaded what
	// it picked when it was read, which a save leaves alone where nothing changed it.
	picks  map[string]*fluidui.Property[string]
	loaded map[string]string
	// key is the record whose picks are loaded.
	key string
}

// linking finds the links of a connection's object, and the records each picks from.
func (p *Project) linking(file string) (*picking, error) {
	var objects []*dataobject.Object
	for _, name := range sortedKeys(p.objects) {
		if definition := p.objects[name].definition; definition != nil {
			objects = append(objects, definition)
		}
	}
	links := dataobject.Links(objects, file)
	if len(links) == 0 {
		return nil, nil
	}
	picking := &picking{links: links, options: map[string]fluidui.Ref[[]string]{}, linked: map[string]*relatedTable{}, picks: map[string]*fluidui.Property[string]{}, loaded: map[string]string{}}
	for _, link := range links {
		table, err := p.related(link.Picked)
		if err != nil {
			return nil, err
		}
		if picking.linked[link.Name], err = p.related(link.Object.File); err != nil {
			return nil, err
		}
		picking.options[link.Name] = choices{table: table, display: link.Pick.Display}
		picking.picks[link.Name] = fluidui.NewProperty("")
	}
	return picking, nil
}

// pickedBy are the keys of the records the record with key picks through a link, as
// its link records hold them now.
func (k *picking) pickedBy(link dataobject.Link, key any) []string {
	var picked []string
	for _, record := range k.linked[link.Name].read() {
		if datalogic.Text(record[link.Via.ID]) != datalogic.Text(key) {
			continue
		}
		if text := datalogic.Text(record[link.Pick.ID]); text != "" && !slices.Contains(picked, text) {
			picked = append(picked, text)
		}
	}
	return picked
}

// files are the objects a save's links write and read: each link object and what its
// rules create, and the objects picked from.
func (k *picking) files(logic *datalogic.Logic) []string {
	files := slices.Clone(logic.Creates())
	if k == nil {
		return files
	}
	for _, link := range k.links {
		files = append(files, link.Object.File, link.Picked)
	}
	return files
}

// held is what the record being edited picks through each link now, by link name: a
// save takes it as it begins, as the form stays open while the save runs.
func (k *picking) held() map[string]string {
	if k == nil {
		return nil
	}
	held := map[string]string{}
	for name, property := range k.picks {
		held[name] = property.Get()
	}
	return held
}

// changed are the picks of held through each link that the person changed since the
// record was read: a link no form changed keeps its records, whoever else has written
// them since.
func (k *picking) changed(held map[string]string) datalogic.Picks {
	if k == nil {
		return nil
	}
	k.mu.Lock()
	defer k.mu.Unlock()
	picks := datalogic.Picks{}
	for name, now := range held {
		if now != k.loaded[name] {
			picks[name] = datalogic.SplitPicks(now)
		}
	}
	return picks
}

// load shows what the record with key picks; a new record picks nothing. A record
// already shown keeps what the form has picked.
func (k *picking) load(key string, value any) {
	if k == nil {
		return
	}
	k.mu.Lock()
	if key == k.key {
		k.mu.Unlock()
		return
	}
	k.key = key
	shown := map[string]string{}
	for _, link := range k.links {
		shown[link.Name] = strings.Join(k.pickedBy(link, value), ",")
		k.loaded[link.Name] = shown[link.Name]
	}
	k.mu.Unlock()
	for name, property := range k.picks {
		property.Set(shown[name])
	}
}

// fresh shows that the new record with key picks nothing, whatever record was shown
// before it, as a draft with the same key may have been.
func (k *picking) fresh(key string) {
	if k == nil {
		return
	}
	k.mu.Lock()
	k.key = key
	for _, link := range k.links {
		k.loaded[link.Name] = ""
	}
	k.mu.Unlock()
	for _, property := range k.picks {
		property.Set("")
	}
}

// saved says the record with key now picks held, which a save took as it began and
// has written. What the person picked since stays changed, for the next save.
func (k *picking) saved(key string, held map[string]string) {
	if k == nil {
		return
	}
	k.mu.Lock()
	defer k.mu.Unlock()
	k.key = key
	for name, picked := range held {
		k.loaded[name] = picked
	}
}
