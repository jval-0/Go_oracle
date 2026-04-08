package config

import (
	"database/sql"
	"log"

	_ "github.com/godror/godror"
)

var DB *sql.DB

func ConnectDB() {
	dsn := "king/king123@localhost:1521/xepdb1"

	db, err := sql.Open("godror", dsn)
	if err != nil {
		log.Fatal("Database connection error:", err)
	}

	err = db.Ping()
	if err != nil {
		log.Fatal("Database not reachable:", err)
	}

	DB = db
}
