package auth

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"ecommerce-go/internal/database"
	"golang.org/x/crypto/bcrypt"
	_ "modernc.org/sqlite"
)

// Préparer une base SQLite temporaire pour chaque test
func setupTest(t *testing.T, confirmed int) http.Handler {
	t.Helper()

	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}

	db.SetMaxOpenConns(1)
	t.Cleanup(func() {
		db.Close()
	})

	// Créer les tables du projet
	if err := database.InitSchema(db); err != nil {
		t.Fatal(err)
	}

	// Créer un mot de passe de test
	hash, err := bcrypt.GenerateFromPassword(
		[]byte("MotDePasse123"),
		bcrypt.DefaultCost,
	)
	if err != nil {
		t.Fatal(err)
	}

	// Ajouter un utilisateur de test
	_, err = db.Exec(`
		INSERT INTO users
			(email, password_hash, role, confirmed)
		VALUES (?, ?, 'client', ?)
	`, "test@example.com", string(hash), confirmed)

	if err != nil {
		t.Fatal(err)
	}

	// Préparer les routes HTTP
	mux := http.NewServeMux()

	RegisterLoginRoutes(mux, db)
	RegisterLogoutRoutes(mux, db)

	return mux
}

// Simuler une requête HTTP
func sendRequest(
	handler http.Handler,
	method string,
	path string,
	body string,
	token string,
) *httptest.ResponseRecorder {

	req := httptest.NewRequest(
		method,
		path,
		strings.NewReader(body),
	)

	req.Header.Set("Content-Type", "application/json")

	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)

	return recorder
}

// TEST 1 : Connexion et déconnexion
func TestLoginAndLogout(t *testing.T) {
	handler := setupTest(t, 1)

	// Se connecter
	login := sendRequest(
		handler,
		"POST",
		"/api/auth/login",
		`{"email":"test@example.com","password":"MotDePasse123"}`,
		"",
	)

	if login.Code != 200 {
		t.Fatalf("Connexion : attendu 200, obtenu %d", login.Code)
	}

	// Récupérer le token
	var result struct {
		Token string `json:"token"`
	}

	if err := json.Unmarshal(login.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}

	if result.Token == "" {
		t.Fatal("Le serveur n'a pas renvoye de token")
	}

	// Vérifier la session
	me := sendRequest(
		handler, "GET", "/api/auth/me", "", result.Token,
	)

	if me.Code != 200 {
		t.Fatalf("Session : attendu 200, obtenu %d", me.Code)
	}

	// Se déconnecter
	logout := sendRequest(
		handler, "POST", "/api/auth/logout", "", result.Token,
	)

	if logout.Code != 204 {
		t.Fatalf("Deconnexion : attendu 204, obtenu %d", logout.Code)
	}

	// Vérifier que l'ancien token est refusé
	afterLogout := sendRequest(
		handler, "GET", "/api/auth/me", "", result.Token,
	)

	if afterLogout.Code != 401 {
		t.Fatalf("Token revoque : attendu 401, obtenu %d", afterLogout.Code)
	}
}

// TEST 2 : Mauvais mot de passe
func TestWrongPassword(t *testing.T) {
	handler := setupTest(t, 1)

	response := sendRequest(
		handler,
		"POST",
		"/api/auth/login",
		`{"email":"test@example.com","password":"MauvaisMotDePasse"}`,
		"",
	)

	if response.Code != 401 {
		t.Fatalf("Attendu 401, obtenu %d", response.Code)
	}
}

// TEST 3 : Compte non confirmé
func TestUnconfirmedAccount(t *testing.T) {
	handler := setupTest(t, 0)

	response := sendRequest(
		handler,
		"POST",
		"/api/auth/login",
		`{"email":"test@example.com","password":"MotDePasse123"}`,
		"",
	)

	if response.Code != 403 {
		t.Fatalf("Attendu 403, obtenu %d", response.Code)
	}
}
