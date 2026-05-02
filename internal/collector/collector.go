package collector

import (
	"diplom/internal/model"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

func GetMarketData(symbol string) (model.MarketData, error) {
	url := "https://min-api.cryptocompare.com/data/pricemultifull?fsyms=%s&tsyms=USD"

	resp, err := http.Get(fmt.Sprintf(url, symbol))
	if err != nil {
		return model.MarketData{}, err
	}
	defer resp.Body.Close()

	var apiResponse model.CryptoCompareResponse

	if err := json.NewDecoder(resp.Body).Decode(&apiResponse); err != nil {
		return model.MarketData{}, err
	}

	coinData, ok := apiResponse.RAW[symbol]["USD"]
	if !ok {
		return model.MarketData{}, fmt.Errorf("symbol not found")
	}

	marketData := model.MarketData{
		Symbol:    symbol,
		Price:     coinData.Price,
		Volume24h: coinData.Volume24h,
		Change24h: coinData.Change24h,
		High24h:   coinData.High24h,
		Low24h:    coinData.Low24h,
		Timestamp: time.Now().UTC(),
	}

	return marketData, nil
}
