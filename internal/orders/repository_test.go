package orders

import (
	"database/sql"
	"errors"
	"testing"

	"ecommerce-go/internal/database"
)

func TestAdminOrders(t *testing.T) {
	db, err := sql.Open("sqlite", "file::memory:?_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)

	if err := database.InitSchema(db); err != nil {
		t.Fatal(err)
	}

	_, err = db.Exec("INSERT INTO users (id, email, password_hash) VALUES (1, 'client@example.com', 'test')")
	if err != nil {
		t.Fatal(err)
	}

	items := []Item{{ProductID: 1, ProductName: "Clavier", UnitPriceTTC: 30, Quantity: 2}}
	order, err := CreateOrder(db, 1, StatusPending, items)
	if err != nil {
		t.Fatal(err)
	}
	if order.Status != StatusPending || order.TotalTTC != 60 {
		t.Fatalf("commande créée invalide : %+v", order)
	}

	allOrders, err := ListAllOrders(db)
	if err != nil || len(allOrders) != 1 {
		t.Fatalf("liste admin : %d commandes, erreur = %v", len(allOrders), err)
	}

	order, err = UpdateStatus(db, order.Reference, StatusShipping, "")
	if err != nil || order.Status != StatusShipping {
		t.Fatalf("passage en livraison : %+v, erreur = %v", order, err)
	}

	if _, err := UpdateStatus(db, order.Reference, "inconnu", ""); !errors.Is(err, ErrInvalidStatus) {
		t.Fatalf("statut inconnu accepté : %v", err)
	}

	if _, err := UpdateStatus(db, order.Reference, StatusCancelled, "  "); !errors.Is(err, ErrReasonRequired) {
		t.Fatalf("annulation sans raison acceptée : %v", err)
	}

	order, err = UpdateStatus(db, order.Reference, StatusCancelled, "Rupture de stock")
	if err != nil || order.Status != StatusCancelled || order.CancelReason != "Rupture de stock" {
		t.Fatalf("annulation : %+v, erreur = %v", order, err)
	}

	if _, err := UpdateStatus(db, "CMD-XXXXXX", StatusPaid, ""); !errors.Is(err, ErrOrderNotFound) {
		t.Fatalf("commande inconnue : %v", err)
	}
}
