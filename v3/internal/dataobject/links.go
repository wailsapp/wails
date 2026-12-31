package dataobject

import (
	"slices"
	"strings"
)

// A many-to-many link is an object of its own, with a reference to each side: an
// enrolment references a student and a course, so a student takes many courses and a
// course has many students. Nothing new is written in a data file for it. What the
// link says of itself, such as an enrolment's grade, lives on the link's records,
// where an agent or a person reading the files can see it.
//
// A form that edits a student can pick many courses through enrolment: saving keeps
// one enrolment per course picked, and no others. See internal/datalogic's SaveLinks.

// Link is one way an object's records pick many records of another, through a link
// object.
type Link struct {
	// Name is how a view names the link: the link object's file, and after it the
	// field it picks with when the object links this one more than one way, as in
	// enrolment or friendship.friend.
	Name string
	// Object is the link object. Via is its reference to the records the link is
	// picked for, and Pick its reference to the records picked, which are Picked's.
	Object    *Object
	Via, Pick Field
	Picked    string
}

// Links lists the links through which records of the object in file of pick many
// records of another, among objects: every other object with a reference to it and
// another reference, once for each pair, by name. A pair that two references to it
// would share a name with is left out: which of them a pick means is not said.
func Links(objects []*Object, of string) []Link {
	var links []Link
	for _, object := range objects {
		if object.File == of {
			continue
		}
		var pairs []Link
		for _, via := range object.Fields {
			if via.References != of {
				continue
			}
			for _, pick := range object.Fields {
				if pick.References == "" || pick.ID == via.ID {
					continue
				}
				pairs = append(pairs, Link{Name: object.File + "." + pick.ID, Object: object, Via: via, Pick: pick, Picked: pick.References})
			}
		}
		if len(pairs) == 1 {
			pairs[0].Name = object.File
		}
		for _, pair := range pairs {
			if count := len(slices.DeleteFunc(slices.Clone(pairs), func(other Link) bool { return other.Name != pair.Name })); count == 1 {
				links = append(links, pair)
			}
		}
	}
	slices.SortFunc(links, func(a, b Link) int { return strings.Compare(a.Name, b.Name) })
	return links
}

// LinkNamed is the link of Links called name, if there is one.
func LinkNamed(objects []*Object, of, name string) (Link, bool) {
	for _, link := range Links(objects, of) {
		if link.Name == name {
			return link, true
		}
	}
	return Link{}, false
}
