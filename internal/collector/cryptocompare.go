package collector

import (
	"diplom/internal/model"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type CryptoCompareCollector struct {
	apiKey  string
	symbols []string
	client  *http.Client
}

func NewCryptoCompare(apiKey string, symbols []string) *CryptoCompareCollector {
	return &CryptoCompareCollector{
		apiKey:  apiKey,
		symbols: symbols,
		client:  &http.Client{Timeout: 10 * time.Second},
	}
}

func (c *CryptoCompareCollector) Fetch() ([]model.MarketData, error) {
	syms := strings.Join(c.symbols, ",")

	url := fmt.Sprintf("https://min-api.cryptocompare.com/data/pricemultifull?fsyms=%s&tsyms=USD", syms)

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("authorization", "Apikey "+c.apiKey)

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var apiResponse model.CryptoCompareResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResponse); err != nil {
		return nil, err
	}

	var result []model.MarketData

	for _, symbol := range c.symbols {
		coinData, ok := apiResponse.RAW[symbol]["USD"]
		if !ok {
			continue
		}
		result = append(result, model.MarketData{
			Symbol:    symbol,
			Source:    "cryptocompare",
			Price:     coinData.Price,
			Volume24h: coinData.Volume24h,
			Change24h: coinData.Change24h,
			High24h:   coinData.High24h,
			Low24h:    coinData.Low24h,
			Timestamp: time.Now().UTC(),
		})
	}

	return result, nil
}
