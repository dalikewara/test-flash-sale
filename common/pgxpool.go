package common

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

func NewPGXPoolClientCtx(ctx context.Context, host string, port string, username string, password string, database string, schema string) (*pgxpool.Pool, error) {
	db, err := pgxpool.New(ctx, fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable search_path=%s", host, port, username, password, database, schema))
	if err != nil {
		return nil, err
	}

	return db, nil
}

func PGXPoolIsDuplicateKey(err error) bool {
	var pgErr *pgconn.PgError

	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func PGXPoolIsNoRows(err error) bool {
	return errors.Is(err, pgx.ErrNoRows)
}

func PGXPoolMigrationCtx(ctx context.Context, client *pgxpool.Pool, filepath string) error {
	var dbMigrationQuery string

	dbMigrationFile, err := os.Open(filepath)
	if err == nil && dbMigrationFile != nil {
		dbMigrationFileBytes, err2 := io.ReadAll(dbMigrationFile)
		if err2 == nil && dbMigrationFileBytes != nil && len(dbMigrationFileBytes) > 0 {
			dbMigrationQuery = string(dbMigrationFileBytes)
		}

		_ = dbMigrationFile.Close()
	}

	if dbMigrationQuery != "" && dbMigrationQuery != " " {
		const maxRetries = 10
		const retryDelay = 2 * time.Second

		var lastErr error

		for i := 1; i <= maxRetries; i++ {
			lastErr = client.Ping(ctx)
			if lastErr == nil {
				break
			}

			log.Printf("Waiting for database to be ready... retry %d/%d\n", i, maxRetries)

			time.Sleep(retryDelay)
		}

		if lastErr != nil {
			return errors.New("database not ready, migration aborted")
		}

		if _, err := client.Exec(ctx, dbMigrationQuery); err != nil {
			return fmt.Errorf("database migration failed: %w", err)
		}
	}

	return nil
}
