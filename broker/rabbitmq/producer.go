package rabbitmq

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Producer struct {
	Channel   *amqp.Channel
	Exchange  string
	QueueName string
	Router    string
}

func NewProducer(channel *amqp.Channel, exchange string, router string) *Producer {
	return &Producer{Channel: channel, Exchange: exchange, Router: router}
}

func (p *Producer) Publish(data any, printLog ...bool) error {
	return p.PublishContext(context.Background(), data, printLog...)
}

func (p *Producer) PublishContext(ctx context.Context, data any, printLog ...bool) error {
	if p == nil || p.Channel == nil {
		return fmt.Errorf("channel does not exist")
	}
	body, err := json.Marshal(data)
	if err != nil {
		return err
	}
	if err := p.Channel.ExchangeDeclare(p.Exchange, "direct", true, false, false, false, nil); err != nil {
		return fmt.Errorf("assert exchange: %w", err)
	}
	if err := p.Channel.PublishWithContext(ctx, p.Exchange, p.Router, false, false, amqp.Publishing{
		ContentType: "application/json", DeliveryMode: amqp.Persistent, Body: body,
	}); err != nil {
		return fmt.Errorf("publish message: %w", err)
	}
	if len(printLog) == 0 || printLog[0] {
		log.Printf("Message sent to %s", p.Exchange)
	}
	return nil
}
