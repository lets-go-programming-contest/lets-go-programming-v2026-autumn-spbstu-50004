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

func (srv DBService) GetNames() ([]string, error) {
	sqlQuery := "SELECT name FROM users"

	rows, err := srv.DB.Query(sqlQuery)
	if err != nil {
		return nil, fmt.Errorf("db query: %w", err)
	}
	defer rows.Close()

	var results []string

	for rows.Next() {
		var record string

		if err := rows.Scan(&record); err != nil {
			return nil, fmt.Errorf("rows scanning: %w", err)
		}

		results = append(results, record)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return results, nil
}

func (srv DBService) GetUniqueNames() ([]string, error) {
	sqlQuery := "SELECT DISTINCT name FROM users"

	rows, err := srv.DB.Query(sqlQuery)
	if err != nil {
		return nil, fmt.Errorf("db query: %w", err)
	}
	defer rows.Close()

	var uniqueList []string

	for rows.Next() {
		var entry string

		if err := rows.Scan(&entry); err != nil {
			return nil, fmt.Errorf("rows scanning: %w", err)
		}

		uniqueList = append(uniqueList, entry)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return uniqueList, nil
}
