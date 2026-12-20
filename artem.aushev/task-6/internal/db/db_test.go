package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	"artem.aushev/task-6/internal/db"
)

var errSimulated = errors.New("simulated database failure")

type queryScenario struct {
	title        string
	mockRows     *sqlmock.Rows
	execErr      error
	expectedData []string
	expectedErr  error
	errSubstr    string
}

func buildScenarios() []queryScenario {
	return []queryScenario{
		{
			title:        "valid_rows",
			mockRows:     sqlmock.NewRows([]string{"name"}).AddRow("Ivan").AddRow("Maria"),
			execErr:      nil,
			expectedData: []string{"Ivan", "Maria"},
			expectedErr:  nil,
			errSubstr:    "",
		},
		{
			title:        "no_rows",
			mockRows:     sqlmock.NewRows([]string{"name"}),
			execErr:      nil,
			expectedData: nil,
			expectedErr:  nil,
			errSubstr:    "",
		},
		{
			title:        "query_execution_failed",
			mockRows:     nil,
			execErr:      errSimulated,
			expectedData: nil,
			expectedErr:  errSimulated,
			errSubstr:    "db query",
		},
		{
			title:        "row_scan_failed",
			mockRows:     sqlmock.NewRows([]string{"name"}).AddRow(nil),
			execErr:      nil,
			expectedData: nil,
			expectedErr:  nil,
			errSubstr:    "rows scanning",
		},
		{
			title: "row_iteration_failed",
			mockRows: sqlmock.NewRows([]string{"name"}).
				AddRow("Ivan").
				AddRow("Maria").
				RowError(1, errSimulated),
			execErr:      nil,
			expectedData: nil,
			expectedErr:  errSimulated,
			errSubstr:    "rows error",
		},
	}
}

func executeTableTests(t *testing.T, expectedSQL string, targetFn func(db.DBService) ([]string, error)) {
	t.Helper()

	for _, scenario := range buildScenarios() {
		t.Run(scenario.title, func(t *testing.T) {
			t.Parallel()

			sqlDB, sqlMock, err := sqlmock.New()
			require.NoError(t, err)

			defer func() {
				_ = sqlDB.Close()
			}()

			queryExp := sqlMock.ExpectQuery(expectedSQL)
			if scenario.execErr != nil {
				queryExp.WillReturnError(scenario.execErr)
			} else {
				queryExp.WillReturnRows(scenario.mockRows)
			}

			actualData, actualErr := targetFn(db.New(sqlDB))
			if scenario.errSubstr != "" {
				require.ErrorContains(t, actualErr, scenario.errSubstr)
				require.Nil(t, actualData)

				if scenario.expectedErr != nil {
					require.ErrorIs(t, actualErr, scenario.expectedErr)
				}
			} else {
				require.NoError(t, actualErr)
				require.Equal(t, scenario.expectedData, actualData)
			}

			require.NoError(t, sqlMock.ExpectationsWereMet())
		})
	}
}

func TestDBService_GetNames(t *testing.T) {
	t.Parallel()

	executeTableTests(t, "SELECT name FROM users", db.DBService.GetNames)
}

func TestDBService_GetUniqueNames(t *testing.T) {
	t.Parallel()

	executeTableTests(t, "SELECT DISTINCT name FROM users", db.DBService.GetUniqueNames)
}
