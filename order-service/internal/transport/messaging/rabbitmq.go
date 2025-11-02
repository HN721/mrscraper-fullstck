package messaging

import (
	"encoding/json"

	"github.com/streadway/amqp"
)

type RabbitMQ struct {
	conn    *amqp.Connection
	channel *amqp.Channel
}

func NewRabbitMQ(url string) (*RabbitMQ, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, err
	}
	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, err
	}
	// declare exchange durable
	if err := ch.ExchangeDeclare("orders", "topic", true, false, false, false, nil); err != nil {
		ch.Close()
		conn.Close()
		return nil, err
	}
	return &RabbitMQ{conn: conn, channel: ch}, nil
}

func (r *RabbitMQ) Publish(routingKey string, body interface{}) error {
	b, err := json.Marshal(body)
	if err != nil {
		return err
	}
	return r.channel.Publish(
		"orders", routingKey,
		false, false,
		amqp.Publishing{
			ContentType:  "application/json",
			Body:         b,
			DeliveryMode: amqp.Persistent,
		},
	)
}

func (r *RabbitMQ) Consume(queueName, bindingKey string) (<-chan amqp.Delivery, error) {
	ch := r.channel
	q, err := ch.QueueDeclare(
		queueName, true, false, false, false, nil,
	)
	if err != nil {
		return nil, err
	}

	if err := ch.QueueBind(q.Name, bindingKey, "orders", false, nil); err != nil {
		return nil, err
	}
	msgs, err := ch.Consume(q.Name, "", false, false, false, false, nil)
	if err != nil {
		return nil, err
	}
	return msgs, nil
}

func (r *RabbitMQ) Close() {
	r.channel.Close()
	r.conn.Close()
}
