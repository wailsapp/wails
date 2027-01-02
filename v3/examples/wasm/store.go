package main

// Store is what the application needs from the platform. Code that uses it does not know
// which implementation it has, so replacing a module only takes another newStore.
type Store interface {
	Save(value string) error
	Load() (string, error)
}
