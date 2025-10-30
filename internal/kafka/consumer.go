package kafka

import (
	"context"
	"encoding/json"
	"log"

	"payment-service/internal/config"
	"payment-service/internal/payment"
	"payment-service/internal/token"

	"github.com/segmentio/kafka-go"
)

/*
	all kafka logic
	topic -> token -> processing ->event
*/

type Consumer struct {
	cfg          *config.Config
	jwtService   *token.JWTService
	paymentLogic *payment.PaymentHandler
}

func NewConsumer(cfg *config.Config, jwtSvc *token.JWTService, handler *payment.PaymentHandler) *Consumer {
	return &Consumer{
		cfg:          cfg,
		jwtService:   jwtSvc,
		paymentLogic: handler,
	}
}

func (c *Consumer) Start(ctx context.Context) error {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers: []string{c.cfg.KafkaBrokers},
		Topic:   c.cfg.KafkaTopic,
		GroupID: c.cfg.GroupID,
	})
	defer r.Close()

	log.Println("Kafka consumer started...")

	for {
		msg, err := r.ReadMessage(ctx)
		if err != nil {
			log.Println("Kafka read error:", err)
			continue
		}

		var event payment.PaymentEvent
		if err := json.Unmarshal(msg.Value, &event); err != nil {
			log.Println("Invalid JSON:", err)
			continue
		}

		// проверка токена (если приходит вместе с событием)
		// c.jwtService.IsTokenValid(...)

		if err := c.paymentLogic.ProcessEvent(event); err != nil {
			log.Println("Failed to process event:", err)
		}
	}
}
