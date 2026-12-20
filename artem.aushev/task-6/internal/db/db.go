package db

import (
	"database/sql"
	"fmt"
)

type Database interface {
	Query(query string, args ...any) (*sql.Rows, error)
}

type DBService struct {
	DB Database
}

func New(database Database) DBService {
	return DBService{DB: database}
}

func (s DBService) GetNames() ([]string, error) {
	return s.fetchColumn("SELECT name FROM users")
}

func (s DBService) GetUniqueNames() ([]string, error) {
	return s.fetchColumn("SELECT DISTINCT name FROM users")
}

func (s DBService) fetchColumn(sqlQuery string) ([]string, error) {
	rows, err := s.DB.Query(sqlQuery)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query: %w", err)
	}
	defer rows.Close()

	var items []string

	for rows.Next() {
		var current string

		if err := rows.Scan(&current); err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}

		items = append(items, current)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration failed: %w", err)
	}

	return items, nil
}
