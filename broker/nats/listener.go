package nats

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	stan "github.com/nats-io/stan.go"
)

type MessageHandler func(map[string]any, *stan.Msg) error

type Listener struct {
	Subject        string
	QueueGroupName string
	Client         stan.Conn
	AckWait        time.Duration
	OnMessage      MessageHandler
}

func NewListener(client stan.Conn, subject string, queueGroupName string, handler MessageHandler) *Listener {
	return &Listener{Client: client, Subject: subject, QueueGroupName: queueGroupName, AckWait: time.Second, OnMessage: handler}
}

func (l *Listener) Listen(printLog ...bool) (stan.Subscription, error) {
	if l == nil || l.Client == nil {
		return nil, fmt.Errorf("client does not exist")
	}
	if l.OnMessage == nil {
		return nil, fmt.Errorf("message handler does not exist")
	}
	shouldLog := len(printLog) == 0 || printLog[0]
	return l.Client.QueueSubscribe(l.Subject, l.QueueGroupName, func(message *stan.Msg) {
		if shouldLog {
			log.Printf("Message received from %s/%s", l.Subject, l.QueueGroupName)
		}
		data, err := ParseMessage(message)
		if err != nil {
			return
		}
		if err := l.OnMessage(data, message); err == nil {
			_ = message.Ack()
		}
	}, stan.DeliverAllAvailable(), stan.SetManualAckMode(), stan.AckWait(l.AckWait), stan.StartAtTimeDelta(time.Second), stan.DurableName(l.QueueGroupName))
}

func ParseMessage(message *stan.Msg) (map[string]any, error) {
	var data map[string]any
	err := json.Unmarshal(message.Data, &data)
	return data, err
}
