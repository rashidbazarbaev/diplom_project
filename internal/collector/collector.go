package collector

import (
	"context"
	"diplom/internal/model"
)

type Collector interface {
	Fetch(ctx context.Context) ([]model.MarketData, error)
	Source() string
}
