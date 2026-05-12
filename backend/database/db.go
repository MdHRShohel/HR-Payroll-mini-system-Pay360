package database

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
	"pay360.com/backend/config"
)

var db *sql.DB

func InitDB(cfg *config.Config) error {
	dsn := cfg.GetDSN()
	log.Printf("Connecting to database: %s", dsn)

	var err error
	db, err = sql.Open("postgres", dsn)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}

	log.Println("Database connection successful")
	return nil
}

func GetDB() *sql.DB {
	if db == nil {
		log.Fatal("Database not initialized")
	}
	return db
}

func CloseDB() error {
	if db != nil {
		return db.Close()
	}
	return nil
}
