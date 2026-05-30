package collector

import (
	"diplom/internal/model"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type FinnhubCollector struct {
	apiKey  string
	symbols []string
	client  *http.Client
}

func NewFinnhub(apiKey string, symbols []string) *FinnhubCollector {
	return &FinnhubCollector{
		apiKey:  apiKey,
		symbols: symbols,
		client:  &http.Client{Timeout: 10 * time.Second},
	}
}

func (f *FinnhubCollector) Source() string { return "finnhub" }

func (f *FinnhubCollector) Fetch() ([]model.MarketData, error) {
	var result []model.MarketData

	for _, symbol := range f.symbols {
		data, err := f.fetchOne(symbol)
		if err != nil {
			fmt.Printf("finnhub: пропускаем %s: %v\n", symbol, err)
			continue
		}
		result = append(result, data)
	}

	return result, nil
}

func (f *FinnhubCollector) fetchOne(symbol string) (model.MarketData, error) {
	url := fmt.Sprintf(
		"https://finnhub.io/api/v1/quote?symbol=%s&token=%s",
		symbol, f.apiKey,
	)

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return model.MarketData{}, fmt.Errorf("finnhub: build request: %w", err)
	}

	resp, err := f.client.Do(req)
	if err != nil {
		return model.MarketData{}, fmt.Errorf("finnhub: request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return model.MarketData{}, fmt.Errorf("finnhub: status %d", resp.StatusCode)
	}

	var q model.FinnhubQuoteResponse
	if err := json.NewDecoder(resp.Body).Decode(&q); err != nil {
		return model.MarketData{}, fmt.Errorf("finnhub: decode: %w", err)
	}

	if q.CurrentPrice == 0 {
		return model.MarketData{}, fmt.Errorf("finnhub: нет данных для %s", symbol)
	}

	return model.MarketData{
		Symbol:    symbol,
		Source:    f.Source(),
		Price:     q.CurrentPrice,
		High24h:   q.High,
		Low24h:    q.Low,
		Change24h: q.ChangePercent,
		Volume24h: 0,
		Timestamp: time.Now().UTC(),
	}, nil
}
