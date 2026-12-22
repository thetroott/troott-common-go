package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/twmb/franz-go/pkg/kgo"
)

type Producer struct {
	Client *kgo.Client
	Topic  string
}

func NewProducer(client *kgo.Client, topic string) *Producer {
	return &Producer{Client: client, Topic: topic}
}

func (p *Producer) Publish(data any, printLog ...bool) error {
	return p.PublishContext(context.Background(), data, printLog...)
}

func (p *Producer) PublishContext(ctx context.Context, data any, printLog ...bool) error {
	return p.PublishKey(ctx, "", data, printLog...)
}

// PublishKey pins the record to a partition by key so records sharing a key
// (a tenant or customer) are consumed in the order they were produced.
func (p *Producer) PublishKey(ctx context.Context, key string, data any, printLog ...bool) error {
	if p == nil || p.Client == nil {
		return fmt.Errorf("client does not exist")
	}
	body, err := json.Marshal(data)
	if err != nil {
		return err
	}
	record := &kgo.Record{Topic: p.Topic, Value: body}
	if key != "" {
		record.Key = []byte(key)
	}
	results := p.Client.ProduceSync(ctx, record)
	if err := results.FirstErr(); err != nil {
		return fmt.Errorf("publish message: %w", err)
	}
	if len(printLog) == 0 || printLog[0] {
		sent := results[0].Record
		log.Printf("Message sent to %s/%d at offset %d", p.Topic, sent.Partition, sent.Offset)
	}
	return nil
}

// Close flushes any buffered records before shutting the client down.
func (p *Producer) Close() {
	if p == nil || p.Client == nil {
		return
	}
	p.Client.Close()
}
