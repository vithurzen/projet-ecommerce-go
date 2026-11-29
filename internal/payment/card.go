package payment

import (
	"errors"
	"strings"
	"time"
)

var ErrInvalidCardNumber = errors.New("numéro de carte invalide (16 chiffres)")
var ErrInvalidExpiryDate = errors.New("date d'expiration invalide (format MM/AA)")
var ErrExpiredCard = errors.New("carte expirée")
var ErrInvalidCVC = errors.New("CVC invalide (3 chiffres)")

type Card struct {
	Number     string `json:"card_number"`
	ExpiryDate string `json:"expiry_date"`
	CVC        string `json:"cvc"`
}

func validateCard(card Card) error {
	number := strings.ReplaceAll(card.Number, " ", "")
	if len(number) != 16 || !onlyDigits(number) {
		return ErrInvalidCardNumber
	}

	expiryMonth, err := time.Parse("01/06", card.ExpiryDate)
	if err != nil {
		return ErrInvalidExpiryDate
	}

	firstDayAfterExpiry := expiryMonth.AddDate(0, 1, 0)
	if time.Now().After(firstDayAfterExpiry) {
		return ErrExpiredCard
	}

	if len(card.CVC) != 3 || !onlyDigits(card.CVC) {
		return ErrInvalidCVC
	}

	return nil
}

func onlyDigits(text string) bool {
	for _, character := range text {
		if character < '0' || character > '9' {
			return false
		}
	}
	return true
}
