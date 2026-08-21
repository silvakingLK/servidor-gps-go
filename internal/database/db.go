package database

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

var Pool *pgxpool.Pool

// Conectar inicializa o pool de conexões com o PostgreSQL
func Conectar() error {
	dbURL := "postgres://postgres:postgrespassword@localhost:5432/gps_db?sslmode=disable"

	if envURL := os.Getenv("DATABASE_URL"); envURL != "" {
		dbURL = envURL
	}

	config, err := pgxpool.ParseConfig(dbURL)
	if err != nil {
		return fmt.Errorf("erro ao ler configuração: %w", err)
	}

	Pool, err = pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		return fmt.Errorf("erro ao conectar no pool: %w", err)
	}

	if err := Pool.Ping(context.Background()); err != nil {
		return fmt.Errorf("banco não respondeu ao ping: %w", err)
	}

	fmt.Println("Conexão com PostgreSQL + PostGIS estabelecida com sucesso!")
	return nil
}

func Fechar() {
	if Pool != nil {
		Pool.Close()
	}
}