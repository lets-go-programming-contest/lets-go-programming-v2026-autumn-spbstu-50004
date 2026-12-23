package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	"artem.aushev/task-6/internal/db"
)

var errMockDB = errors.New("mock database error")

type queryTestCase struct {
	title        string
	mockRows     *sqlmock.Rows
	execErr      error
	expectedData []string
	expectedErr  error
	errSubstring string
}

func buildDBTestCases() []queryTestCase {
	return []queryTestCase{
		{
			title:        "success",
			mockRows:     sqlmock.NewRows([]string{"name"}).AddRow("Dmitry").AddRow("Elena"),
			execErr:      nil,
			expectedData: []string{"Dmitry", "Elena"},
			expectedErr:  nil,
			errSubstring: "",
		},
		{
			title:        "empty_result",
			mockRows:     sqlmock.NewRows([]string{"name"}),
			execErr:      nil,
			expectedData: nil,
			expectedErr:  nil,
			errSubstring: "",
		},
		{
			title:        "query_error",
			mockRows:     nil,
			execErr:      errMockDB,
			expectedData: nil,
			expectedErr:  errMockDB,
			errSubstring: "db query",
		},
		{
			title:        "scan_error",
			mockRows:     sqlmock.NewRows([]string{"name"}).AddRow(nil),
			execErr:      nil,
			expectedData: nil,
			expectedErr:  nil,
			errSubstring: "rows scanning",
		},
		{
			title: "rows_error",
			mockRows: sqlmock.NewRows([]string{"name"}).AddRow("Dmitry").AddRow("Elena").
				RowError(1, errMockDB),
			execErr:      nil,
			expectedData: nil,
			expectedErr:  errMockDB,
			errSubstring: "rows error",
		},
	}
}

func executeDBCases(t *testing.T, sqlQuery string, method func(db.DBService) ([]string, error)) {
	t.Helper()

	for _, testCase := range buildDBTestCases() {
		t.Run(testCase.title, func(t *testing.T) {
			t.Parallel()

			sqlDB, sqlMock, err := sqlmock.New()
			require.NoError(t, err)

			defer func() {
				_ = sqlDB.Close()
			}()

			expectation := sqlMock.ExpectQuery(sqlQuery)
			if testCase.execErr != nil {
				expectation.WillReturnError(testCase.execErr)
			} else {
				expectation.WillReturnRows(testCase.mockRows)
			}

			actual, err := method(db.New(sqlDB))
			if testCase.errSubstring == "" {
				require.NoError(t, err)
				require.Equal(t, testCase.expectedData, actual)
			} else {
				require.ErrorContains(t, err, testCase.errSubstring)
				require.Nil(t, actual)

				if testCase.expectedErr != nil {
					require.ErrorIs(t, err, testCase.expectedErr)
				}
			}

			require.NoError(t, sqlMock.ExpectationsWereMet())
		})
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	executeDBCases(t, "SELECT name FROM users", db.DBService.GetNames)
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	executeDBCases(t, "SELECT DISTINCT name FROM users", db.DBService.GetUniqueNames)
}
