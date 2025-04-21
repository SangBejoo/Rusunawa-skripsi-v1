package infra

import (
	"database/sql"
	"fmt"
	"log"

	"github.com/SangBejoo/Rusunawa/init/config"
	"github.com/SangBejoo/Rusunawa/init/infra/db"
)

type Repository struct {
	DB *sql.DB
}

func (r *Repository) Close() error {
	if r != nil && r.DB != nil {
		if err := r.DB.Close(); err != nil {
			return err
		}
	}
	return nil
}

func LoadRepository(cfg config.Main) *Repository {
	dbConn, err := db.OpenPostgres(cfg)
	fmt.Println("err", err)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	return &Repository{
		DB: dbConn,
	}
}
