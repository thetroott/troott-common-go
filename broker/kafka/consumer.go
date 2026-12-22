package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/twmb/franz-go/pkg/kgo"
)

type MessageHandler func(context.Context, map[string]any, *kgo.Record) error

// Consumer reads the topic its client subscribed to. Topic and GroupID label the
// logs; the caller owns the client and dials it with kgo.ConsumerGroup,
// kgo.ConsumeTopics, and kgo.DisableAutoCommit, because Listen commits the offset
// itself once the handler succeeds.
type Consumer struct {
	Client    *kgo.Client
	Topic     string
	GroupID   string
	OnMessage MessageHandler
}

func NewConsumer(client *kgo.Client, topic string, groupID string, handler MessageHandler) *Consumer {
	return &Consumer{Client: client, Topic: topic, GroupID: groupID, OnMessage: handler}
}

func (c *Consumer) Listen(ctx context.Context, printLog ...bool) error {
	if c == nil || c.Client == nil {
		return fmt.Errorf("client does not exist")
	}
	if c.OnMessage == nil {
		return fmt.Errorf("message handler does not exist")
	}
	shouldLog := len(printLog) == 0 || printLog[0]

	go func() {
		for {
			fetches := c.Client.PollFetches(ctx)
			if fetches.IsClientClosed() || ctx.Err() != nil {
				return
			}
			fetches.EachError(func(topic string, partition int32, err error) {
				log.Printf("Consumer error on %s/%d: %v", topic, partition, err)
			})
			fetches.EachPartition(func(partition kgo.FetchTopicPartition) {
				// committable is the newest record cleared for commit. Committing it
				// covers every earlier record on the partition in one request, and
				// stopping at a failure keeps the offset behind that record.
				var committable *kgo.Record
				for _, record := range partition.Records {
					if shouldLog {
						log.Printf("Message received from %s/%s", c.Topic, c.GroupID)
					}
					var payload map[string]any
					if err := json.Unmarshal(record.Value, &payload); err != nil {
						// A malformed payload never parses on redelivery, so it is dropped.
						committable = record
						continue
					}
					if err := c.OnMessage(ctx, payload, record); err != nil {
						// The record is redelivered after a rebalance or restart.
						break
					}
					committable = record
				}
				if committable != nil {
					c.commit(ctx, committable)
				}
			})
		}
	}()
	return nil
}

func (c *Consumer) Close() {
	if c == nil || c.Client == nil {
		return
	}
	c.Client.Close()
}

func (c *Consumer) commit(ctx context.Context, record *kgo.Record) {
	if err := c.Client.CommitRecords(ctx, record); err != nil {
		log.Printf("Commit error on %s/%s: %v", c.Topic, c.GroupID, err)
	}
}

func ParseMessage(record *kgo.Record) (map[string]any, error) {
	var data map[string]any
	err := json.Unmarshal(record.Value, &data)
	return data, err
}
