package db

import (
	"context"
	_ "embed"
	"fmt"
	"time"

	"coinwatch/backend/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed migrations/001_init.sql
var initSQL string

type Postgres struct {
	pool *pgxpool.Pool
}

func New(databaseURL string) (*Postgres, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("postgres ping: %w", err)
	}
	pg := &Postgres{pool: pool}
	if err := pg.migrate(ctx); err != nil {
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return pg, nil
}

func (p *Postgres) migrate(ctx context.Context) error {
	_, err := p.pool.Exec(ctx, initSQL)
	return err
}

// BulkInsertHistory inserts a batch of price history rows using CopyFrom
func (p *Postgres) BulkInsertHistory(ctx context.Context, rows []model.PriceHistory) error {
	if len(rows) == 0 {
		return nil
	}
	_, err := p.pool.CopyFrom(
		ctx,
		pgx.Identifier{"price_history"},
		[]string{"symbol", "price", "change_24h", "recorded_at"},
		pgx.CopyFromSlice(len(rows), func(i int) ([]interface{}, error) {
			return []interface{}{
				rows[i].Symbol,
				rows[i].Price,
				rows[i].Change24h,
				rows[i].RecordedAt,
			}, nil
		}),
	)
	return err
}

// GetHistory returns the last 24h of price history for a symbol
func (p *Postgres) GetHistory(ctx context.Context, symbol string) ([]model.PriceHistory, error) {
	rows, err := p.pool.Query(ctx, `
		SELECT symbol, price, change_24h, recorded_at
		FROM price_history
		WHERE symbol = $1
		  AND recorded_at >= NOW() - INTERVAL '24 hours'
		ORDER BY recorded_at ASC
	`, symbol)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var history []model.PriceHistory
	for rows.Next() {
		var h model.PriceHistory
		if err := rows.Scan(&h.Symbol, &h.Price, &h.Change24h, &h.RecordedAt); err != nil {
			return nil, err
		}
		history = append(history, h)
	}
	return history, rows.Err()
}

func (p *Postgres) Close() {
	p.pool.Close()
}
