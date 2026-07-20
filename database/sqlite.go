package database

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

func InitDB() error{
	var err error

	DB, err = sql.Open("sqlite", "./blog.db")
	if err !=  nil {
		return fmt.Errorf("Failed to open the database: %w", err)
	}

	if err = DB.Ping(); err != nil {
		return fmt.Errorf("Failed to ping the database: %w", err)
	}

	query := `
	CREATE TABLE IF NOT EXISTS posts (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL,
		content TEXT,
		category TEXT,
		tags TEXT,
		created_at DATETIME,
		updated_at DATETIME
	) `

	_, err = DB.Exec(query)
	if err != nil {
		return fmt.Errorf("Failed to create the posts table: %w", err)
	}

	fmt.Println("The database & posts table have been successfully initialized.")
	return nil
}