package ui

import (
	"errors"
	"strings"
	"time"

	"charm.land/huh/v2"

	"ecommerce-go/internal/ui/api"
)

// paymentScreen : saisie de la carte bancaire pour payer le panier.
func paymentScreen(s *session, total int64) screen {
	var card api.Card

	build := func() *huh.Form {
		return huh.NewForm(huh.NewGroup(
			huh.NewInput().Title("Numéro de carte").
				Description("Total à payer : "+Price(total)).
				Placeholder("1234 5678 9012 3456").
				Value(&card.Number).Validate(validCardNumber),
			huh.NewInput().Title("Date d'expiration").Placeholder("MM/AA").
				Value(&card.ExpiryDate).Validate(validExpiry),
			huh.NewInput().Title("CVC").Placeholder("123").
				EchoMode(huh.EchoModePassword).
				Value(&card.CVC).Validate(validCVC),
		))
	}

	action := func() result {
		card.Number = strings.ReplaceAll(card.Number, " ", "")
		receipt, err := s.client.Pay(card)
		if err != nil {
			return result{err: err}
		}

		// Après le paiement, on affiche l'onglet des commandes
		s.main.active = ordersTab
		return result{next: s.main, info: "paiement accepté · " + receipt.Order.Reference}
	}

	f := newFormScreen(s, "paiement", build, action)
	f.back = func() screen { return s.main }
	return f
}

// validCardNumber exige 16 chiffres (les espaces sont ignorés).
func validCardNumber(value string) error {
	number := strings.ReplaceAll(value, " ", "")
	if len(number) != 16 || !onlyDigits(number) {
		return errors.New("16 chiffres attendus")
	}
	return nil
}

// validExpiry exige le format MM/AA (l'API vérifie que la carte n'est pas expirée).
func validExpiry(value string) error {
	if _, err := time.Parse("01/06", value); err != nil {
		return errors.New("format MM/AA")
	}
	return nil
}

// validCVC exige 3 chiffres.
func validCVC(value string) error {
	if len(value) != 3 || !onlyDigits(value) {
		return errors.New("3 chiffres attendus")
	}
	return nil
}

// onlyDigits vérifie qu'un texte ne contient que des chiffres.
func onlyDigits(text string) bool {
	for _, r := range text {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
