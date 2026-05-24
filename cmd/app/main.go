package main

import (
	"diplom/internal/collector"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	apiKey := os.Getenv("CRYPTOCOMPARE_API_KEY")
	if apiKey == "" {
		log.Fatal("CRYPTOCOMPARE_API_KEY не задан")
	}

	c := collector.NewCryptoCompare(apiKey, []string{"BTC", "ETH"})

	go func() {
		http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte(`{"status":"ok"}`))
		})
		log.Println("HTTP сервер запущен на :8080")
		log.Fatal(http.ListenAndServe(":8080", nil))
	}()

	runCollect(c)

	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		runCollect(c)
	}
}

func runCollect(c *collector.CryptoCompareCollector) {
	data, err := c.Fetch()
	if err != nil {
		log.Printf("Ошибка сбора: %v", err)
		return
	}
	for _, d := range data {
		log.Printf("✓ %s: $%.2f", d.Symbol, d.Price)
	}
}
