package inventory

import "time"

type Inventory struct {
	ProductID string    `json:"product_id"`
	Stock     int64     `json:"stock"`
	Reserved  int64     `json:"reserved"`
	UpdatedAt time.Time `json:"updated_at"`
}
