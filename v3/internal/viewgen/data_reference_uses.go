package viewgen

import (
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/constructor/expr"
)

// referenceUses lists where the data files read a field or computed value of object,
// by its ID, through a reference or a total: a reference to object that shows it as its
// display, and computed values that follow a reference to it (order.customer.name) or
// add it up from the records that refer to them (sum(lines.amount), or qty in
// count(lines where qty > 1)). Removing it would leave those reading nothing.
func referenceUses(objects []*dataobject.Object, object *dataobject.Object, id string) []Use {
	var uses []Use
	for _, other := range objects {
		file := relativeObject(other.File)
		for _, field := range other.Fields {
			if field.References == object.File && field.Display != "" {
				if shown, ok := object.Field(field.Display); ok && strings.EqualFold(shown.ID, id) {
					uses = append(uses, Use{file, "field " + field.Name, "display", field.Display})
				}
			}
		}
		for _, value := range other.Computed {
			parsed, err := expr.Parse(value.Expr)
			if err != nil {
				continue
			}
			for _, use := range parsed.Uses() {
				if use.Via || use.Table {
					continue
				}
				from, path := scopeOf(objects, other, use)
				if at, read, hops := landing(objects, from, path, 0); at == object && strings.EqualFold(read, id) && (hops > 0 || from != other) {
					uses = append(uses, Use{file, "computed " + value.Name, "expr", strings.Join(use.Path, ".")})
					break
				}
			}
		}
	}
	return uses
}

// scopeOf is the object a name of an expression of object is read from, and its path
// from there: a name inside a filtered total's where reads the records it adds up,
// unless it begins with this.
func scopeOf(objects []*dataobject.Object, object *dataobject.Object, use expr.NameUse) (*dataobject.Object, []string) {
	path := use.Path
	if len(use.Totals) == 0 || len(path) == 0 {
		return object, path
	}
	if strings.EqualFold(path[0], expr.ThisRoot) {
		return object, path[1:]
	}
	inner := use.Totals[len(use.Totals)-1]
	if slices.ContainsFunc(inner.Candidates, func(name string) bool { return strings.EqualFold(name, path[0]) }) {
		return object, path
	}
	if child := childNamed(objects, object, inner.Candidates); child != nil {
		return child, path
	}
	return object, path
}

// landing follows path from object through references and totals, and gives the object
// whose field or computed value it ends at, its ID as written, and how many objects it
// passed through. at is nil when the path reads nothing it can follow.
func landing(objects []*dataobject.Object, object *dataobject.Object, path []string, hops int) (at *dataobject.Object, id string, passed int) {
	if len(path) >= 2 && strings.EqualFold(path[0], "row") {
		path = path[1:]
	}
	if len(path) == 0 || hops > 8 {
		return nil, "", hops
	}
	if len(path) == 1 {
		if field, ok := object.Field(path[0]); ok {
			return object, field.ID, hops
		}
		return object, path[0], hops
	}
	if field, ok := object.Field(path[0]); ok && field.References != "" {
		if target := objectNamed(objects, field.References); target != nil {
			return landing(objects, target, path[1:], hops+1)
		}
		return nil, "", hops
	}
	if child := childNamed(objects, object, path[:1]); child != nil {
		return landing(objects, child, path[1:], hops+1)
	}
	return nil, "", hops
}

// childNamed is the object one of names means that refers to parent, as a total names
// the records it adds up: by its file's or table's name, or either with an s.
func childNamed(objects []*dataobject.Object, parent *dataobject.Object, names []string) *dataobject.Object {
	for _, name := range names {
		for _, other := range objects {
			if !slices.ContainsFunc([]string{other.File, other.Table, other.File + "s", other.Table + "s"}, func(spelled string) bool { return strings.EqualFold(spelled, name) }) {
				continue
			}
			if slices.ContainsFunc(other.Fields, func(field dataobject.Field) bool { return field.References == parent.File }) {
				return other
			}
		}
	}
	return nil
}

func objectNamed(objects []*dataobject.Object, file string) *dataobject.Object {
	for _, object := range objects {
		if object.File == file {
			return object
		}
	}
	return nil
}
