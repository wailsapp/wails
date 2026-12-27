package constructor

import (
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/viewgen"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// A record picks many records of another object through a link object: a student
// takes many courses through enrolments, each with a reference to a student and one to
// a course. An object's page lists the links its records pick through, each opening the
// link object's page, which says what it links. Both are read from dataobject.Links, as
// the views manifest's picks names are, so they are never out of date. Link to… makes
// a link object with viewgen.NewLink, which wails3 edit data link and
// wails_data_add_link write through.

func init() {
	registerDataObjectSection(dataObjectSection{
		Name:    "links",
		Offered: func(object *dataobject.Object) bool { return object.Fields != nil },
		Widgets: (*Editor).dataLinkWidgets,
	})
}

// dataNoLink is the Link to… select's choice before one is made.
const dataNoLink = "-"

func (e *Editor) dataLinkWidgets(place dataSectionPlace, y *float64) []*fluidui.Widget {
	p := &dataPage{e: e, parent: place.Parent, width: place.Width, y: *y}
	object, objects := place.Object, place.Objects
	names := map[string]string{}
	for _, other := range objects {
		names[other.File] = other.Name
	}
	name := func(file string) string {
		if names[file] != "" {
			return names[file]
		}
		return file
	}
	p.y += 4
	p.text(place.Prefix+":title", "Links", 12, 20, 600)
	if via, picked := dataLinked(object, objects); via != "" {
		p.text(place.Prefix+":links", object.Name+" links "+name(via)+" and "+name(picked)+". Each record joins one of each.", 10, 18, 400)
	}
	for _, link := range dataobject.Links(objects, object.File) {
		target := link.Object.File
		open := p.button(place.Prefix+":picks:"+link.Name, "Picks many "+name(link.Picked)+" records through "+link.Object.Name, func() {
			e.dataOpenObject(target)
		})
		open.Variant = fluidui.Ghost
		open.Accessibility = &fluidui.AccessibilityOptions{Label: ptr("Open " + link.Object.Name + ", through which a " + object.Name + " picks many " + name(link.Picked) + " records")}
	}
	options := []fluidui.SelectOption{{Value: dataNoLink, Label: "Choose an object"}}
	for _, other := range objects {
		if other.File != object.File {
			options = append(options, fluidui.SelectOption{Value: other.File, Label: other.Name})
		}
	}
	if len(options) > 1 {
		from := object.File
		p.choose(place.Prefix+":new", "Link to…", dataNoLink, options, func(to string) {
			if to != dataNoLink {
				e.dataNewLink(from, to, name(from), name(to))
			}
		})
		p.text(place.Prefix+":new:note", "Makes a link object, so that a "+object.Name+" can pick many records of the other, and each of those many of these.", 10, 30, 400)
	}
	*y = p.y
	return p.defs
}

// dataLinked is what a link object links, by file: the two objects its references
// point at, when some object picks through it. It is empty for any other object.
func dataLinked(object *dataobject.Object, objects []*dataobject.Object) (via, picked string) {
	for _, field := range object.Fields {
		if field.References == "" {
			continue
		}
		for _, link := range dataobject.Links(objects, field.References) {
			if link.Object.File == object.File {
				return field.References, link.Picked
			}
		}
	}
	return "", ""
}

// dataOpenObject shows an object's page, first and open.
func (e *Editor) dataOpenObject(file string) {
	if e.dataObjects.open == nil {
		e.dataObjects.open = map[string]bool{}
	}
	e.dataObjects.open[file] = true
	e.dataObjects.last = file
	e.inspectorDirty = true
}

// dataNewLink makes a link object between two objects, as one step of history, and
// opens it. A refusal, such as a link object of that name already there, is what
// wails3 edit data link says.
func (e *Editor) dataNewLink(from, to, fromName, toName string) {
	label := "Link " + fromName + " and " + toName
	file := from + "-" + to
	done, err := e.recordData(label, false, func(dir string) (viewgen.Change, error) {
		return viewgen.NewLink(dir, "", from, to)
	})
	if err != nil {
		e.Status = err.Error()
		e.inspectorDirty = true
		return
	}
	e.dataFinish(file, label+" through "+dataobject.GoName(file), "", done, nil)
}
