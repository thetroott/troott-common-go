package nats

import (
	"encoding/json"
	"fmt"
	"log"

	stan "github.com/nats-io/stan.go"
)

type Publisher struct {
	Subject string
	Client  stan.Conn
}

func NewPublisher(client stan.Conn, subject string) *Publisher {
	return &Publisher{Client: client, Subject: subject}
}

func (p *Publisher) Publish(data any, printLog ...bool) error {
	if p == nil || p.Client == nil {
		return fmt.Errorf("client does not exist")
	}
	payload, err := json.Marshal(data)
	if err != nil {
		return err
	}
	completed := make(chan error, 1)
	_, err = p.Client.PublishAsync(p.Subject, payload, func(_ string, err error) { completed <- err })
	if err != nil {
		return err
	}
	if err := <-completed; err != nil {
		return err
	}
	if len(printLog) == 0 || printLog[0] {
		log.Printf("Event published to channel %s", p.Subject)
	}
	return nil
}
