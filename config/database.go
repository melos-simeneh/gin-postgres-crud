package config

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
)

var DB *sql.DB

func ConnectDatabase() {
	// Load .env file (ignore error if not present)
	err := godotenv.Load()
	if err != nil {
		log.Println("⚠️ .env file not found or failed to load, continuing...")
	}

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("❌ DATABASE_URL environment variable not set")
	}

	var errConnect error
	maxRetries := 5
	for i := 1; i <= maxRetries; i++ {
		DB, errConnect = sql.Open("pgx", dsn)
		if errConnect != nil {
			log.Printf("Attempt %d: failed to open DB connection: %v", i, errConnect)
		} else {
			errConnect = DB.Ping()
			if errConnect == nil {
				fmt.Println("✅ Database connected!")
				return
			}
			log.Printf("Attempt %d: failed to ping DB: %v", i, errConnect)
		}

		if i < maxRetries {
			waitTime := time.Duration(i*2) * time.Second
			log.Printf("🔁 Retrying in %v...", waitTime)
			time.Sleep(waitTime)
		}
	}

	log.Fatalf("❌ Could not connect to the database after %d attempts: %v", maxRetries, errConnect)
}
