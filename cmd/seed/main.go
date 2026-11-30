package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"ecommerce-go/internal/database"
	"ecommerce-go/internal/products"
)

// Ce catalogue est partagé par toute l'équipe.
// Les prix sont exprimés en centimes (2500 = 25,00 EUR).
var catalogue = []products.Product{
	{
		Name:          "Clavier USB",
		Description:   "Clavier filaire AZERTY pour ordinateur",
		Category:      "Informatique",
		PriceHTCents:  2500,
		PriceTTCCents: 3000,
	},
	{
		Name:          "Souris sans fil",
		Description:   "Souris optique Bluetooth ergonomique",
		Category:      "Informatique",
		PriceHTCents:  1500,
		PriceTTCCents: 1800,
	},
	{
		Name:          "Casque audio",
		Description:   "Casque audio avec microphone integre",
		Category:      "Audio",
		PriceHTCents:  4000,
		PriceTTCCents: 4800,
	},
	{
		Name:          "Webcam HD",
		Description:   "Webcam 1080p avec microphone",
		Category:      "Informatique",
		PriceHTCents:  3500,
		PriceTTCCents: 4200,
	},
	{
		Name:          "Hub USB-C",
		Description:   "Adaptateur USB-C avec quatre ports USB",
		Category:      "Accessoires",
		PriceHTCents:  2000,
		PriceTTCCents: 2400,
	},
	{
		Name:          "Support ordinateur portable",
		Description:   "Support reglable pour ordinateur portable",
		Category:      "Accessoires",
		PriceHTCents:  3000,
		PriceTTCCents: 3600,
	},
}

func main() {
	if os.Getenv("APP_ENV") != "development" {
		log.Fatal("seed reserve au developpement : utiliser APP_ENV=development")
	}

	// Utilise la meme base de donnees que le serveur.
	db, err := database.Open()
	if err != nil {
		log.Fatalf("ouverture SQLite : %v", err)
	}
	defer db.Close()

	if err := database.InitSchema(db); err != nil {
		log.Fatalf("schema principal : %v", err)
	}
	if err := products.InitSchema(db); err != nil {
		log.Fatalf("schema produits : %v", err)
	}

	ajoutes, ignores := 0, 0
	for _, p := range catalogue {
		var existingID int64
		err := db.QueryRow("SELECT id FROM products WHERE name = ? LIMIT 1", p.Name).Scan(&existingID)
		switch {
		case err == nil:
			fmt.Printf("Deja present : %s (ID %d)\n", p.Name, existingID)
			ignores++
			continue
		case err != sql.ErrNoRows:
			log.Fatalf("verification de %q : %v", p.Name, err)
		}

		created, err := products.CreateProduct(db, p)
		if err != nil {
			log.Fatalf("creation de %q : %v", p.Name, err)
		}
		fmt.Printf("Ajoute : %s (ID %d, reference %s)\n", created.Name, created.ID, created.Reference)
		ajoutes++
	}

	fmt.Printf("\nSeed termine : %d produit(s) ajoute(s), %d deja present(s).\n", ajoutes, ignores)
}
