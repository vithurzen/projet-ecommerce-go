package payment

import (
	"database/sql"
	"errors"
	"math/rand/v2"

	"ecommerce-go/internal/cart"
	"ecommerce-go/internal/orders"
)

var ErrEmptyCart = errors.New("le panier est vide")

type Receipt struct {
	BasketReference string       `json:"basket_reference"`
	Order           orders.Order `json:"order"`
}

func PayCart(db *sql.DB, userID int64, card Card) (Receipt, error) {
	if err := validateCard(card); err != nil {
		return Receipt{}, err
	}

	userCart, err := cart.GetCartByUserID(db, userID)
	if errors.Is(err, cart.ErrCartNotFound) {
		return Receipt{}, ErrEmptyCart
	}
	if err != nil {
		return Receipt{}, err
	}
	if len(userCart.Items) == 0 {
		return Receipt{}, ErrEmptyCart
	}

	basketReference := userCart.Reference
	if basketReference == "" {
		basketReference = newBasketReference()
	}

	order, err := orders.CreateOrder(db, userID, orders.StatusPaid, toOrderItems(userCart.Items))
	if err != nil {
		return Receipt{}, err
	}

	err = emptyCart(db, userCart.ID)
	if err != nil {
		return Receipt{}, err
	}

	return Receipt{BasketReference: basketReference, Order: order}, nil
}

func toOrderItems(cartItems []cart.CartItem) []orders.Item {
	orderItems := []orders.Item{}
	for _, cartItem := range cartItems {
		orderItems = append(orderItems, orders.Item{
			ProductID:    cartItem.Product.ID,
			ProductName:  cartItem.Product.Name,
			UnitPriceTTC: float64(cartItem.Product.PriceTTCCents) / 100,
			Quantity:     int(cartItem.Quantity),
		})
	}
	return orderItems
}

func emptyCart(db *sql.DB, cartID int64) error {
	_, err := db.Exec("DELETE FROM cart_items WHERE cart_id = ?", cartID)
	if err != nil {
		return err
	}

	_, err = db.Exec("UPDATE carts SET reference = ? WHERE id = ?", newBasketReference(), cartID)
	return err
}

func newBasketReference() string {
	const characters = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"

	reference := "BSK-"
	for range 6 {
		reference += string(characters[rand.IntN(len(characters))])
	}

	return reference
}
