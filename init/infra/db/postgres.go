package db

import (
	"database/sql"

	"github.com/SangBejoo/Rusunawa/init/config"
	_ "github.com/lib/pq" // PostgreSQL driver
)

func OpenSQL(cfgMain config.Main) (db *sql.DB, err error) {
	cfg := cfgMain.Database
	db, err = sql.Open(cfg.DriverName, cfg.DSN)
	if err != nil {
		return nil, err
	}

	// Test the connection
	if err = db.Ping(); err != nil {
		return nil, err
	}

	return db, nil
}
