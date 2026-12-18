package mailer

import (
	"errors"
	"fmt"
	"log"
	"net"
	"net/mail"
	"net/smtp"
	"os"
	"strings"
)

// Envoyer un email texte avec SMTP
func Send(to, subject, body string) error {
	return send(to, subject, body, false)
}

func SendWithAppCopy(to, subject, body string) error {
	return send(to, subject, body, true)
}

func send(to, subject, body string, withAppCopy bool) error {

	// 1. Lire la configuration
	host := os.Getenv("SMTP_HOST")
	port := os.Getenv("SMTP_PORT")
	username := os.Getenv("SMTP_USER")
	password := os.Getenv("SMTP_PASS")
	from := os.Getenv("SMTP_FROM")

	if host == "" || port == "" ||
		username == "" || password == "" || from == "" {

		// En developpement, on affiche le message dans les logs
		// au lieu de l'envoyer : le code reste lisible sans SMTP.
		if os.Getenv("APP_ENV") == "development" {
			log.Printf("[email de developpement] pour %s\nSujet : %s\n%s", to, subject, body)
			return nil
		}

		return errors.New("configuration SMTP incomplete")
	}

	// 2. Vérifier les adresses email
	for _, address := range []string{from, to} {
		parsed, err := mail.ParseAddress(address)
		if err != nil || parsed.Address != address {
			return errors.New("adresse email invalide")
		}
	}

	// Empêcher l'injection d'en-têtes
	if strings.ContainsAny(subject, "\r\n") {
		return errors.New("sujet email invalide")
	}

	// 3. Préparer le message
	body = strings.ReplaceAll(body, "\r\n", "\n")
	body = strings.ReplaceAll(body, "\n", "\r\n")

	message := fmt.Sprintf(
		"From: %s\r\n"+
			"To: %s\r\n"+
			"Subject: %s\r\n"+
			"MIME-Version: 1.0\r\n"+
			"Content-Type: text/plain; charset=UTF-8\r\n"+
			"\r\n"+
			"%s\r\n",
		from, to, subject, body,
	)

	// 4. Authentification SMTP
	auth := smtp.PlainAuth(
		"",
		username,
		password,
		host,
	)

	// 5. Envoyer l'email
	address := net.JoinHostPort(host, port)

	recipients := []string{to}
	if withAppCopy {
		recipients = append(recipients, from)
	}

	err := smtp.SendMail(
		address,
		auth,
		from,
		recipients,
		[]byte(message),
	)

	if err != nil {
		return fmt.Errorf("envoi SMTP : %w", err)
	}

	return nil
}
