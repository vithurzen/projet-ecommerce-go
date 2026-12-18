package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"ecommerce-go/internal/database"
	"ecommerce-go/internal/orders"
	"ecommerce-go/internal/products"

	"golang.org/x/crypto/bcrypt"
)

// Les prix sont exprimés en centimes (2500 = 25,00 EUR).
var catalogue = []products.Product{
	{Name: "Pistolet à eau tactique", Description: "Réservoir 500 ml, portée 8 mètres, aucune trace", Category: "Armurerie", PriceHTCents: 1250, PriceTTCCents: 1500},
	{Name: "Grenade", Description: "Fruit de saison, à dégoupiller avec une cuillère", Category: "Armurerie", PriceHTCents: 150, PriceTTCCents: 180},
	{Name: "Bazooka à confettis", Description: "Explosion de couleurs garantie, aucun blessé", Category: "Armurerie", PriceHTCents: 1800, PriceTTCCents: 2160},
	{Name: "Couteau à beurre", Description: "Lame redoutable contre le beurre doux", Category: "Armurerie", PriceHTCents: 300, PriceTTCCents: 360},
	{Name: "Herbe de Provence", Description: "Sachet de 10 g, odeur reconnaissable entre mille", Category: "Herboristerie", PriceHTCents: 500, PriceTTCCents: 600},
	{Name: "Champignons magiques", Description: "Champignons de Paris, la magie opère à la poêle", Category: "Herboristerie", PriceHTCents: 400, PriceTTCCents: 480},
	{Name: "Thé de contrebande", Description: "Earl Grey importé sans passer par Londres", Category: "Herboristerie", PriceHTCents: 700, PriceTTCCents: 840},
	{Name: "Poudre blanche", Description: "Sucre glace 1 kg, pureté garantie", Category: "Épicerie fine", PriceHTCents: 250, PriceTTCCents: 300},
	{Name: "Space cake", Description: "Gâteau en forme de fusée, saveur vanille", Category: "Épicerie fine", PriceHTCents: 800, PriceTTCCents: 960},
	{Name: "Billets en chocolat", Description: "Liasse de billets en chocolat au lait, valeur gourmande", Category: "Épicerie fine", PriceHTCents: 800, PriceTTCCents: 960},
	{Name: "Cagoule en laine", Description: "Idéale pour le ski et les sorties discrètes", Category: "Équipement", PriceHTCents: 2000, PriceTTCCents: 2400},
	{Name: "Valise à double fond", Description: "Accessoire de magicien, le lapin n'est pas fourni", Category: "Équipement", PriceHTCents: 5000, PriceTTCCents: 6000},
	{Name: "Gants sans empreintes", Description: "Gants de vaisselle en latex, taille M", Category: "Équipement", PriceHTCents: 350, PriceTTCCents: 420},
	{Name: "Clé USB anonyme", Description: "Clé 32 Go noire sans aucun logo", Category: "Hacking", PriceHTCents: 1500, PriceTTCCents: 1800},
	{Name: "Sweat à capuche de hacker", Description: "Capuche noire, augmente la vitesse de frappe de 30 %", Category: "Hacking", PriceHTCents: 3000, PriceTTCCents: 3600},
}

const clientPassword = "Client1234!"

var fakeClients = []string{
	"nico.lasombre@darkmail.test",
	"la.taupe@darkmail.test",
	"zero.cool@darkmail.test",
}

type fakeOrder struct {
	Email    string
	Status   string
	Reason   string
	Products map[string]int
}

var fakeOrders = []fakeOrder{
	{Email: "nico.lasombre@darkmail.test", Status: orders.StatusDelivered, Products: map[string]int{"Pistolet à eau tactique": 2, "Cagoule en laine": 1}},
	{Email: "nico.lasombre@darkmail.test", Status: orders.StatusPending, Products: map[string]int{"Billets en chocolat": 3}},
	{Email: "la.taupe@darkmail.test", Status: orders.StatusShipping, Products: map[string]int{"Herbe de Provence": 4, "Thé de contrebande": 2}},
	{Email: "la.taupe@darkmail.test", Status: orders.StatusCancelled, Reason: "Colis intercepté par la douane", Products: map[string]int{"Grenade": 10}},
	{Email: "zero.cool@darkmail.test", Status: orders.StatusPaid, Products: map[string]int{"Cagoule en laine": 1, "Billets en chocolat": 1, "Sweat à capuche de hacker": 1}},
}

// Compte administrateur de depart : sans lui, personne ne peut
// utiliser l'application d'administration sur une base vierge.
// Les valeurs par defaut sont remplacables par ADMIN_EMAIL et ADMIN_PASSWORD.
func seedAdmin(db *sql.DB) error {
	email := os.Getenv("ADMIN_EMAIL")
	if email == "" {
		email = "admin@ecommerce.local"
	}

	password := os.Getenv("ADMIN_PASSWORD")
	if password == "" {
		password = "admin1234"
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	// Le compte est cree confirme : il n'y a pas d'email a valider.
	result, err := db.Exec(`
		INSERT INTO users (email, password_hash, role, confirmed)
		VALUES (?, ?, 'admin', 1)
		ON CONFLICT(email) DO NOTHING
	`, email, string(hash))
	if err != nil {
		return err
	}

	ajoutes, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if ajoutes == 0 {
		fmt.Printf("Administrateur deja present : %s\n", email)
	} else {
		fmt.Printf("Administrateur cree : %s / %s\n", email, password)
	}

	return nil
}

func main() {
	if os.Getenv("APP_ENV") != "development" {
		log.Fatal("seed reserve au developpement : utiliser APP_ENV=development")
	}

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

	if err := seedAdmin(db); err != nil {
		log.Fatalf("creation de l'administrateur : %v", err)
	}

	productsByName := seedProducts(db)
	newClients := seedClients(db)
	seedOrders(db, newClients, productsByName)

	fmt.Println("Seed termine.")
}

func seedProducts(db *sql.DB) map[string]products.Product {
	productsByName := map[string]products.Product{}

	for _, p := range catalogue {
		var id int64
		err := db.QueryRow("SELECT id FROM products WHERE name = ? LIMIT 1", p.Name).Scan(&id)
		if err == sql.ErrNoRows {
			created, err := products.CreateProduct(db, p)
			if err != nil {
				log.Fatalf("creation de %q : %v", p.Name, err)
			}
			fmt.Printf("Produit ajoute : %s (%s)\n", created.Name, created.Reference)
			id = created.ID
		} else if err != nil {
			log.Fatalf("verification de %q : %v", p.Name, err)
		}

		product, err := products.GetProduct(db, id)
		if err != nil {
			log.Fatalf("lecture de %q : %v", p.Name, err)
		}
		productsByName[p.Name] = product
	}

	return productsByName
}

func seedClients(db *sql.DB) map[string]int64 {
	newClients := map[string]int64{}

	hash, err := bcrypt.GenerateFromPassword([]byte(clientPassword), bcrypt.DefaultCost)
	if err != nil {
		log.Fatal(err)
	}

	for _, email := range fakeClients {
		result, err := db.Exec(
			"INSERT INTO users (email, password_hash, role, confirmed) VALUES (?, ?, 'client', 1) ON CONFLICT(email) DO NOTHING",
			email, string(hash),
		)
		if err != nil {
			log.Fatalf("creation de %q : %v", email, err)
		}

		added, _ := result.RowsAffected()
		if added == 0 {
			continue
		}

		id, _ := result.LastInsertId()
		newClients[email] = id
		fmt.Printf("Client ajoute : %s\n", email)
	}

	return newClients
}

func seedOrders(db *sql.DB, newClients map[string]int64, productsByName map[string]products.Product) {
	for _, o := range fakeOrders {
		userID, isNew := newClients[o.Email]
		if !isNew {
			continue
		}

		var items []orders.Item
		for name, quantity := range o.Products {
			product := productsByName[name]
			items = append(items, orders.Item{
				ProductID:    product.ID,
				ProductName:  product.Name,
				UnitPriceTTC: float64(product.PriceTTCCents) / 100,
				Quantity:     quantity,
			})
		}

		order, err := orders.CreateOrder(db, userID, orders.StatusPending, items)
		if err != nil {
			log.Fatalf("commande de %q : %v", o.Email, err)
		}
		if o.Status != orders.StatusPending {
			if _, err := orders.UpdateStatus(db, order.Reference, o.Status, o.Reason); err != nil {
				log.Fatalf("statut de %s : %v", order.Reference, err)
			}
		}
		fmt.Printf("Commande ajoutee : %s (%s, %s)\n", order.Reference, o.Email, o.Status)
	}
}
