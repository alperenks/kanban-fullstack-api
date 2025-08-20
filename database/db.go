package database

import (
	"log"
	"os"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect() {
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		// Docker volume için /data konumunu kullan
		dsn = "file:/data/app.db?cache=shared&_busy_timeout=10000"
	}

	var db *gorm.DB
	var err error

	// SQLite
	db, err = gorm.Open(sqlite.Open(dsn), &gorm.Config{})

	if err != nil {
		log.Fatalf("database connect error: %v", err)
	}
	DB = db
}
