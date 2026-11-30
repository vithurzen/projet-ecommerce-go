package orders

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"ecommerce-go/internal/auth"
)

// Enregistrer les routes des commandes
func RegisterRoutes(mux *http.ServeMux, db *sql.DB) {

	// Liste des commandes : connexion obligatoire
	mux.Handle(
		"GET /api/users/{userID}/orders",
		auth.RequireAuth(db, listOrdersHandler(db)),
	)

	// Détail d'une commande : connexion obligatoire
	mux.Handle(
		"GET /api/users/{userID}/orders/{reference}",
		auth.RequireAuth(db, getOrderHandler(db)),
	)

	mux.Handle("GET /api/admin/orders", auth.RequireAdmin(db, adminListOrdersHandler(db)))
	mux.Handle("POST /api/admin/orders", auth.RequireAdmin(db, adminCreateOrderHandler(db)))
	mux.Handle("PATCH /api/admin/orders/{reference}", auth.RequireAdmin(db, adminUpdateStatusHandler(db)))
}

// Vérifier que l'utilisateur demande ses propres commandes
func checkOrderOwner(
	w http.ResponseWriter,
	r *http.Request,
) (int64, bool) {

	// 1. Récupérer le client connecté depuis son token
	user, ok := auth.UserFromContext(r)

	if !ok {
		http.Error(
			w,
			"Non authentifie",
			http.StatusUnauthorized,
		)
		return 0, false
	}

	// 2. Récupérer l'identifiant demandé dans l'URL
	userID, err := strconv.ParseInt(
		r.PathValue("userID"),
		10,
		64,
	)

	if err != nil || userID <= 0 {
		http.Error(
			w,
			"Identifiant utilisateur invalide",
			http.StatusBadRequest,
		)
		return 0, false
	}

	// 3. Vérifier que les deux identifiants correspondent
	if user.ID != userID {
		http.Error(
			w,
			"Acces interdit : ce ne sont pas vos commandes",
			http.StatusForbidden,
		)
		return 0, false
	}

	return userID, true
}

// GET /api/users/{userID}/orders
func listOrdersHandler(db *sql.DB) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		// Vérifier que le client est le propriétaire
		userID, ok := checkOrderOwner(w, r)

		if !ok {
			return
		}

		// Récupérer ses commandes
		userOrders, err := ListOrders(db, userID)

		if err != nil {
			http.Error(
				w,
				"Erreur serveur",
				http.StatusInternalServerError,
			)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(userOrders)
	}
}

// GET /api/users/{userID}/orders/{reference}
func getOrderHandler(db *sql.DB) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		// Vérifier que le client est le propriétaire
		userID, ok := checkOrderOwner(w, r)

		if !ok {
			return
		}

		// Récupérer la commande
		order, err := GetOrder(
			db,
			userID,
			r.PathValue("reference"),
		)

		if errors.Is(err, ErrOrderNotFound) {
			http.Error(
				w,
				"Commande introuvable",
				http.StatusNotFound,
			)
			return
		}

		if err != nil {
			http.Error(
				w,
				"Erreur serveur",
				http.StatusInternalServerError,
			)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(order)
	}
}
