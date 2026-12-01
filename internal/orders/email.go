package orders

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	"ecommerce-go/internal/mailer"
)

func SendOrderEmail(db *sql.DB, order Order, subject string) {
	var email string
	err := db.QueryRow("SELECT email FROM users WHERE id = ?", order.UserID).Scan(&email)
	if err != nil {
		log.Printf("Email commande %s : client introuvable : %v", order.Reference, err)
		return
	}

	body := "Bonjour,\n\n"
	body += fmt.Sprintf("Votre commande %s est maintenant : %s.\n", order.Reference, statusLabel(order.Status))

	if order.Status == StatusCancelled {
		body += fmt.Sprintf("Raison de l'annulation : %s\n", order.CancelReason)
	}

	body += fmt.Sprintf("Date de la commande : %s\n\n", formatDate(order.CreatedAt))
	body += "Produits :\n"

	for _, item := range order.Items {
		lineTotal := item.UnitPriceTTC * float64(item.Quantity)
		body += fmt.Sprintf("- %s x %d : %.2f €\n", item.ProductName, item.Quantity, lineTotal)
	}

	body += fmt.Sprintf("\nTotal TTC : %.2f €\n\nMerci pour votre confiance.", order.TotalTTC)

	if err := mailer.SendWithAppCopy(email, subject, body); err != nil {
		log.Printf("Email commande %s non envoyé : %v", order.Reference, err)
	}
}

func formatDate(date string) string {
	parsed, err := time.Parse(time.RFC3339, date)
	if err != nil {
		return date
	}
	return parsed.Local().Format("02/01/2006 à 15:04")
}

func statusLabel(status string) string {
	switch status {
	case StatusPending:
		return "en attente"
	case StatusPaid:
		return "payée"
	case StatusShipping:
		return "en cours de livraison"
	case StatusDelivered:
		return "livrée"
	case StatusCancelled:
		return "annulée"
	}
	return status
}
