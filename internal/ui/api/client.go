// Package api est le client HTTP utilisé par les interfaces terminal.
// Les interfaces ne touchent jamais la base : tout passe par l'API.
package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

// Client garde l'adresse du serveur et le token de la session.
type Client struct {
	baseURL string
	token   string
	http    *http.Client
}

// Error est une réponse d'erreur du serveur (le message est en texte brut).
type Error struct {
	Status  int
	Message string
}

func (e *Error) Error() string {
	return e.Message
}

// IsUnauthorized indique si la session est absente ou expirée.
func IsUnauthorized(err error) bool {
	apiErr, ok := err.(*Error)
	return ok && apiErr.Status == http.StatusUnauthorized
}

// New crée un client. L'adresse vient de API_URL, sinon localhost:8080.
func New() *Client {
	baseURL := os.Getenv("API_URL")
	if baseURL == "" {
		baseURL = "http://localhost:8080"
	}

	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		http:    &http.Client{Timeout: 10 * time.Second},
	}
}

// SetToken enregistre le token reçu à la connexion.
func (c *Client) SetToken(token string) {
	c.token = token
}

// LoggedIn indique si un token est enregistré.
func (c *Client) LoggedIn() bool {
	return c.token != ""
}

// send envoie une requête JSON et décode la réponse dans out (si out n'est pas nil).
func (c *Client) send(method, path string, in, out any) error {
	var body io.Reader
	if in != nil {
		data, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(data)
	}

	req, err := http.NewRequest(method, c.baseURL+path, body)
	if err != nil {
		return err
	}
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("serveur injoignable")
	}
	defer resp.Body.Close()

	// Erreur : le serveur renvoie un message texte
	if resp.StatusCode >= 400 {
		message, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return &Error{
			Status:  resp.StatusCode,
			Message: strings.TrimSpace(string(message)),
		}
	}

	if out == nil {
		return nil
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

// query construit une chaîne ?a=b&c=d en ignorant les valeurs vides.
func query(values map[string]string) string {
	params := url.Values{}
	for key, value := range values {
		if strings.TrimSpace(value) != "" {
			params.Set(key, strings.TrimSpace(value))
		}
	}
	if len(params) == 0 {
		return ""
	}
	return "?" + params.Encode()
}
