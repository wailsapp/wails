package constructor

import (
	"slices"
	"sync"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// dataFieldSection is part of a field's settings in the Data tab that a feature
// adds from its own file, so that references, choices, defaults and checks each live
// beside the rest of their feature rather than in the page that lists the fields. A
// feature registers its section once, from an init function:
//
//	func init() {
//		registerDataFieldSection(dataFieldSection{
//			Name:    "choices",
//			Offered: func(object *dataobject.Object, field dataobject.Field) bool { return field.Type == "string" },
//			Widgets: (*Editor).dataChoicesWidgets,
//		})
//	}
//
// The page shows the sections of an open field below its name, label, type, key and
// required settings, in the order they were registered, and above Remove field.
type dataFieldSection struct {
	// Name tells sections apart. It is unique, and the prefix of the section's widget
	// IDs comes from it.
	Name string
	// Offered reports whether the section belongs on this field. Nil offers it always.
	Offered func(object *dataobject.Object, field dataobject.Field) bool
	// Widgets builds the section, from *y down, moving *y past itself. Each widget is
	// parented to place.Parent, placed with absolute(0, *y, place.Width, height), and has
	// an ID that starts with place.Prefix.
	Widgets func(e *Editor, place dataSectionPlace, y *float64) []*fluidui.Widget
}

// dataObjectSection is the same for a whole object, shown under its fields, computed
// values and samples: totals over related objects, say.
type dataObjectSection struct {
	Name    string
	Offered func(object *dataobject.Object) bool
	Widgets func(e *Editor, place dataSectionPlace, y *float64) []*fluidui.Widget
}

// dataSectionPlace is where a section goes, and what it is about. Update makes a change
// to the object, written as the Data tab writes its own: checked, synced and one
// step of history. Field is the field's ID in a field's section, and empty in an
// object's.
type dataSectionPlace struct {
	Parent, Prefix string
	Width          float64
	Object         *dataobject.Object
	Field          string
	Update         func(label string, change func(object *dataobject.Object) error)
	// Objects are the project's data objects, read once for the whole tab, Object's
	// own among them.
	Objects []*dataobject.Object
}

var dataSections struct {
	sync.Mutex
	fields  []dataFieldSection
	objects []dataObjectSection
}

// registerDataFieldSection adds a section to every open field's settings. It panics on
// a section with no name or no widgets, or a name already taken, as a mistake in the
// program. The function it returns takes the section out again, for a test.
func registerDataFieldSection(section dataFieldSection) (remove func()) {
	if section.Name == "" || section.Widgets == nil {
		panic("constructor: a Data field section needs a name and its widgets")
	}
	dataSections.Lock()
	defer dataSections.Unlock()
	if slices.ContainsFunc(dataSections.fields, func(other dataFieldSection) bool { return other.Name == section.Name }) {
		panic("constructor: two Data field sections are called " + section.Name)
	}
	dataSections.fields = append(dataSections.fields, section)
	return func() {
		dataSections.Lock()
		defer dataSections.Unlock()
		dataSections.fields = slices.DeleteFunc(dataSections.fields, func(other dataFieldSection) bool { return other.Name == section.Name })
	}
}

// registerDataObjectSection adds a section to every open object, as
// registerDataFieldSection does to fields.
func registerDataObjectSection(section dataObjectSection) (remove func()) {
	if section.Name == "" || section.Widgets == nil {
		panic("constructor: a Data object section needs a name and its widgets")
	}
	dataSections.Lock()
	defer dataSections.Unlock()
	if slices.ContainsFunc(dataSections.objects, func(other dataObjectSection) bool { return other.Name == section.Name }) {
		panic("constructor: two Data object sections are called " + section.Name)
	}
	dataSections.objects = append(dataSections.objects, section)
	return func() {
		dataSections.Lock()
		defer dataSections.Unlock()
		dataSections.objects = slices.DeleteFunc(dataSections.objects, func(other dataObjectSection) bool { return other.Name == section.Name })
	}
}

func fieldSections(object *dataobject.Object, field dataobject.Field) []dataFieldSection {
	dataSections.Lock()
	defer dataSections.Unlock()
	var offered []dataFieldSection
	for _, section := range dataSections.fields {
		if section.Offered == nil || section.Offered(object, field) {
			offered = append(offered, section)
		}
	}
	return offered
}

func objectSections(object *dataobject.Object) []dataObjectSection {
	dataSections.Lock()
	defer dataSections.Unlock()
	var offered []dataObjectSection
	for _, section := range dataSections.objects {
		if section.Offered == nil || section.Offered(object) {
			offered = append(offered, section)
		}
	}
	return offered
}
