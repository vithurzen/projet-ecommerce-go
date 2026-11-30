package orders_test

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"ecommerce-go/internal/auth"
	"ecommerce-go/internal/database"
	"ecommerce-go/internal/orders"

	"golang.org/x/crypto/bcrypt"
	_ "modernc.org/sqlite"
)

func TestOrdersAccessSecurity(t *testing.T) {

	// 1. Créer une base SQLite temporaire
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() {
		db.Close()
	})

	if err := database.InitSchema(db); err != nil {
		t.Fatal(err)
	}

	// 2. Créer deux clients confirmés
	password := "MotDePasse123"

	hash, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.MinCost,
	)
	if err != nil {
		t.Fatal(err)
	}

	createUser := func(email string) int64 {
		t.Helper()

		result, err := db.Exec(`
			INSERT INTO users
				(email, password_hash, role, confirmed)
			VALUES (?, ?, 'client', 1)
		`, email, string(hash))

		if err != nil {
			t.Fatal(err)
		}

		id, err := result.LastInsertId()
		if err != nil {
			t.Fatal(err)
		}

		return id
	}

	clientA := createUser("client-a@example.com")
	clientB := createUser("client-b@example.com")

	// 3. Enregistrer les vraies routes du projet
	mux := http.NewServeMux()

	auth.RegisterLoginRoutes(mux, db)
	orders.RegisterRoutes(mux, db)

	// 4. Connecter le client A
	loginBody := `{
		"email": "client-a@example.com",
		"password": "MotDePasse123"
	}`

	loginRequest := httptest.NewRequest(
		http.MethodPost,
		"/api/auth/login",
		strings.NewReader(loginBody),
	)
	loginRequest.Header.Set(
		"Content-Type",
		"application/json",
	)

	loginResponse := httptest.NewRecorder()
	mux.ServeHTTP(loginResponse, loginRequest)

	if loginResponse.Code != http.StatusOK {
		t.Fatalf(
			"Connexion : attendu 200, obtenu %d : %s",
			loginResponse.Code,
			loginResponse.Body.String(),
		)
	}

	var session struct {
		Token string `json:"token"`
	}

	if err := json.Unmarshal(
		loginResponse.Body.Bytes(),
		&session,
	); err != nil {
		t.Fatal(err)
	}

	if session.Token == "" {
		t.Fatal("Token de connexion manquant")
	}

	// 5. Définir les tests de sécurité
	tests := []struct {
		name     string
		path     string
		token    string
		expected int
	}{
		{
			name:     "Mes propres commandes",
			path:     fmt.Sprintf("/api/users/%d/orders", clientA),
			token:    session.Token,
			expected: http.StatusOK,
		},
		{
			name:     "Commandes autre client interdites",
			path:     fmt.Sprintf("/api/users/%d/orders", clientB),
			token:    session.Token,
			expected: http.StatusForbidden,
		},
		{
			name:     "Commandes sans connexion",
			path:     fmt.Sprintf("/api/users/%d/orders", clientA),
			token:    "",
			expected: http.StatusUnauthorized,
		},
		{
			name: "Detail autre client interdit",
			path: fmt.Sprintf(
				"/api/users/%d/orders/TEST123",
				clientB,
			),
			token:    session.Token,
			expected: http.StatusForbidden,
		},
		{
			name:     "Faux token refuse",
			path:     fmt.Sprintf("/api/users/%d/orders", clientA),
			token:    "faux-token",
			expected: http.StatusUnauthorized,
		},
	}

	// 6. Exécuter les tests automatiquement
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {

			request := httptest.NewRequest(
				http.MethodGet,
				test.path,
				nil,
			)

			if test.token != "" {
				request.Header.Set(
					"Authorization",
					"Bearer "+test.token,
				)
			}

			response := httptest.NewRecorder()
			mux.ServeHTTP(response, request)

			if response.Code != test.expected {
				t.Fatalf(
					"Attendu %d, obtenu %d : %s",
					test.expected,
					response.Code,
					response.Body.String(),
				)
			}
		})
	}
}
