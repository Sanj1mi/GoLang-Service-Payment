package payment

import (
	"time"

	"github.com/google/uuid"
)

/*
describes structures (like dto)
*/

type OrderStatus string

const (
	Waiting OrderStatus = "WAITING"
	Paid    OrderStatus = "PAID"
	Failed  OrderStatus = "FAILED"
)

type PaymentEvent struct {
	OrderID     uuid.UUID   `json:"orderId"`
	UserID      uuid.UUID   `json:"userId"`
	OrderStatus OrderStatus `json:"orderStatus"`
	TotalPrice  float64     `json:"totalPrice"`
	CreatedAt   time.Time   `json:"createdAt"`
}
