package main

import (
	"context"
	"e-commerce-backend/database"
	"fmt"
	"os"
	"time"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "migrate:", err)
		os.Exit(1)
	}
}

func run() error {
	if len(os.Args) > 2 || (len(os.Args) == 2 && os.Args[1] != "--all") {
		return fmt.Errorf("usage: migrate [--all]")
	}
	pool, err := database.Connect()
	if err != nil {
		return err
	}
	defer pool.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	if err := database.ApplyMigrations(ctx, pool); err != nil {
		return err
	}
	fmt.Println("All migrations are up to date")
	return nil
}
