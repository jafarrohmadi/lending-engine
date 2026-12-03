package view

import "time"

type PaymentView struct {
	ID                string
	Status            string
	Amount            string
	CurrencyCode      string
	IdempotencyKey    string
	PaymentMethod     string
	PaymentChannel    string
	ExternalReference string
	Metadata          map[string]interface{}
	CreatedAt         time.Time
}
