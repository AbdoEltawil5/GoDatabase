package db

import (
	"database/sql"

	"godb/github.com/config"

	_ "github.com/lib/pq"
)

var Db *sql.DB

func Init(dbConfig *config.DatabaseConfig) error {

	db, err := sql.Open("postgres", dbConfig.ConnectionString)

	if err != nil {
		return err
	}

	db.SetMaxOpenConns(dbConfig.MaxOpenConns)
	db.SetMaxIdleConns(dbConfig.MaxIdleConns)
	db.SetConnMaxLifetime(dbConfig.ConnMaxLifetime)

	Db = db

	return nil
}
