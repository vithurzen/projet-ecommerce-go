package auth

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"ecommerce-go/internal/mailer"

	"golang.org/x/crypto/bcrypt"
)

type RegisterRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func RegisterRoutes(mux *http.ServeMux, db *sql.DB) {

	mux.HandleFunc("POST /api/auth/register", func(w http.ResponseWriter, r *http.Request) {

		var input RegisterRequest

		// 1. Lire les informations JSON
		r.Body = http.MaxBytesReader(w, r.Body, 4096)

		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, "JSON invalide", http.StatusBadRequest)
			return
		}

		// 2. Vérifier l'adresse email
		email := strings.ToLower(strings.TrimSpace(input.Email))

		address, err := mail.ParseAddress(email)

		if err != nil || address.Address != email {
			http.Error(w, "Email invalide", http.StatusBadRequest)
			return
		}

		// 3. Vérifier le mot de passe
		if len(input.Password) < 8 || len(input.Password) > 72 {
			http.Error(w, "Mot de passe invalide (8 à 72 octets)", http.StatusBadRequest)
			return
		}

		// 4. Hacher le mot de passe
		passwordHash, err := bcrypt.GenerateFromPassword(
			[]byte(input.Password),
			bcrypt.DefaultCost,
		)

		if err != nil {
			http.Error(w, "Erreur serveur", http.StatusInternalServerError)
			return
		}

		// 5. Générer le code de confirmation
		code, codeHash, err := generateConfirmationCode()

		if err != nil {
			http.Error(w, "Erreur serveur", http.StatusInternalServerError)
			return
		}

		// 6. Démarrer une transaction SQL
		tx, err := db.BeginTx(r.Context(), nil)

		if err != nil {
			http.Error(w, "Erreur serveur", http.StatusInternalServerError)
			return
		}
		defer tx.Rollback()

		// 7. Enregistrer l'utilisateur
		result, err := tx.ExecContext(r.Context(), `
			INSERT INTO users (email, password_hash, role, confirmed)
			VALUES (?, ?, 'client', 0)
			ON CONFLICT(email) DO NOTHING
		`, email, string(passwordHash))

		if err != nil {
			http.Error(w, "Erreur base de données", http.StatusInternalServerError)
			return
		}

		// 8. Vérifier si l'email est déjà utilisé
		affected, err := result.RowsAffected()

		if err != nil {
			http.Error(w, "Erreur serveur", http.StatusInternalServerError)
			return
		}

		if affected == 0 {
			http.Error(w, "Email déjà utilisé", http.StatusConflict)
			return
		}

		// 9. Récupérer l'identifiant utilisateur
		userID, err := result.LastInsertId()

		if err != nil {
			http.Error(w, "Erreur serveur", http.StatusInternalServerError)
			return
		}

		// 10. Définir l'expiration du code
		expiresAt := time.Now().UTC().Add(15 * time.Minute)

		// 11. Enregistrer le code de confirmation
		_, err = tx.ExecContext(r.Context(), `
			INSERT INTO confirmation_codes
				(user_id, code_hash, expires_at)
			VALUES (?, ?, ?)
		`, userID, codeHash, expiresAt.Format(time.RFC3339))

		if err != nil {
			http.Error(w, "Erreur création du code", http.StatusInternalServerError)
			return
		}

		// 12. Valider la transaction
		if err := tx.Commit(); err != nil {
			http.Error(w, "Erreur serveur", http.StatusInternalServerError)
			return
		}

		// 13. Préparer l'email de confirmation
		subject := "Confirmation de votre inscription"

		body := fmt.Sprintf(
			"Bonjour,\n\n"+
				"Bienvenue dans notre boutique e-commerce !\n\n"+
				"Votre code de confirmation est : %s\n\n"+
				"Ce code expire dans 15 minutes.\n\n"+
				"Si vous n'avez pas créé ce compte, ignorez ce message.",
			code,
		)

		// 14. Envoyer le code par email
		if err := mailer.Send(email, subject, body); err != nil {

			log.Printf("Erreur envoi email confirmation : %v", err)

			http.Error(
				w,
				"Compte créé, mais email non envoyé",
				http.StatusServiceUnavailable,
			)
			return
		}

		// 15. Retourner la réponse HTTP
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)

		json.NewEncoder(w).Encode(map[string]string{
			"message": "Compte créé, confirmation nécessaire",
		})
	})

	// Route pour confirmer l'inscription
	mux.HandleFunc("POST /api/auth/confirm", confirmHandler(db))
}
