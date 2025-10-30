package payment

import (
	"log"
)

/*
	main logic of payment (&-&)
*/

type PaymentHandler struct{}

func NewPaymentHandler() *PaymentHandler {
	return &PaymentHandler{}
}

/* process event (update DB or return error) */

func (h *PaymentHandler) ProcessEvent(event PaymentEvent) error {

	log.Printf("✅ Processing payment %s for user %s -> status: %s, total: %.2f\n",
		event.OrderID, event.UserID, event.OrderStatus, event.TotalPrice)
	return nil
}
