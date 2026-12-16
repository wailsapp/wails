package sqlite

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/pkg/application"
)

func TestServiceLifecycleAndQueries(t *testing.T) {
	ctx := context.Background()
	config := &Config{DBSource: filepath.Join(t.TempDir(), "db.sqlite")}
	service := NewWithConfig(config)
	config.DBSource = ""
	assert.Equal(t, "github.com/wailsapp/wails/v3/plugins/sqlite", service.ServiceName())
	require.NoError(t, service.ServiceStartup(ctx, application.ServiceOptions{}))
	require.NoError(t, service.Execute("CREATE TABLE t(i INTEGER, s TEXT, f REAL, b BLOB, n)"))
	require.NoError(t, service.Execute("INSERT INTO t VALUES(?,?,?,?,?)", 1, "a", 1.5, []byte{1}, nil))
	rows, err := service.Query("SELECT * FROM t")
	require.NoError(t, err)
	assert.Equal(t, Rows{{"i": int64(1), "s": "a", "f": 1.5, "b": []byte{1}, "n": nil}}, rows)
	rows, err = service.Query("SELECT * FROM t WHERE i = 9")
	require.NoError(t, err)
	assert.Equal(t, Rows{}, rows)

	insert, err := service.Prepare("INSERT INTO t(i) VALUES(?)")
	require.NoError(t, err)
	require.NoError(t, service.ExecPrepared(ctx, insert, 2))
	query, err := service.Prepare("SELECT i FROM t WHERE i >= ? ORDER BY i")
	require.NoError(t, err)
	rows, err = service.QueryPrepared(ctx, query, 1)
	require.NoError(t, err)
	assert.Equal(t, Rows{{"i": int64(1)}, {"i": int64(2)}}, rows)

	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	assert.NoError(t, service.ExecContext(cancelled, "DELETE FROM t"))
	assert.NoError(t, service.ExecPrepared(cancelled, insert, 3))
	rows, err = service.QueryContext(cancelled, "SELECT * FROM t")
	assert.NoError(t, err)
	assert.Equal(t, Rows{}, rows)
	rows, err = service.QueryPrepared(cancelled, query, 1)
	assert.NoError(t, err)
	assert.Equal(t, Rows{}, rows)
	statement, err := service.PrepareContext(cancelled, "SELECT 1")
	assert.NoError(t, err)
	assert.Nil(t, statement)

	assert.ErrorContains(t, service.Execute("nonsense"), "syntax error")
	_, err = service.Query("nonsense")
	assert.ErrorContains(t, err, "syntax error")
	_, err = service.Prepare("nonsense")
	assert.ErrorContains(t, err, "syntax error")
	// Surplus arguments are silently ignored; missing ones are an error.
	assert.NoError(t, service.ExecPrepared(ctx, insert, 1, 2))
	_, err = service.QueryPrepared(ctx, query)
	assert.ErrorContains(t, err, "missing argument with index 1")

	require.NoError(t, service.ClosePrepared(insert))
	require.NoError(t, service.ClosePrepared(insert))
	assert.ErrorContains(t, service.ExecPrepared(ctx, insert, 1), "statement is closed")
	require.NoError(t, service.ServiceShutdown())
	require.NoError(t, service.Close())
}

func TestUnavailableStates(t *testing.T) {
	ctx := context.Background()
	service := New()
	const closed = "no open database connection"
	assert.EqualError(t, service.Execute("SELECT 1"), closed)
	_, err := service.Query("SELECT 1")
	assert.EqualError(t, err, closed)
	_, err = service.Prepare("SELECT 1")
	assert.EqualError(t, err, closed)
	assert.EqualError(t, service.ExecPrepared(ctx, nil), "no prepared statement provided")
	assert.EqualError(t, service.ExecPrepared(ctx, &Stmt{}), "prepared statement is not valid")
	_, err = service.QueryPrepared(ctx, nil)
	assert.EqualError(t, err, "no prepared statement provided")
	_, err = service.QueryPrepared(ctx, &Stmt{})
	assert.EqualError(t, err, "prepared statement is not valid")
	assert.NoError(t, service.ClosePrepared(nil))

	service.Configure(&Config{})
	assert.ErrorContains(t, service.Open(), "no database source specified")
	service.Configure(&Config{DBSource: filepath.Join(t.TempDir(), "missing", "db")})
	assert.ErrorContains(t, service.Open(), "error opening database connection: ")
	service.Configure(nil)
	require.NoError(t, service.Open())
	require.NoError(t, service.Open(), "reopening replaces the connection")
	require.NoError(t, service.Close())
}
