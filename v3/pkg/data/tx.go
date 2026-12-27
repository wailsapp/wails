package data

import (
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"sync"
)

// Tx is writes to any of a database's stores that land together or not at all. A
// store takes part through In:
//
//	err := db.Transaction(func(tx *data.Tx) error {
//		if _, err := orders.In(tx).Save(order); err != nil {
//			return err
//		}
//		return lines.In(tx).PutAll(order.Lines)
//	})
//
// Reads through a store In the transaction see its writes. Nothing else does, and no
// list from Rows shows them, until it has landed.
type Tx struct {
	db  *DB
	sql *sql.Tx
	// writing makes the writes of stores In the transaction take turns, from whatever
	// goroutines. Each write is a savepoint, and SQLite releases or rolls back to the
	// latest by its name, taking those after it too, so two at once would release or
	// undo each other's.
	writing sync.Mutex
	// landed counts the writes of each store that was written, once they have landed,
	// and refresh then brings its lists up to date: once a store.
	landed  []func()
	refresh []func() error
	written []any
	done    bool
}

// ErrTxDone reports the use of a transaction after its function returned.
var ErrTxDone = errors.New("data: the transaction has finished")

// Transaction runs fn in one transaction of the database. What fn writes through
// stores In the transaction lands when fn returns nil, and none of it lands when fn
// returns an error, which Transaction returns, or panics. When Transaction returns
// nil every list from Rows shows the writes.
//
// The transaction is the database's only writer while fn runs, so other writes wait
// for it. Inside fn, write only through stores In the transaction, and do not open a
// store or start another transaction: those would wait for fn, which waits for them.
// Open the stores fn uses before calling Transaction.
func (db *DB) Transaction(fn func(tx *Tx) error) error {
	tx, err := db.transaction(fn)
	if err != nil {
		return err
	}
	// The lists are read once the writer has let go, as after any write, so that what
	// watches them may write.
	var failure error
	for _, refresh := range tx.refresh {
		failure = errors.Join(failure, refresh())
	}
	if failure != nil {
		return fmt.Errorf("data: the transaction landed, but a list of it could not be read: %w", failure)
	}
	return nil
}

// transaction runs fn as the database's only writer, commits what it wrote, and counts
// the writes of each store, still as the only writer, as update does.
func (db *DB) transaction(fn func(tx *Tx) error) (*Tx, error) {
	if err := db.begin(); err != nil {
		return nil, err
	}
	defer db.work.Done()
	db.writer.Lock()
	defer db.writer.Unlock()
	begun, err := db.sql.Begin()
	if err != nil {
		return nil, fmt.Errorf("data: begin a transaction: %w", err)
	}
	tx := &Tx{db: db, sql: begun}
	committed := false
	defer func() {
		tx.done = true
		if !committed {
			begun.Rollback()
		}
	}()
	if err := fn(tx); err != nil {
		return nil, err
	}
	if err := begun.Commit(); err != nil {
		return nil, fmt.Errorf("data: the transaction could not land: %w", err)
	}
	committed = true
	for _, landed := range tx.landed {
		landed()
	}
	return tx, nil
}

// In is the store taking part in tx: its reads see what tx has written, and its writes
// land when tx does. Rows is the store's, as a list shows only what has landed.
func (s *Store[T]) In(tx *Tx) *Store[T] {
	root := s.shared()
	return &Store[T]{db: root.db, table: root.table, boxed: root.boxed, tx: tx, root: root}
}

// shared is the store whose lists, count of writes and unique fields a store In a
// transaction uses.
func (s *Store[T]) shared() *Store[T] {
	if s.root != nil {
		return s.root
	}
	return s
}

// querier is what a store reads through: its transaction, or the database.
type querier interface {
	Query(query string, args ...any) (*sql.Rows, error)
	QueryRow(query string, args ...any) *sql.Row
}

// reading starts a read, and returns what to read through and what ends it.
func (s *Store[T]) reading() (querier, func(), error) {
	if s.tx != nil {
		if err := s.usable(); err != nil {
			return nil, nil, err
		}
		return s.tx.sql, func() {}, nil
	}
	if err := s.db.begin(); err != nil {
		return nil, nil, err
	}
	return s.db.sql, s.db.work.Done, nil
}

// usable says why a store in a transaction cannot work: the transaction has finished,
// or is of another database.
func (s *Store[T]) usable() error {
	if s.tx.done {
		return ErrTxDone
	}
	if s.tx.db != s.db {
		return errors.New("data: the transaction is of another database than the store")
	}
	return nil
}

// inTx runs a store's change in its transaction, and arranges for the store to count
// the write and refresh its lists when the transaction lands.
// One write that fails, a PutAll part-way through, keeps none of itself, as it would
// by itself, so a function that carries on after it does not land half of it.
func (s *Store[T]) inTx(change func(*sql.Tx) error) error {
	tx := s.tx
	if err := s.usable(); err != nil {
		return err
	}
	tx.writing.Lock()
	defer tx.writing.Unlock()
	if _, err := tx.sql.Exec("SAVEPOINT store_write"); err != nil {
		return fmt.Errorf("data: write to %s: %w", s.table.name, err)
	}
	if err := change(tx.sql); err != nil {
		if _, undo := tx.sql.Exec("ROLLBACK TO store_write"); undo != nil {
			err = errors.Join(err, undo)
		}
		tx.sql.Exec("RELEASE store_write")
		return fmt.Errorf("data: write to %s: %w", s.table.name, err)
	}
	if _, err := tx.sql.Exec("RELEASE store_write"); err != nil {
		return fmt.Errorf("data: write to %s: %w", s.table.name, err)
	}
	root := s.shared()
	if !slices.Contains(tx.written, any(root)) {
		tx.written = append(tx.written, root)
		tx.landed = append(tx.landed, func() { root.version.Add(1) })
		tx.refresh = append(tx.refresh, root.refreshLists)
	}
	return nil
}
