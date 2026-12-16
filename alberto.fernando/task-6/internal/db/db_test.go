package db_test

import (
	"database/sql"
	"errors"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"

	"task-6/internal/db"
)

var (
	errConnection = errors.New("connection lost")
	errIteration  = errors.New("iteration interrupted")
)

type testCase struct {
	name        string
	values      []any
	queryErr    error
	rowErr      error
	want        []string
	wantErr     error
	wantMessage string
}

func cases() []testCase {
	return []testCase{
		{name: "several rows", values: []any{"Alberto", "Maria"}, want: []string{"Alberto", "Maria"}},
		{name: "one row", values: []any{"Jo?o"}, want: []string{"Jo?o"}},
		{name: "no rows"},
		{name: "query error", queryErr: errConnection, wantErr: errConnection, wantMessage: "db query"},
		{name: "scan error", values: []any{nil}, wantMessage: "rows scanning"},
		{
			name: "rows error", values: []any{"Alberto"}, rowErr: errIteration,
			wantErr: errIteration, wantMessage: "rows error",
		},
	}
}

func newMock(t *testing.T, tc testCase, query string) (*sql.DB, sqlmock.Sqlmock, func()) {
	t.Helper()

	conn, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("creating sqlmock: %v", err)
	}

	expected := mock.ExpectQuery("^" + regexp.QuoteMeta(query) + "$")
	if tc.queryErr != nil {
		expected.WillReturnError(tc.queryErr)
	} else {
		rows := sqlmock.NewRows([]string{"name"})
		for _, value := range tc.values {
			rows.AddRow(value)
		}

		if tc.rowErr != nil {
			rows.RowError(0, tc.rowErr)
		}

		expected.WillReturnRows(rows)
	}

	return conn, mock, func() { _ = conn.Close() }
}

func checkError(t *testing.T, tc testCase, err error) {
	t.Helper()

	if tc.wantMessage != "" {
		if err == nil || !strings.Contains(err.Error(), tc.wantMessage) {
			t.Fatalf("error = %v, want it to contain %q", err, tc.wantMessage)
		}
	} else if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if tc.wantErr != nil && !errors.Is(err, tc.wantErr) {
		t.Fatalf("error = %v, want it to wrap %v", err, tc.wantErr)
	}
}

func run(t *testing.T, query string, method func(db.DBService) ([]string, error)) {
	t.Helper()

	for _, tc := range cases() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			conn, mock, cleanup := newMock(t, tc, query)
			defer cleanup()

			got, err := method(db.New(conn))

			checkError(t, tc, err)

			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("result = %#v, want %#v", got, tc.want)
			}

			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()
	run(t, "SELECT name FROM users", db.DBService.GetNames)
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()
	run(t, "SELECT DISTINCT name FROM users", db.DBService.GetUniqueNames)
}
