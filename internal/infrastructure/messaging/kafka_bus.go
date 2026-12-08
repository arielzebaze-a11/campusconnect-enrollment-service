package messaging

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"
)

type EventPublisher interface {
	Publish(ctx context.Context, topic, key string, payload any) error
}

type KafkaBus struct {
	writer *kafka.Writer
}

func NewKafkaBus(brokers []string) *KafkaBus {
	return &KafkaBus{
		writer: &kafka.Writer{
			Addr:         kafka.TCP(brokers...),
			Balancer:     &kafka.LeastBytes{},
			RequiredAcks: kafka.RequireOne,
			Async:        false,
		},
	}
}

func (k *KafkaBus) Publish(ctx context.Context, topic, key string, payload any) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	return k.writer.WriteMessages(ctx, kafka.Message{
		Topic: topic,
		Key:   []byte(key),
		Value: data,
		Time:  time.Now().UTC(),
	})
}

type PaymentCompletedEvent struct {
	EventID      uuid.UUID `json:"eventId"`
	EnrollmentID uuid.UUID `json:"enrollmentId"`
	Status       string    `json:"status"`
}

func StartPaymentConsumer(ctx context.Context, brokers []string, handler func(ctx context.Context, eventID, enrollmentID uuid.UUID) error) {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  brokers,
		Topic:    "payment.completed",
		GroupID:  "enrollment-service-group",
		MinBytes: 1,
		MaxBytes: 10e6,
	})

	go func() {
		defer reader.Close()
		for {
			msg, err := reader.ReadMessage(ctx)
			if err != nil {
				if ctx.Err() != nil {
					return
				}
				log.Printf("[Kafka] Erreur lecture payment.completed: %v", err)
				time.Sleep(2 * time.Second)
				continue
			}
			var evt PaymentCompletedEvent
			if err := json.Unmarshal(msg.Value, &evt); err != nil {
				log.Printf("[Kafka] Message JSON invalide: %v", err)
				continue
			}
			if evt.Status == "PAID" {
				if err := handler(ctx, evt.EventID, evt.EnrollmentID); err != nil {
					log.Printf("[Kafka] Échec traitement paiement %s: %v", evt.EnrollmentID, err)
				}
			}
		}
	}()
}