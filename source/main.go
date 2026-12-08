
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5"
)

func main() {
	batchSize := flag.Int("batch-size", 10, "orders inserted per batch (1-100000)")
	interval := flag.Duration("interval", time.Second, "time between batches")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, *batchSize, *interval); err != nil {
		log.Print(err)
		os.Exit(1)
	}
}

func run(ctx context.Context, batchSize int, interval time.Duration) error {
	if batchSize < 1 || batchSize > 100000 {
		return errors.New("batch-size must be between 1 and 100000")
	}
	if interval <= 0 {
		return errors.New("interval must be positive")
	}

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgresql://source:source_password@127.0.0.1:5433/source_db?sslmode=disable"
	}
	config, err := pgx.ParseConfig(dsn)
	if err != nil {
		return errors.New("invalid DATABASE_URL")
	}
	config.ConnectTimeout = 5 * time.Second
	conn, err := pgx.ConnectConfig(ctx, config)
	if err != nil {
		if ctx.Err() != nil {
			return nil
		}
		// Avoid logging connection details that may contain a custom password.
		return errors.New("cannot connect to PostgreSQL; start docker compose up -d --wait and check DATABASE_URL")
	}
	defer func() {
		closeCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = conn.Close(closeCtx)
	}()

	log.Printf("Connected to PostgreSQL; inserting %d orders every %s. Press Ctrl+C to stop.", batchSize, interval)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		result, err := conn.Exec(ctx, `
			INSERT INTO orders (customer_name, amount)
			SELECT 'Customer ' || (1 + floor(random() * 1000))::integer,
			       round((1 + random() * 9999)::numeric, 2)
			FROM generate_series(1, $1::integer)
		`, batchSize)
		if ctx.Err() != nil {
			log.Print("Stopped inserting data.")
			return nil
		}
		if err != nil {
			return fmt.Errorf("insert orders: %w", err)
		}
		log.Printf("Saved %d orders", result.RowsAffected())

		select {
		case <-ctx.Done():
			log.Print("Stopped inserting data.")
			return nil
		case <-ticker.C:
		}
	}
}
