package cart

import (
	"math/rand/v2"

	"ecommerce-go/internal/products"
)

type Cart struct {
	ID            int64      `json:"id,omitempty"`
	UserID        int64      `json:"user_id"`
	Reference     string     `json:"reference,omitempty"`
	Items         []CartItem `json:"items"`
	TotalTTCCents int64      `json:"total_ttc_cents"`
}

type CartItem struct {
	Product  products.Product `json:"product"`
	Quantity int64            `json:"quantity"`
}

func NewReference() string {
	const characters = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"

	reference := "BSK-"
	for range 6 {
		reference += string(characters[rand.IntN(len(characters))])
	}

	return reference
}
