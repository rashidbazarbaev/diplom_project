package model

import "time"

type CryptoCompareResponse struct {
	RAW map[string]map[string]RawData `json:"RAW"`
}

type RawData struct {
	Price     float64 `json:"PRICE"`
	Volume24h float64 `json:"VOLUME24HOUR"`
	Change24h float64 `json:"CHANGEPCT24HOUR"`
	High24h   float64 `json:"HIGH24HOUR"`
	Low24h    float64 `json:"LOW24HOUR"`
}

type MarketData struct {
	ID        int64     `json:"id"`
	Symbol    string    `json:"symbol"`
	Source    string    `json:"source"`
	Price     float64   `json:"price"`
	Volume24h float64   `json:"volume_24h"`
	Change24h float64   `json:"change_24h"`
	High24h   float64   `json:"high_24h"`
	Low24h    float64   `json:"low_24h"`
	Timestamp time.Time `json:"timestamp"`
}
