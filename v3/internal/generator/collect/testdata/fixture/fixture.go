package fixture

import (
	"context"
	"encoding/json"
	"time"

	"github.com/wailsapp/wails/v3/internal/generator/collect/testdata/fixture/dep"
)

// Colour is a string enum.
type Colour string

const (
	// Red doc.
	Red   Colour = "red" // red trailing
	Green Colour = "green"
	// Blank and unexported constants.
	_     Colour = "blank"
	black Colour = "black"
)

// Grouped types.
type (
	// ID is a numeric alias type.
	ID int64

	// Alias is a true alias.
	Alias = Person

	//wails:internal
	Secret struct{ V int }

	hidden struct{ V int }
)

// Base is embedded.
type Base struct {
	Created time.Time       `json:"created"`
	Raw     json.RawMessage `json:"raw,omitempty"`
}

// Person is a struct model.
type Person struct {
	Base
	*hidden
	// Name doc.
	Name     string  `json:"name"`
	Nick     *string `json:"nick,omitempty"` // trailing
	Age      int     `json:",string"`
	Zero     int     `json:"zero,omitzero"`
	Skip     int     `json:"-"`
	Dash     int     `json:"-,"`
	Bad      int     `json:"bad name!"`
	A, B     bool
	_        int
	private  int
	Favour   Colour
	Levels   map[dep.Level][]ID
	Inline   struct{ X, Y float64 }
	Friends  []*Person
	Anything any
}

// Box is generic.
type Box[T any, _ comparable] struct {
	Value T
}

// Text is a text marshaler.
type Text struct{}

func (Text) MarshalText() ([]byte, error) { return nil, nil }

// Custom is a JSON marshaler through its pointer.
type Custom struct{}

func (*Custom) MarshalJSON() ([]byte, error) { return nil, nil }

// Embedded provides a promoted method.
type Embedded struct{}

// Promoted is promoted to Service.
func (Embedded) Promoted() {}

// Abstract provides interface methods.
type Abstract interface {
	// Declared is declared on an interface.
	Declared(int) (string, error)
}

// Service is the service under test.
//
//wails:inject export const fromService = true;
//wails:inject qq:bad
type Service struct {
	Embedded
	Abstract
}

func (*Service) ServiceName() string { return "" }

// Greet takes a context.
func (*Service) Greet(ctx context.Context, name string, _ int, rest ...Person) (Box[Colour, int], error) {
	return Box[Colour, int]{}, nil
}

//wails:id 42
func (*Service) Numbered(Text, *Custom) (int, Secret) { return 0, Secret{} }

//wails:id nope
func (*Service) BadID() {}

//wails:internal
func (*Service) Hidden() {}

//wails:ignore
func (*Service) Ignored() {}

// Generic methods are not allowed on services.
func (*Service) unexported() {}
