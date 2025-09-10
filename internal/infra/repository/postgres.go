package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

func GetDBConnection(connStr string) *pgx.Conn {
	db, err := pgx.Connect(context.Background(), connStr)
	if err != nil {
		fmt.Printf("Unable to connect to database: %v\n", err)
		panic(err)
	}

	return db
}

func CloseDBConnection(db *pgx.Conn) {
	if err := db.Close(context.Background()); err != nil {
		fmt.Printf("Error closing database connection: %v\n", err)
		panic(err)
	}
}
