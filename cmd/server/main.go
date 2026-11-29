package main

import (
	"encoding/json"
	"log"
	"net/http"

	"ecommerce-go/internal/auth"
	"ecommerce-go/internal/cart"
	"ecommerce-go/internal/database"
	"ecommerce-go/internal/orders"
	"ecommerce-go/internal/payment"
	"ecommerce-go/internal/products"
	"ecommerce-go/internal/users"
)

func main() {

	// Connexion à SQLite
	db, err := database.Open()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := database.InitSchema(db); err != nil {
		log.Fatal("Erreur initialisation de la base :", err)
	}

	log.Println("Table users prête")

	if err := products.InitSchema(db); err != nil {
		log.Fatal("Erreur initialisation de la table products :", err)
	}

	if err := cart.InitSchema(db); err != nil {
		log.Fatal("Erreur initialisation des tables du panier :", err)
	}

	// Routeur HTTP
	mux := http.NewServeMux()
	auth.RegisterRoutes(mux, db)
	auth.RegisterLoginRoutes(mux, db)
	orders.RegisterRoutes(mux, db)
	products.RegisterRoutes(mux, db)
	cart.RegisterRoutes(mux, db)
	payment.RegisterRoutes(mux, db)
	auth.RegisterPasswordResetRoutes(mux, db)
	users.RegisterRoutes(mux, db)
	auth.RegisterLogoutRoutes(mux, db)

	// Route de test
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {

		if err := db.PingContext(r.Context()); err != nil {
			http.Error(w, "Database unavailable", http.StatusServiceUnavailable)
			return
		}

		w.Header().Set("Content-Type", "application/json")

		json.NewEncoder(w).Encode(map[string]string{
			"status":   "ok",
			"database": "connected",
		})
	})

	log.Println("Serveur démarré sur le port 8080")

	log.Fatal(http.ListenAndServe(":8080", mux))
}
