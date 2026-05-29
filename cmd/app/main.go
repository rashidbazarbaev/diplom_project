package main

import (
	"context"
	"diplom/internal/collector"
	"diplom/internal/metrics"
	"diplom/internal/model"
	"diplom/internal/queue"
	"diplom/internal/storage"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	apiKeyCrypto := os.Getenv("CRYPTOCOMPARE_API_KEY")
	apiKeyFinnhub := os.Getenv("FINNHUB_API_KEY")
	dbURL := os.Getenv("DATABASE_URL")
	amqpURL := os.Getenv("RABBITMQ_URL")
	queueName := os.Getenv("QUEUE_NAME")

	metrics.Init()

	repo, err := storage.NewPostgresRepo(dbURL)
	if err != nil {
		log.Fatalf("Ошибка БД: %v", err)
	}

	producer, err := queue.NewProducer(amqpURL, queueName)
	if err != nil {
		log.Fatalf("Ошибка RabbitMQ: %v", err)
	}
	defer producer.Close()

	cryptoCollector := collector.NewCryptoCompare(apiKeyCrypto, []string{"BTC", "ETH"})
	finnhubCollector := collector.NewFinnhub(apiKeyFinnhub, []string{"AAPL", "TSLA", "NVDA"})

	// Один HTTP блок со всеми эндпоинтами
	go func() {
		http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte(`{"status":"ok"}`))
		})
		http.Handle("/metrics", promhttp.Handler())

		log.Println("HTTP сервер запущен на :8080")
		log.Fatal(http.ListenAndServe(":8080", nil))
	}()

	runCollect(cryptoCollector, repo, producer)
	runCollect(finnhubCollector, repo, producer)

	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		runCollect(cryptoCollector, repo, producer)
		runCollect(finnhubCollector, repo, producer)
	}
}

func runCollect(c interface {
	Fetch() ([]model.MarketData, error)
}, repo storage.Repository, producer *queue.Producer) {
	ctx := context.Background()

	data, err := c.Fetch()
	if err != nil {
		log.Printf("Ошибка сбора: %v", err)
		return
	}

	for _, d := range data {
		if err := repo.Save(ctx, d); err != nil {
			log.Printf("Ошибка сохранения %s: %v", d.Symbol, err)
			metrics.CollectError.WithLabelValues(d.Source).Inc()
			continue
		}

		if err := producer.Publish(ctx, d); err != nil {
			log.Printf("Ошибка очереди %s: %v", d.Symbol, err)
			continue
		}

		metrics.CollectSuccess.WithLabelValues(d.Source, d.Symbol).Inc()
		metrics.CurrentPrice.WithLabelValues(d.Source, d.Symbol).Set(d.Price)
		metrics.QueuePublished.WithLabelValues("market_data").Inc()

		log.Printf("✓ [%s] %s: $%.2f", d.Source, d.Symbol, d.Price)
	}
}
