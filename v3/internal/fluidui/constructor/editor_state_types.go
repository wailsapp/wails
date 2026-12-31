package constructor

// AppProperty is one named property of the running app, as its automation lists it.
// Value is JSON text, and empty for a secret or a value that cannot be encoded, which
// say so in Secret and Note.
type AppProperty struct {
	Name, Type, Value string
	Secret            bool
	Note              string
}

// AppState reads and edits the running app's named properties. Its calls talk to
// another process, so they run off the UI goroutine.
type AppState interface {
	Properties() ([]AppProperty, error)
	// SetProperty gives a property a new value, as JSON text. The app refusing it is a
	// StateRefusal; any other error is the app not answering.
	SetProperty(name, value string) (AppProperty, error)
	Close()
}

// StateRefusal is the app saying why it did not take a value.
type StateRefusal string

func (r StateRefusal) Error() string { return string(r) }
