package database

import (
	"context"
	"ecommerce/internal/config"
	"errors"
	"log"

	// "github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrErrorConnectingToDB = errors.New("error while creating the DB pool")
)

var DBconn *pgxpool.Pool

func InitializeDBConn() {

	conns, err := poolConfig()
	if err != nil{
		log.Fatalf("error creating the database pool : %v", err)
	}else{
		DBconn = conns
	}
}

func poolConfig() (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(context.Background(), config.Config.DataBaseURL)
	if err != nil{
		return nil, err
	}

	return pool, nil
}
