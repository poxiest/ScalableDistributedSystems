package models

import "time"

// Item represents an item in an order
type Item struct {
	ProductID int32 `json:"product_id"`
	Quantity  int   `json:"quantity"`
	Price     float64 `json:"price"`
}

// Order represents an order entity
type Order struct {
	OrderID    string    `json:"order_id"`
	CustomerID int       `json:"customer_id"`
	Status     string    `json:"status"`
	Items      []Item    `json:"items"`
	CreatedAt  time.Time `json:"created_at"`
}

// OrderRequest represents the incoming order request
type OrderRequest struct {
	CustomerID int    `json:"customer_id"`
	Items      []Item `json:"items"`
}