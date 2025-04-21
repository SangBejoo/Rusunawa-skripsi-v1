package db

import (
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"

	"github.com/SangBejoo/Rusunawa/init/config"
)

const postgresDsnFormat = "host=%s port=%d user=%s password=%s dbname=%s sslmode=%s"

func OpenPostgres(cfgMain config.Main) (db *sql.DB, err error) {
	cfg := cfgMain.Database
	connStr := fmt.Sprintf(postgresDsnFormat, cfg.Host, cfg.Port, cfg.Username, cfg.Password, cfg.DbName, cfg.SslMode)
	db, err = sql.Open("postgres", connStr)
	if err != nil {
		return nil, err
	}

	// set max open conn, max idle conn, max conn lifetime
	return db, nil
}

func InitDBAphrodite(cfgMain config.Main) (db *sql.DB, err error) {
	cfg := cfgMain.Database
	connStr := fmt.Sprintf(postgresDsnFormat, cfg.Host, cfg.Port, cfg.Username, cfg.Password, cfg.DbName, cfg.SslMode)
	db, err = sql.Open("postgres", connStr)
	if err != nil {
		return nil, err
	}
	return db, nil
}
