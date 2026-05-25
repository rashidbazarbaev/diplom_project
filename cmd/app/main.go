package main

import (
	"context"
	"diplom/internal/collector"
	"diplom/internal/storage"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	apiKey := os.Getenv("CRYPTOCOMPARE_API_KEY")
	dbURL := os.Getenv("DATABASE_URL")

	repo, err := storage.NewPostgresRepo(dbURL)
	if err != nil {
		log.Fatalf("Ошибка подключения к БД: %v", err)
	}

	c := collector.NewCryptoCompare(apiKey, []string{"BTC", "ETH"})

	go func() {
		http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte(`{"status":"ok"}`))
		})
		log.Println("HTTP сервер запущен на :8080")
		log.Fatal(http.ListenAndServe(":8080", nil))
	}()

	runCollect(c, repo)

	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		runCollect(c, repo)
	}
}

func runCollect(c *collector.CryptoCompareCollector, repo storage.Repository) {
	ctx := context.Background()

	data, err := c.Fetch()
	if err != nil {
		log.Printf("Ошибка сбора: %v", err)
		return
	}

	for _, d := range data {
		if err := repo.Save(ctx, d); err != nil {
			log.Printf("Ошибка сохранения %s: %v", d.Symbol, err)
			continue
		}
		log.Printf("✓ %s: $%.2f — сохранено в БД", d.Symbol, d.Price)
	}
}
