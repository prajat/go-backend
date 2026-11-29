package order

import (
	"errors"
	"time"
)

var (
	ErrCustomerRequired = errors.New("customer is mandatory")
	ErrNotFound         = errors.New("order not found")
)

type Status string

const StatusPending Status = "pending"

type Order struct {
	ID         string    `json:"id"`
	Status     Status    `json:"status"`
	CustomerID string    `json:"customer_id"`
	CreatedAt  time.Time `json:"created_at"`
}

type PlaceOrderRequest struct {
	CustomerID string `json:"customer_id"`
	// Products, Item
}
