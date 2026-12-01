package payment

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"

	"ecommerce-go/internal/auth"
	"ecommerce-go/internal/orders"
)

func RegisterRoutes(mux *http.ServeMux, db *sql.DB) {
	mux.HandleFunc("POST /api/cart/pay", payCartHandler(db))
}

func payCartHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := auth.ValidateSession(w, r, db)
		if !ok {
			return
		}

		var card Card
		r.Body = http.MaxBytesReader(w, r.Body, 4096)
		if err := json.NewDecoder(r.Body).Decode(&card); err != nil {
			http.Error(w, "JSON invalide", http.StatusBadRequest)
			return
		}

		receipt, err := PayCart(db, user.ID, card)
		if err != nil {
			writePaymentError(w, err)
			return
		}

		orders.SendOrderEmail(db, receipt.Order, "Confirmation de votre commande "+receipt.Order.Reference)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(receipt)
	}
}

func writePaymentError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrInvalidCardNumber),
		errors.Is(err, ErrInvalidExpiryDate),
		errors.Is(err, ErrExpiredCard),
		errors.Is(err, ErrInvalidCVC),
		errors.Is(err, ErrEmptyCart):
		http.Error(w, err.Error(), http.StatusBadRequest)
	default:
		http.Error(w, "Erreur serveur", http.StatusInternalServerError)
	}
}
