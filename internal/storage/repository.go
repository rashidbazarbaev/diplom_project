package storage

import (
	"context"
	"diplom/internal/model"
)

type Repository interface {
	Save(ctx context.Context, data model.MarketData) error
	GetBySymbol(ctx context.Context, symbol string) ([]model.MarketData, error)
}
