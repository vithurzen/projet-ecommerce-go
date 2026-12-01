package orders

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"

	"ecommerce-go/internal/products"
)

type createOrderRequest struct {
	UserID int64 `json:"user_id"`
	Items  []struct {
		ProductID int64 `json:"product_id"`
		Quantity  int   `json:"quantity"`
	} `json:"items"`
}

type updateStatusRequest struct {
	Status       string `json:"status"`
	CancelReason string `json:"cancel_reason"`
}

func adminListOrdersHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		allOrders, err := ListAllOrders(db)
		if err != nil {
			http.Error(w, "Erreur serveur", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(allOrders)
	}
}

func adminCreateOrderHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var input createOrderRequest
		r.Body = http.MaxBytesReader(w, r.Body, 4096)
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, "JSON invalide", http.StatusBadRequest)
			return
		}

		var userCount int
		err := db.QueryRow("SELECT COUNT(*) FROM users WHERE id = ?", input.UserID).Scan(&userCount)
		if err != nil {
			http.Error(w, "Erreur serveur", http.StatusInternalServerError)
			return
		}
		if userCount == 0 {
			http.Error(w, "Utilisateur introuvable", http.StatusNotFound)
			return
		}

		items := []Item{}
		for _, line := range input.Items {
			if line.Quantity <= 0 {
				http.Error(w, "Quantité invalide", http.StatusBadRequest)
				return
			}

			product, err := products.GetProduct(db, line.ProductID)
			if errors.Is(err, products.ErrProductNotFound) {
				http.Error(w, "Produit introuvable", http.StatusNotFound)
				return
			}
			if err != nil {
				http.Error(w, "Erreur serveur", http.StatusInternalServerError)
				return
			}

			items = append(items, Item{
				ProductID:    product.ID,
				ProductName:  product.Name,
				UnitPriceTTC: float64(product.PriceTTCCents) / 100,
				Quantity:     line.Quantity,
			})
		}

		order, err := CreateOrder(db, input.UserID, StatusPending, items)
		if errors.Is(err, ErrNoItems) {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if err != nil {
			http.Error(w, "Erreur serveur", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(order)
	}
}

func adminUpdateStatusHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var input updateStatusRequest
		r.Body = http.MaxBytesReader(w, r.Body, 4096)
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, "JSON invalide", http.StatusBadRequest)
			return
		}

		order, err := UpdateStatus(db, r.PathValue("reference"), input.Status, input.CancelReason)

		switch {
		case errors.Is(err, ErrInvalidStatus), errors.Is(err, ErrReasonRequired):
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		case errors.Is(err, ErrOrderNotFound):
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		case err != nil:
			http.Error(w, "Erreur serveur", http.StatusInternalServerError)
			return
		}

		SendOrderEmail(db, order, "Mise à jour de votre commande "+order.Reference)

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(order)
	}
}
