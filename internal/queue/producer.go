package queue

import (
	"context"
	"diplom/internal/model"
	"encoding/json"
	"fmt"
	"log"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Producer struct {
	conn    *amqp.Connection
	channel *amqp.Channel
	queue   string
}

func NewProducer(amqpURL string, queueName string) (*Producer, error) {
	conn, err := amqp.Dial(amqpURL)
	if err != nil {
		return nil, fmt.Errorf("rabbitmq: connect: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		return nil, fmt.Errorf("rabbitmq: channel: %w", err)
	}

	_, err = ch.QueueDeclare(
		queueName,
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("rabbitmq: declare queue: %w", err)
	}

	log.Printf("RabbitMQ подключён, очередь: %s", queueName)

	return &Producer{
		conn:    conn,
		channel: ch,
		queue:   queueName,
	}, nil
}

func (p *Producer) Publish(ctx context.Context, data model.MarketData) error {
	body, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("rabbitmq: marshal: %w", err)
	}

	err = p.channel.PublishWithContext(ctx,
		"",
		p.queue,
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)
	if err != nil {
		return fmt.Errorf("rabbitmq: publish: %w", err)
	}

	return nil
}

func (p *Producer) Close() {
	p.channel.Close()
	p.conn.Close()
}
