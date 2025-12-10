package database

import (
	"database/sql"
	"fmt"
	"your-app/internal/config"

	_ "github.com/go-sql-driver/mysql"
)

func Connect(cfg config.Config) *sql.DB {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true&loc=Local", cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName)
	db, _ := sql.Open("mysql", dsn)
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(25)
	db.SetConnMaxIdleTime(0)
	return db
}
