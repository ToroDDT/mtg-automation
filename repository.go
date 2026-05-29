package main

import (
	"context"
	"fmt"
	"os"

	// Import the v5 connection library
	"github.com/jackc/pgx/v5"
	"github.com/joho/godotenv"
)

func databaseConn() {
	err := godotenv.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading .env file: %v\n", err)
		os.Exit(1)
	}

	// 3. Grab the variable from the environment
	urlExample := os.Getenv("DATABASE_URL")
	conn, err := pgx.Connect(context.Background(), urlExample)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Unable to connect to database: %v\n", err)
		os.Exit(1)
	}
	// Note: In v5, Close() requires a context
	defer func(conn *pgx.Conn, ctx context.Context) {
		err := conn.Close(ctx)
		if err != nil {
			_, err := fmt.Fprintf(os.Stderr, "Error closing connection: %v\n", err)
			if err != nil {
				return
			}
		}
	}(conn, context.Background())

	var name string
	var weight int64

	// QueryRow works perfectly with context in v5
	err = conn.QueryRow(context.Background(), "select name, weight from widgets where id=$1", 42).Scan(&name, &weight)
	if err != nil {
		_, err := fmt.Fprintf(os.Stderr, "QueryRow failed: %v\n", err)
		if err != nil {
			return
		}
		os.Exit(1)
	}

	fmt.Printf("Widget: %s, Weight: %d\n", name, weight)
}
