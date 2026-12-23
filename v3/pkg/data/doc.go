// Package data stores Go structs in a database, with no SQL.
//
// Experimental: part of FluidUI (WAILS_EXP_FLUIDUI); it may change.
//
// The struct is the unit: the one a form edits, a list shows and an action is given is the one that is
// stored, so a value can go straight from a window to the database.
//
//	type Note struct {
//		ID    string
//		Title string
//		Body  string
//	}
//
//	db, err := data.OpenApp("notes")       // data.db in the user's config folder
//	...
//	notes, err := data.Open[Note](db)      // makes or updates the table
//	...
//	err = notes.Put(Note{ID: data.NewID(), Title: "First"})
//	found, err := notes.List(data.Where("Title", "contains", "first"), data.Limit(10))
//
// The database is SQLite, through a pure Go driver, so a project needs no C compiler
// and cross-compiles as any other. OpenFile opens a path of your own, and
// OpenFile(":memory:") is a database for a test. A program that does not import this
// package does not contain SQLite.
//
// # With a window
//
// Rows gives a live list that the toolkit binds as it would any Ref, and Put and
// Delete are the functions a form and an action take:
//
//	all, err := notes.Rows(data.OrderBy("Title"))
//	...
//	fluidui.List(all, row).ID("notes").Key(noteID).Select(current)
//	fluidui.FormOf(current, notes.Put, fields...).ID("note")
//	fluidui.Button("Delete").ID("delete").DoWith(fluidui.With(current, notes.Delete))
//
// A window never waits for the database. A list keeps its rows in memory and reading
// it does nothing more, while a store's methods run where they are called. Called in
// an action that is off the UI thread, and a write brings every list up to date
// there too, before it returns. So what an action writes, an action can rely on, and
// an error from either the write or the read is the action's error: it goes to
// OnActionError, or the user sees a toast. Call Rows before the window opens or in an
// action, and do not call a store's methods from a callback on the UI thread, such as
// OnClick.
//
// A store writes only through itself: a write by another process, or to another
// DB opened on the same file, does not reach its lists.
//
// # Hooks
//
// A struct with a BeforeSave or BeforeDelete method on its pointer is asked before
// each write, and the method can change the record or stop the write. Save is Put for
// a record that may be new, and returns it as stored. Draft is a new record to edit.
//
// # A struct made at run time
//
// OpenType takes a reflect.Type where Open takes a type parameter, for a struct that
// only exists as the program runs. It goes through all the same code. Generics are
// fixed when a program is compiled, so that type cannot be a T: each record is its
// value in an any, and its fields are tagged as any other struct's are.
//
// # A struct changes
//
// Open compares the struct with what was last applied, in one transaction, and adds
// tables and columns. The table _wails_fields records what was applied: each field's
// stable ID, Go name, column and type, and the names it used to have. See Open for
// how to rename a field and which changes of type work. Open fails with a SchemaError
// rather than guess, and a column is never dropped.
package data
