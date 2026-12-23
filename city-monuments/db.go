package main

import (
	"database/sql"

	_ "github.com/go-sql-driver/mysql"
)

var database *sql.DB

func connectDB() (*sql.DB, error) {
	db, err := sql.Open("mysql", "root:anna.0812@/cityheritage_db?parseTime=true")
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}
