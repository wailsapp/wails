package dataobject

import (
	"fmt"
	"strings"
	"unicode"
)

// FollowField is the field of object, a details data-source's, whose reference points
// at master's records, which a data-source that follows another shows only the records
// of: an invoice's lines are the lines whose invoice is the invoice chosen. by names
// the field, by ID or name, when object has more than one field that references
// master; empty, the one there is.
func FollowField(object, master *Object, by string) (Field, error) {
	if by = strings.TrimSpace(by); by != "" {
		field, ok := object.Field(by)
		switch {
		case !ok:
			return Field{}, fmt.Errorf("followsBy is %s, and %s has no such field. It has %s", by, object.Name, strings.Join(fieldIDs(object), ", "))
		case field.References != master.File:
			return Field{}, fmt.Errorf("followsBy is %s, which does not reference %s: give it \"references\": %q", field.ID, master.File, master.File)
		}
		return *field, nil
	}
	var found []Field
	for _, field := range object.Fields {
		if field.References == master.File && !field.Key {
			found = append(found, field)
		}
	}
	switch len(found) {
	case 0:
		return Field{}, fmt.Errorf("%s has no field that references %s, which it would follow: give it one, such as {\"id\": %q, \"name\": %q, \"type\": %q, \"references\": %q}",
			object.Name, master.File, master.File, GoName(master.File), master.Key().Type, master.File)
	case 1:
		return found[0], nil
	}
	ids := make([]string, len(found))
	for i, field := range found {
		ids[i] = field.ID
	}
	return Field{}, fmt.Errorf("%s has %d fields that reference %s, %s: say which one it follows by with followsBy", object.Name, len(found), master.File, strings.Join(ids, " and "))
}

// ChoosePrompt is what a view following master says while nothing of master is
// chosen: Choose an invoice. Its words are the object's name, PurchaseOrder a purchase
// order.
func ChoosePrompt(master *Object) string {
	var words strings.Builder
	for i, r := range master.Name {
		if i > 0 && unicode.IsUpper(r) {
			words.WriteRune(' ')
		}
		words.WriteRune(unicode.ToLower(r))
	}
	noun := words.String()
	if noun == "" {
		noun = "row"
	}
	if strings.ContainsRune("aeiou", rune(noun[0])) {
		return "Choose an " + noun
	}
	return "Choose a " + noun
}

// Chosen reports whether a key says a record is chosen: a record not yet saved, as a
// form's new one, has none, whose key reads as "" or, for a counter, 0.
func Chosen(key string) bool {
	key = strings.TrimSpace(key)
	return key != "" && key != "0" && key != "<nil>"
}

func fieldIDs(object *Object) []string {
	ids := make([]string, 0, len(object.Fields))
	for _, field := range object.Fields {
		ids = append(ids, field.ID)
	}
	return ids
}
