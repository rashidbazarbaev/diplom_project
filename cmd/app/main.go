package main

import (
	"context"
	"diplom/internal/api"
	"diplom/internal/collector"
	"diplom/internal/metrics"
	"diplom/internal/model"
	"diplom/internal/queue"
	"diplom/internal/storage"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	apiKeyCrypto := os.Getenv("CRYPTOCOMPARE_API_KEY")
	apiKeyFinnhub := os.Getenv("FINNHUB_API_KEY")
	dbURL := os.Getenv("DATABASE_URL")
	amqpURL := os.Getenv("RABBITMQ_URL")
	queueName := os.Getenv("QUEUE_NAME")
	openRouterKey := os.Getenv("OPENROUTER_API_KEY")

	if os.Getenv("CONSUMER_ENABLED") != "false" {
		consumer, err := queue.NewConsumer(amqpURL, queueName, openRouterKey)
		if err != nil {
			log.Fatalf("Ошибка Consumer: %v", err)
		}
		defer consumer.Close()

		go func() {
			if err := consumer.Start(context.Background()); err != nil {
				log.Printf("Consumer остановлен: %v", err)
			}
		}()
	}

	metrics.Init()

	repo, err := storage.NewPostgresRepo(dbURL)
	if err != nil {
		log.Fatalf("Ошибка БД: %v", err)
	}

	producer, err := queue.NewProducer(amqpURL, queueName)
	if err != nil {
		log.Fatalf("Ошибка Producer: %v", err)
	}
	defer producer.Close()

	consumer, err := queue.NewConsumer(amqpURL, queueName, openRouterKey)
	if err != nil {
		log.Fatalf("Ошибка Consumer: %v", err)
	}
	defer consumer.Close()

	cryptoSymbols := strings.Split(os.Getenv("CRYPTO_SYMBOLS"), ",")
	stockSymbols := strings.Split(os.Getenv("STOCK_SYMBOLS"), ",")
	cryptoCollector := collector.NewCryptoCompare(apiKeyCrypto, cryptoSymbols)
	finnhubCollector := collector.NewFinnhub(apiKeyFinnhub, stockSymbols)

	h := api.NewHandler(repo, cryptoCollector, finnhubCollector)

	// HTTP сервер
	go func() {
		http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte(`{"status":"ok"}`))
		})
		http.Handle("/metrics", promhttp.Handler())
		http.HandleFunc("/api/v1/quotes", h.GetQuotes)
		http.HandleFunc("/api/v1/collect", h.TriggerCollect)

		log.Println("HTTP сервер запущен на :8080")
		log.Fatal(http.ListenAndServe(":8080", nil))
	}()

	// Consumer в горутине
	go func() {
		if err := consumer.Start(context.Background()); err != nil {
			log.Printf("Consumer остановлен: %v", err)
		}
	}()

	// Первый сбор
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
