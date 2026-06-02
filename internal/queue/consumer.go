package queue

import (
	"bytes"
	"context"
	"diplom/internal/model"
	"diplom/internal/storage"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Consumer struct {
	conn          *amqp.Connection
	channel       *amqp.Channel
	queue         string
	openRouterKey string
	client        *http.Client
	repo          storage.Repository
}

func NewConsumer(amqpURL, queueName, openRouterKey string, repo storage.Repository) (*Consumer, error) {
	conn, err := amqp.Dial(amqpURL)
	if err != nil {
		return nil, fmt.Errorf("consumer: connect: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		return nil, fmt.Errorf("consumer: channel: %w", err)
	}

	_, err = ch.QueueDeclare(queueName, true, false, false, false, nil)
	if err != nil {
		return nil, fmt.Errorf("consumer: declare queue: %w", err)
	}

	log.Printf("Consumer подключён к очереди: %s", queueName)

	return &Consumer{
		conn:          conn,
		channel:       ch,
		queue:         queueName,
		openRouterKey: openRouterKey,
		client:        &http.Client{Timeout: 30 * time.Second},
		repo:          repo,
	}, nil
}

func (c *Consumer) Start(ctx context.Context) error {
	msgs, err := c.channel.Consume(
		c.queue,
		"",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("consumer: consume: %w", err)
	}

	log.Println("Consumer запущен, ожидаю сообщения...")

	for {
		select {
		case <-ctx.Done():
			return nil
		case msg, ok := <-msgs:
			if !ok {
				return fmt.Errorf("consumer: канал закрыт")
			}
			c.processMessage(msg.Body)
		}
	}
}

func (c *Consumer) processMessage(body []byte) {
	var data model.MarketData
	if err := json.Unmarshal(body, &data); err != nil {
		log.Printf("consumer: decode error: %v", err)
		return
	}

	log.Printf("consumer: получено %s: $%.2f", data.Symbol, data.Price)

	time.Sleep(3 * time.Second)

	analysisText, err := c.analyzeWithOpenRouter(data)
	if err != nil {
		log.Printf("consumer: openrouter error: %v", err)
		return
	}

	log.Printf("consumer: анализ %s:\n%s", data.Symbol, analysisText)

	// Сохраняем анализ в БД
	err = c.repo.SaveAnalysis(context.Background(), model.Analysis{
		Symbol:   data.Symbol,
		Source:   data.Source,
		Price:    data.Price,
		Analysis: analysisText,
	})
	if err != nil {
		log.Printf("consumer: save analysis error: %v", err)
	} else {
		log.Printf("consumer: анализ %s сохранён в БД", data.Symbol)
	}
}

func (c *Consumer) analyzeWithOpenRouter(data model.MarketData) (string, error) {
	prompt := fmt.Sprintf(
		`Ты финансовый аналитик. Дай краткий анализ (2-3 предложения) следующих рыночных данных:
Актив: %s
Источник: %s
Цена: $%.2f
Изменение за 24ч: %.2f%%
Максимум за 24ч: $%.2f
Минимум за 24ч: $%.2f
Объём за 24ч: %.2f`,
		data.Symbol, data.Source, data.Price,
		data.Change24h, data.High24h, data.Low24h, data.Volume24h,
	)

	reqBody := map[string]interface{}{
		"model": "openrouter/owl-alpha",
		"messages": []map[string]string{
			{"role": "user", "content": prompt},
		},
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("openrouter: marshal: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost,
		"https://openrouter.ai/api/v1/chat/completions",
		bytes.NewBuffer(bodyBytes),
	)
	if err != nil {
		return "", fmt.Errorf("openrouter: build request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.openRouterKey)

	resp, err := c.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("openrouter: request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("openrouter: status %d", resp.StatusCode)
	}

	var result struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("openrouter: decode: %w", err)
	}

	if len(result.Choices) == 0 {
		return "", fmt.Errorf("openrouter: пустой ответ")
	}

	return result.Choices[0].Message.Content, nil
}

func (c *Consumer) Close() {
	c.channel.Close()
	c.conn.Close()
}
