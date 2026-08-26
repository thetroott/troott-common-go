package rabbitmq

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	amqp "github.com/rabbitmq/amqp091-go"
)

type MessageHandler func(context.Context, map[string]any, amqp.Delivery) error

type Consumer struct {
	Channel   *amqp.Channel
	Exchange  string
	QueueName string
	Router    string
	OnMessage MessageHandler
}

func NewConsumer(channel *amqp.Channel, exchange string, queueName string, router string, handler MessageHandler) *Consumer {
	return &Consumer{Channel: channel, Exchange: exchange, QueueName: queueName, Router: router, OnMessage: handler}
}

func (c *Consumer) Listen(ctx context.Context, printLog ...bool) error {
	if c == nil || c.Channel == nil {
		return fmt.Errorf("channel does not exist")
	}
	if c.OnMessage == nil {
		return fmt.Errorf("message handler does not exist")
	}
	if err := c.Channel.ExchangeDeclare(c.Exchange, "direct", true, false, false, false, nil); err != nil {
		return fmt.Errorf("assert exchange: %w", err)
	}
	queue, err := c.Channel.QueueDeclare(c.QueueName, true, false, false, false, nil)
	if err != nil {
		return fmt.Errorf("assert queue: %w", err)
	}
	if err := c.Channel.QueueBind(queue.Name, c.Router, c.Exchange, false, nil); err != nil {
		return fmt.Errorf("bind queue: %w", err)
	}
	messages, err := c.Channel.Consume(queue.Name, "", false, false, false, false, nil)
	if err != nil {
		return fmt.Errorf("consume queue: %w", err)
	}
	shouldLog := len(printLog) == 0 || printLog[0]
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case message, ok := <-messages:
				if !ok {
					return
				}
				if shouldLog {
					log.Printf("Message received from %s/%s", c.Exchange, c.QueueName)
				}
				var payload map[string]any
				if err := json.Unmarshal(message.Body, &payload); err != nil {
					_ = message.Nack(false, false)
					continue
				}
				if err := c.OnMessage(ctx, payload, message); err != nil {
					_ = message.Nack(false, true)
					continue
				}
				_ = message.Ack(false)
			}
		}
	}()
	return nil
}

func ParseMessage(message amqp.Delivery) (map[string]any, error) {
	var data map[string]any
	err := json.Unmarshal(message.Body, &data)
	return data, err
}
