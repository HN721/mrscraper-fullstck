package worker

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"order-services/internal/repository"
	"order-services/internal/service"
	"order-services/internal/transport/messaging"
)

type Worker struct {
	repo repository.OrderRepository
	svc  service.OrderService
	mq   *messaging.RabbitMQ
}

func NewWorker(repo repository.OrderRepository, svc service.OrderService, mq *messaging.RabbitMQ) *Worker {
	return &Worker{repo: repo, svc: svc, mq: mq}
}

func (w *Worker) Start(ctx context.Context) error {
	msgs, err := w.mq.Consume("orders_processor_queue", "order.created")
	if err != nil {
		return err
	}
	go func() {
		for d := range msgs {
			// ack after processing
			var m map[string]interface{}
			if err := json.Unmarshal(d.Body, &m); err != nil {
				d.Nack(false, false)
				continue
			}
			orderId, ok := m["orderId"].(string)
			if !ok {
				d.Nack(false, false)
				continue
			}
			log.Printf("Received order.created for %s", orderId)
			// process with retry
			attempts := 0
			for {
				attempts++
				if err := w.svc.ProcessOrderBackground(context.Background(), orderId); err == nil {
					d.Ack(false)
					break
				}
				if attempts >= 5 {
					log.Printf("failed processing order %s after retries", orderId)
					d.Ack(false) // ack to avoid infinite retry in queue; we persisted FAILED internally
					break
				}
				time.Sleep(500 * time.Millisecond)
			}
		}
	}()
	return nil
}
