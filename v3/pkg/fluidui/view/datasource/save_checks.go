package datasource

import (
	"errors"
	"reflect"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/pkg/data"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// draft is a new record, with its data file's defaults.
func (s *Source[T]) draft() T {
	record := s.Store.Draft()
	if s.logic != nil {
		record, _ = setValues(record, s.logic.Defaults(datalogic.Now()))
	}
	return record
}

// untouched reports whether a record is a draft nobody has typed into: nothing but
// its key is set.
func untouched(record any) bool {
	value := reflect.ValueOf(record)
	if value.Kind() != reflect.Struct {
		return false
	}
	for i := range value.NumField() {
		_, options, _ := strings.Cut(value.Type().Field(i).Tag.Get("data"), ",")
		if !slices.Contains(strings.Split(options, ","), "key") && !value.Field(i).IsZero() {
			return false
		}
	}
	return true
}

// checked is a record ready to be written, or why it cannot be: a new record takes
// the defaults of the text and times it leaves empty, an update the stamps of its
// fields with onUpdate now, and then the data file's checks judge it. Unique is the
// store's to judge, inside the write: see takenRefusal. A refusal is a
// *fluidui.FieldError on the field's name in a view, so a form shows it by that
// field, where a view's binding of it is called, for a source bound as products,
// products.current.name.
func (s *Source[T]) checked(record T, write string) (T, error) {
	moment := datalogic.Now()
	values := s.logic.Stamps(moment)
	if write == "create" {
		values = s.logic.Fill(record, moment)
	}
	record, err := setValues(record, values)
	if err != nil {
		return record, err
	}
	if record, err = setValues(record, s.logic.Normalised(record)); err != nil {
		return record, err
	}
	if refusal := s.logic.Check(record); refusal != nil {
		return record, s.refused(refusal)
	}
	return record, nil
}

// takenRefusal is a store's refusal of a value another record has, as the data
// file's unique check says it, by its field.
func (s *Source[T]) takenRefusal(err error) error {
	var taken *data.TakenError
	if s.logic == nil || !errors.As(err, &taken) {
		return err
	}
	for i := range s.Store.RowType().NumField() {
		if inGo := s.Store.RowType().Field(i); inGo.Name == taken.Field {
			if field, found := s.logic.Field(fieldID(inGo)); found {
				return s.refused(datalogic.UniqueRefusal(field))
			}
		}
	}
	return err
}

// refused is a refusal as a form shows it, by the field it is about.
func (s *Source[T]) refused(refusal *datalogic.Refusal) error {
	return &fluidui.FieldError{Field: s.fieldName(refusal.Field), Message: refusal.Error()}
}

// fieldName is what a view's binding of a field is called, which a form finds a
// refusal's field by.
func (s *Source[T]) fieldName(field dataobject.Field) string {
	if s.name == "" {
		return field.Name
	}
	return s.name + ".current." + dataobject.ViewName(field.Name)
}
