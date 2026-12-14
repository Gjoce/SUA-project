package log

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

const (
	Exchange   = "library.logs"
	Queue      = "logs"
	RoutingKey = "log"
)

type publisher struct {
	url     string
	entries chan Entry
}

func newPublisher(url string) *publisher {
	p := &publisher{url: url, entries: make(chan Entry, 1000)}
	go p.run()

	return p
}

func (p *publisher) publish(e Entry) {
	select {
	case p.entries <- e:
	default:
	}
}

func (p *publisher) run() {
	var conn *amqp.Connection
	var ch *amqp.Channel
	var retryAt time.Time

	for e := range p.entries {
		if ch == nil || ch.IsClosed() {
			if time.Now().Before(retryAt) {
				continue
			}

			var err error
			conn, ch, err = Connect(p.url)
			if err != nil {
				fmt.Fprintf(os.Stderr, "rabbitmq unavailable, logs only on stdout: %v\n", err)
				retryAt = time.Now().Add(5 * time.Second)

				continue
			}
		}

		body, _ := json.Marshal(e)
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		err := ch.PublishWithContext(ctx, Exchange, RoutingKey, false, false, amqp.Publishing{
			ContentType:   "application/json",
			DeliveryMode:  amqp.Persistent,
			Timestamp:     e.Timestamp,
			CorrelationId: e.CorrelationID,
			AppId:         e.Service,
			Body:          body,
		})
		cancel()
		if err != nil {
			fmt.Fprintf(os.Stderr, "publish log: %v\n", err)
			conn.Close()
			ch = nil
		}
	}
}

func Connect(url string) (*amqp.Connection, *amqp.Channel, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, nil, err
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()

		return nil, nil, err
	}

	if err := ch.ExchangeDeclare(Exchange, amqp.ExchangeDirect, true, false, false, false, nil); err != nil {
		conn.Close()

		return nil, nil, err
	}
	if _, err := ch.QueueDeclare(Queue, true, false, false, false, nil); err != nil {
		conn.Close()

		return nil, nil, err
	}
	if err := ch.QueueBind(Queue, RoutingKey, Exchange, false, nil); err != nil {
		conn.Close()

		return nil, nil, err
	}

	return conn, ch, nil
}
