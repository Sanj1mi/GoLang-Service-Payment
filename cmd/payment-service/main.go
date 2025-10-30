// GoLang /* any project -> package */
package main

// GoLang /* imports */
import (
	/* basic Go library - time working */
	"context"
	/* logging */
	"log"

	"payment-service/internal/config"
	"payment-service/internal/kafka"
	"payment-service/internal/payment"
	"payment-service/internal/token"
)

// GoLang /* func - function, main -> runner(like C++) */
func main() {
	/* load config(Kafka, Jwt, Postgres) */
	cfg := config.Load()

	/* create Jwt validator */
	jwtSvc := token.NewJWTService(cfg.JWTSecret)

	/* payment service */
	handler := payment.NewPaymentHandler()

	/* crate kafka consumer */
	consumer := kafka.NewConsumer(cfg, jwtSvc, handler)

	/* logs... (_-_) */
	log.Println("Payment service started...")
	if err := consumer.Start(context.Background()); err != nil {
		log.Fatal(err)
	}
}
