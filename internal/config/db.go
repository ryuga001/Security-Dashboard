package config

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

func InitDB(cfg *Config) *pgxpool.Pool {

	dsn := "postgres://" + cfg.DBUser + ":" +
		cfg.DBPass + "@" +
		cfg.DBHost + ":" +
		cfg.DBPort + "/" +
		cfg.DBName + "?sslmode=disable"

	dbpool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		log.Fatal("DB connection failed:", err)
	}

	return dbpool
}
