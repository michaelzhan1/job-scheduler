package main

import (
	"os"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq" // Blank import registers the driver
)

func insert(db *sqlx.DB) {
	_, err := db.Exec("INSERT INTO jobs (status) VALUES ($1)", "pending")
	if err != nil {
		panic(err)
	}
}

func main() {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		panic("DATABASE_URL environment variable is not set")
	}

	db, err := sqlx.Connect("postgres", dbURL)
	if err != nil {
		panic(err)
	}
	defer db.Close()

	insert(db)
}
