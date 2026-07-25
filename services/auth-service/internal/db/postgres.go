package db

import (
	"database/sql"
	"log"
	"time"

	_ "github.com/lib/pq" // registers the "postgres" driver with database/sql
)

// Connect opens a Postgres connection and retries up to 10 times.
// The retry loop handles the case where the ECS container starts before
// RDS has finished its own startup.
func Connect(databaseURL string) *sql.DB {
	var database *sql.DB
	var err error

	for i := range 10 {
		database, err = sql.Open("postgres", databaseURL)
		if err == nil {
			err = database.Ping()
		}
		if err == nil {
			log.Println("connected to postgres")
			return database
		}
		log.Printf("postgres not ready (attempt %d/10): %v", i+1, err)
		time.Sleep(3 * time.Second)
	}

	log.Fatalf("could not connect to postgres: %v", err)
	return nil
}
