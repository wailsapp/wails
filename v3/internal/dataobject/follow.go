package dataobject

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// A following default makes one date from another: "out_on + 14d" is due 14 days
// after the record was lent out, and "starts_on + 1 month" a month after it starts.
// A new record that leaves the field empty takes it from the other once that has a
// value; one that gives it keeps what it gave. What it follows is any field ID
// validID allows, as out-on is.
var followPattern = regexp.MustCompile(`(?i)^\s*([a-z0-9_-]+)\s*\+\s*(\d+)\s*(d|days?|w|weeks?|m|months?)\s*$`)

// Following is a following default: Days and Months after the date in From, a
// field's ID.
type Following struct {
	From         string
	Days, Months int
}

// Follows is the following default a field has, if it has one.
func (f Field) Follows() (Following, bool) {
	match := followPattern.FindStringSubmatch(f.Default)
	if match == nil {
		return Following{}, false
	}
	count, err := strconv.Atoi(match[2])
	if err != nil {
		return Following{}, false
	}
	following := Following{From: strings.ToLower(match[1])}
	switch unit := strings.ToLower(match[3]); unit[0] {
	case 'w':
		following.Days = 7 * count
	case 'm':
		following.Months = count
	default:
		following.Days = count
	}
	return following, true
}

// After is the date that follows from moment.
func (f Following) After(moment time.Time) time.Time { return moment.AddDate(0, f.Months, f.Days) }

// FollowDefault is the default of a field that follows from, a field's ID, by days.
func FollowDefault(from string, days int) string { return fmt.Sprintf("%s + %dd", from, days) }

// followProblem says what is wrong with a field's following default, if it has one:
// it must be a date, and follow another date of the object.
func (o *Object) followProblem(f Field) string {
	following, follows := f.Follows()
	if !follows {
		return ""
	}
	if f.Type != "time" {
		return fmt.Sprintf("its default %q follows another date, and this is %s: a time field can follow one", f.Default, f.Type)
	}
	from, known := o.fieldByID(following.From)
	switch {
	case !known:
		return fmt.Sprintf("its default %q follows %s, and there is no field with that ID", f.Default, following.From)
	case from.ID == f.ID:
		return fmt.Sprintf("its default %q follows itself", f.Default)
	case from.Type != "time":
		return fmt.Sprintf("its default %q follows %s, which is %s and not a date", f.Default, from.Name, from.Type)
	}
	return ""
}

func (o *Object) fieldByID(id string) (Field, bool) {
	for _, field := range o.Fields {
		if strings.EqualFold(field.ID, id) {
			return field, true
		}
	}
	return Field{}, false
}
