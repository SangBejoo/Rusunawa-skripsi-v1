package db

import (
	"database/sql"

	"github.com/SangBejoo/Rusunawa/init/config"
	_ "github.com/go-sql-driver/mysql" // or any other driver you want to use
)

func OpenSQL(cfgMain config.Main) (db *sql.DB, err error) {
	cfg := cfgMain.Database
	db, err = sql.Open(cfg.DriverName, cfg.DSN)
	if err != nil {
		return nil, err
	}
	return db, nil
}
