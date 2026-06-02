package collector

import (
	"context"
	"diplom/internal/model"
)

type Collector interface {
	Fetch(ctx context.Context) ([]model.MarketData, error)
	Source() string
	SaveAnalysis(ctx context.Context, a model.Analysis) error
	GetAnalysis(ctx context.Context, symbol string) ([]model.Analysis, error)
}
