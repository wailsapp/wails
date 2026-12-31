package data

import (
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"

	_ "modernc.org/sqlite" // pure Go, so a project needs no C compiler
)

// memory is the path OpenFile takes for a database that goes when it is closed.
const memory = ":memory:"

// settings apply to every connection. A write waits for a lock rather than failing,
// and a transaction takes the write lock as it begins, so that it cannot fail
// halfway through upgrading from a read.
const settings = "_pragma=busy_timeout(5000)&_txlock=immediate"

var (
	// ErrNotFound reports a Get with no such record.
	ErrNotFound = errors.New("data: no such record")
	// ErrNoID reports a Put of a value whose ID is its zero value. Put updates by ID,
	// so a draft has to have its ID from the start: use NewID when making one, or Add.
	ErrNoID = errors.New("data: the value has no ID, so give it one with NewID or use Add")
	// ErrClosed reports the use of a closed database.
	ErrClosed = errors.New("data: the database is closed")
)

// DB is an open database. One DB serves any number of stores, and is safe to use
// from any goroutine.
type DB struct {
	sql *sql.DB
	// writer lets one write through at a time, so that writers in this process queue
	// here rather than polling SQLite's lock.
	writer sync.Mutex

	mu     sync.Mutex
	closed bool
	stores map[string]openStore
	work   sync.WaitGroup
}

// openStore is a store already open on a table, so that a second Open shares its
// lists.
type openStore struct {
	row   reflect.Type
	store any
}

// OpenApp opens the database of the named application, creating it if need be, at
// data.db in a folder of that name under the user's configuration directory.
func OpenApp(name string) (*DB, error) {
	if name == "" || name == "." || name == ".." || strings.ContainsAny(name, `/\`) {
		return nil, fmt.Errorf("data: %q cannot name a folder for an application", name)
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return nil, fmt.Errorf("data: %w", err)
	}
	return OpenFile(filepath.Join(dir, name, "data.db"))
}

// OpenFile opens the database at path, creating it and its folder if need be. The
// path ":memory:" gives a database that lasts until it is closed, for tests.
func OpenFile(path string) (*DB, error) {
	dsn, err := source(path)
	if err != nil {
		return nil, fmt.Errorf("data: open %s: %w", path, err)
	}
	pool, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("data: open %s: %w", path, err)
	}
	if path == memory {
		// Each connection to :memory: is a database of its own.
		pool.SetMaxOpenConns(1)
	}
	if err := pool.Ping(); err != nil {
		pool.Close()
		return nil, fmt.Errorf("data: open %s: %w", path, err)
	}
	return &DB{sql: pool, stores: map[string]openStore{}}, nil
}

// source returns what the driver opens for path. The folder has to exist first, and
// a file is opened by URI, which is what lets a path hold ? and # and work on Windows.
func source(path string) (string, error) {
	if path == "" {
		return "", errors.New("the path is empty")
	}
	if path == memory {
		return memory + "?" + settings, nil
	}
	full, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(full), 0o700); err != nil {
		return "", err
	}
	return fileURI(filepath.ToSlash(full)), nil
}

// fileURI is the URI of an absolute, forward-slashed path. A Windows path has no
// leading slash, and SQLite wants file:///C:/Users/...
func fileURI(path string) string {
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	location := url.URL{Scheme: "file", Path: path, RawQuery: settings + "&_pragma=journal_mode(WAL)"}
	return location.String()
}

// Close waits for work in progress and closes the database. Later use reports
// ErrClosed, and closing again does nothing.
//
// A window application need not call it. Quitting can end the process inside app.Run,
// as on macOS, so a deferred Close may not run: application.Options.OnShutdown is the
// place for it, as saves from fluidui.Keep have finished by then. Missing it loses nothing: a write that returned has landed, one that did not
// is undone, and the next open tidies up.
func (db *DB) Close() error {
	db.mu.Lock()
	if db.closed {
		db.mu.Unlock()
		return nil
	}
	db.closed = true
	db.mu.Unlock()
	db.work.Wait()
	return db.sql.Close()
}

// Held counts the records of a table that hold a value in a field, by its ID: anything
// but what the field's type starts as. A table or field that does not exist holds
// nothing. It is what a tool asks before removing a field.
func (db *DB) Held(table, id string) (int, error) {
	if err := db.begin(); err != nil {
		return 0, err
	}
	defer db.work.Done()
	var column, stored string
	err := db.sql.QueryRow(`SELECT "column", "kind" FROM `+fieldsTable+` WHERE "object" = ? AND "id" = ?`, table, id).Scan(&column, &stored)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) || strings.Contains(err.Error(), "no such table") {
			return 0, nil
		}
		return 0, err
	}
	_, zero := kind(stored).declared()
	condition := quote(column) + " != " + zero
	if kind(stored) == kindJSON {
		condition += " AND " + quote(column) + " NOT IN ('[]', '{}')"
	}
	var count int
	err = db.sql.QueryRow(fmt.Sprintf("SELECT count(*) FROM %s WHERE %s", quote(table), condition)).Scan(&count)
	return count, err
}

// Has reports whether the database has a table yet, which a store makes when it is
// first opened. It is how something that fills a new table, such as a data file's
// samples, tells a new table from one whose records were all deleted.
func (db *DB) Has(table string) (bool, error) {
	if err := db.begin(); err != nil {
		return false, err
	}
	defer db.work.Done()
	var count int
	err := db.sql.QueryRow(`SELECT count(*) FROM sqlite_master WHERE type = 'table' AND name = ? COLLATE NOCASE`, table).Scan(&count)
	return count > 0, err
}

// begin counts work that Close must wait for. Each begin that succeeds needs a call
// to db.work.Done.
func (db *DB) begin() error {
	db.mu.Lock()
	defer db.mu.Unlock()
	if db.closed {
		return ErrClosed
	}
	db.work.Add(1)
	return nil
}

// update runs change in a transaction, and then, still as the only writer, says that
// it landed. It is what every write passes through.
func (db *DB) update(change func(*sql.Tx) error, landed func()) error {
	if err := db.begin(); err != nil {
		return err
	}
	defer db.work.Done()
	db.writer.Lock()
	defer db.writer.Unlock()
	tx, err := db.sql.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := change(tx); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	landed()
	return nil
}
