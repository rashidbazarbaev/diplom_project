package storage

import (
	"context"
	"database/sql"
	"diplom/internal/model"
	"fmt"

	_ "github.com/lib/pq"
)

type PostgresRepo struct {
	db *sql.DB
}

func NewPostgresRepo(connStr string) (*PostgresRepo, error) {
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, fmt.Errorf("postgres: open: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("postgres: ping: %w", err)
	}

	return &PostgresRepo{db: db}, nil
}

func (r *PostgresRepo) Save(ctx context.Context, data model.MarketData) error {
	query := `
        INSERT INTO market_data 
            (symbol, source, price, volume_24h, change_24h, high_24h, low_24h, timestamp)
        VALUES 
            ($1, $2, $3, $4, $5, $6, $7, $8)
    `
	_, err := r.db.ExecContext(ctx, query,
		data.Symbol,
		data.Source,
		data.Price,
		data.Volume24h,
		data.Change24h,
		data.High24h,
		data.Low24h,
		data.Timestamp,
	)
	if err != nil {
		return fmt.Errorf("postgres: save: %w", err)
	}
	return nil
}

func (r *PostgresRepo) GetBySymbol(ctx context.Context, symbol string) ([]model.MarketData, error) {
	query := `
        SELECT id, symbol, source, price, volume_24h, change_24h, high_24h, low_24h, timestamp
        FROM market_data
        WHERE symbol = $1
        ORDER BY timestamp DESC
        LIMIT 100
    `
	rows, err := r.db.QueryContext(ctx, query, symbol)
	if err != nil {
		return nil, fmt.Errorf("postgres: get: %w", err)
	}
	defer rows.Close()

	var result []model.MarketData
	for rows.Next() {
		var d model.MarketData
		err := rows.Scan(
			&d.ID,
			&d.Symbol,
			&d.Source,
			&d.Price,
			&d.Volume24h,
			&d.Change24h,
			&d.High24h,
			&d.Low24h,
			&d.Timestamp,
		)
		if err != nil {
			return nil, fmt.Errorf("postgres: scan: %w", err)
		}
		result = append(result, d)
	}

	return result, nil
}

func (r *PostgresRepo) SaveAnalysis(ctx context.Context, a model.Analysis) error {
	query := `
        INSERT INTO analysis (symbol, source, price, analysis)
        VALUES ($1, $2, $3, $4)
    `
	_, err := r.db.ExecContext(ctx, query, a.Symbol, a.Source, a.Price, a.Analysis)
	if err != nil {
		return fmt.Errorf("postgres: save analysis: %w", err)
	}
	return nil
}

func (r *PostgresRepo) GetAnalysis(ctx context.Context, symbol string) ([]model.Analysis, error) {
	query := `
        SELECT id, symbol, source, price, analysis, created_at
        FROM analysis
        WHERE symbol = $1
        ORDER BY created_at DESC
        LIMIT 50
    `
	rows, err := r.db.QueryContext(ctx, query, symbol)
	if err != nil {
		return nil, fmt.Errorf("postgres: get analysis: %w", err)
	}
	defer rows.Close()

	var result []model.Analysis
	for rows.Next() {
		var a model.Analysis
		err := rows.Scan(&a.ID, &a.Symbol, &a.Source, &a.Price, &a.Analysis, &a.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("postgres: scan analysis: %w", err)
		}
		result = append(result, a)
	}
	return result, nil
}
