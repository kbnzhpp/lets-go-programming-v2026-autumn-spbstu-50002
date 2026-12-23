package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	"github.com/kbnzhpp/task-6/internal/db"
)

const (
	namesQuery       = "SELECT name FROM users"
	uniqueNamesQuery = "SELECT DISTINCT name FROM users"
)

var (
	errQuery = errors.New("query failed")
	errRead  = errors.New("read failed")
)

type testDB struct {
	service db.DBService
	mock    sqlmock.Sqlmock
}

type method struct {
	name  string
	query string
	call  func(db.DBService) ([]string, error)
}

func methods() []method {
	return []method{
		{name: "GetNames", query: namesQuery, call: db.DBService.GetNames},
		{name: "GetUniqueNames", query: uniqueNamesQuery, call: db.DBService.GetUniqueNames},
	}
}

func setupDB(t *testing.T) testDB {
	t.Helper()

	conn, mock, err := sqlmock.New(
		sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
	)
	require.NoError(t, err)

	t.Cleanup(func() {
		_ = conn.Close()
	})
	t.Cleanup(func() {
		require.NoError(t, mock.ExpectationsWereMet())
	})

	return testDB{service: db.New(conn), mock: mock}
}

func newRows(names ...string) *sqlmock.Rows {
	rows := sqlmock.NewRows([]string{"name"})
	for _, name := range names {
		rows.AddRow(name)
	}

	return rows
}

func TestNew(t *testing.T) {
	t.Parallel()

	conn, _, err := sqlmock.New()
	require.NoError(t, err)

	t.Cleanup(func() {
		_ = conn.Close()
	})

	require.Same(t, conn, db.New(conn).DB)
}

func TestSuccess(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		names []string
	}{
		{name: "one row", names: []string{"Mila"}},
		{name: "several rows keep order", names: []string{"Mila", "Denis", "Anna"}},
		{name: "duplicates from database", names: []string{"Mila", "Mila"}},
		{name: "empty string", names: []string{""}},
		{name: "unicode and spaces", names: []string{"Мила", " Анна Мария ", "O'Neil"}},
	}

	for _, m := range methods() {
		for _, tc := range cases {
			t.Run(m.name+"/"+tc.name, func(t *testing.T) {
				t.Parallel()

				env := setupDB(t)
				env.mock.ExpectQuery(m.query).
					WillReturnRows(newRows(tc.names...)).
					RowsWillBeClosed()

				names, err := m.call(env.service)

				require.NoError(t, err)
				require.Equal(t, tc.names, names)
			})
		}
	}
}

func TestEmpty(t *testing.T) {
	t.Parallel()

	for _, m := range methods() {
		t.Run(m.name, func(t *testing.T) {
			t.Parallel()

			env := setupDB(t)
			env.mock.ExpectQuery(m.query).
				WillReturnRows(newRows()).
				RowsWillBeClosed()

			names, err := m.call(env.service)

			require.NoError(t, err)
			require.Nil(t, names)
		})
	}
}

func TestQueryError(t *testing.T) {
	t.Parallel()

	for _, m := range methods() {
		t.Run(m.name, func(t *testing.T) {
			t.Parallel()

			env := setupDB(t)
			env.mock.ExpectQuery(m.query).WillReturnError(errQuery)

			names, err := m.call(env.service)

			require.ErrorIs(t, err, errQuery)
			require.ErrorContains(t, err, "db query:")
			require.Nil(t, names)
		})
	}
}

func TestScanError(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		rows func() *sqlmock.Rows
	}{
		{
			name: "null in first row",
			rows: func() *sqlmock.Rows { return newRows().AddRow(nil) },
		},
		{
			name: "null after valid row",
			rows: func() *sqlmock.Rows { return newRows("Mila").AddRow(nil) },
		},
		{
			name: "extra column",
			rows: func() *sqlmock.Rows {
				return sqlmock.NewRows([]string{"name", "age"}).AddRow("Mila", 20)
			},
		},
	}

	for _, m := range methods() {
		for _, tc := range cases {
			t.Run(m.name+"/"+tc.name, func(t *testing.T) {
				t.Parallel()

				env := setupDB(t)
				env.mock.ExpectQuery(m.query).
					WillReturnRows(tc.rows()).
					RowsWillBeClosed()

				names, err := m.call(env.service)

				require.ErrorContains(t, err, "rows scanning:")
				require.Nil(t, names)
			})
		}
	}
}

func TestRowsError(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name   string
		failAt int
	}{
		{name: "first row", failAt: 0},
		{name: "second row", failAt: 1},
	}

	for _, m := range methods() {
		for _, tc := range cases {
			t.Run(m.name+"/"+tc.name, func(t *testing.T) {
				t.Parallel()

				env := setupDB(t)
				env.mock.ExpectQuery(m.query).
					WillReturnRows(newRows("Mila", "Denis").RowError(tc.failAt, errRead)).
					RowsWillBeClosed()

				names, err := m.call(env.service)

				require.ErrorIs(t, err, errRead)
				require.ErrorContains(t, err, "rows error:")
				require.Nil(t, names)
			})
		}
	}
}
