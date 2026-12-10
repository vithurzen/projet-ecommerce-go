package api

import (
	"fmt"
	"net/http"

	"ecommerce-go/internal/cart"
	"ecommerce-go/internal/orders"
	"ecommerce-go/internal/payment"
	"ecommerce-go/internal/products"
	"ecommerce-go/internal/users"
)

// On réutilise les structures JSON du serveur.
type (
	Product  = products.Product
	Cart     = cart.Cart
	CartItem = cart.CartItem
	Order    = orders.Order
	Card     = payment.Card
	Receipt  = payment.Receipt
	User     = users.UserResponse
)

// Me décrit le compte connecté.
type Me struct {
	ID    int64  `json:"id"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

// OrderLine est une ligne de commande créée par un admin.
type OrderLine struct {
	ProductID int64 `json:"product_id"`
	Quantity  int   `json:"quantity"`
}

// ---------- Authentification ----------

func (c *Client) Register(email, password string) error {
	return c.send(http.MethodPost, "/api/auth/register",
		map[string]string{"email": email, "password": password}, nil)
}

func (c *Client) Confirm(email, code string) error {
	return c.send(http.MethodPost, "/api/auth/confirm",
		map[string]string{"email": email, "code": code}, nil)
}

// Login enregistre le token si la connexion réussit.
func (c *Client) Login(email, password string) error {
	var out struct {
		Token string `json:"token"`
	}
	err := c.send(http.MethodPost, "/api/auth/login",
		map[string]string{"email": email, "password": password}, &out)
	if err != nil {
		return err
	}
	c.token = out.Token
	return nil
}

func (c *Client) Me() (Me, error) {
	var me Me
	err := c.send(http.MethodGet, "/api/auth/me", nil, &me)
	return me, err
}

// Logout supprime la session côté serveur puis oublie le token.
func (c *Client) Logout() error {
	err := c.send(http.MethodPost, "/api/auth/logout", nil, nil)
	c.token = ""
	return err
}

func (c *Client) ForgotPassword(email string) error {
	return c.send(http.MethodPost, "/api/auth/forgot-password",
		map[string]string{"email": email}, nil)
}

func (c *Client) ResetPassword(email, code, newPassword string) error {
	return c.send(http.MethodPost, "/api/auth/reset-password",
		map[string]string{"email": email, "code": code, "new_password": newPassword}, nil)
}

// ---------- Produits ----------

// SearchProducts : les prix sont en centimes, une valeur vide est ignorée.
func (c *Client) SearchProducts(name, description, category, priceHT, priceTTC string) ([]Product, error) {
	path := "/api/products" + query(map[string]string{
		"name":            name,
		"description":     description,
		"category":        category,
		"price_ht_cents":  priceHT,
		"price_ttc_cents": priceTTC,
	})

	var list []Product
	err := c.send(http.MethodGet, path, nil, &list)
	return list, err
}

func (c *Client) CreateProduct(p Product) (Product, error) {
	in := map[string]any{
		"name":            p.Name,
		"description":     p.Description,
		"category":        p.Category,
		"price_ht_cents":  p.PriceHTCents,
		"price_ttc_cents": p.PriceTTCCents,
	}

	var created Product
	err := c.send(http.MethodPost, "/api/products", in, &created)
	return created, err
}

// ---------- Panier ----------

func (c *Client) Cart() (Cart, error) {
	var basket Cart
	err := c.send(http.MethodGet, "/api/cart", nil, &basket)
	return basket, err
}

func (c *Client) AddToCart(productID, quantity int64) error {
	return c.send(http.MethodPost, "/api/cart/items",
		map[string]int64{"product_id": productID, "quantity": quantity}, nil)
}

func (c *Client) UpdateCartItem(productID, quantity int64) error {
	return c.send(http.MethodPatch, fmt.Sprintf("/api/cart/items/%d", productID),
		map[string]int64{"quantity": quantity}, nil)
}

func (c *Client) RemoveCartItem(productID int64) error {
	return c.send(http.MethodDelete, fmt.Sprintf("/api/cart/items/%d", productID), nil, nil)
}

func (c *Client) Pay(card Card) (Receipt, error) {
	var receipt Receipt
	err := c.send(http.MethodPost, "/api/cart/pay", card, &receipt)
	return receipt, err
}

// ---------- Commandes (client) ----------

func (c *Client) MyOrders(userID int64) ([]Order, error) {
	var list []Order
	err := c.send(http.MethodGet, fmt.Sprintf("/api/users/%d/orders", userID), nil, &list)
	return list, err
}

// ---------- Administration ----------

func (c *Client) Users() ([]User, error) {
	var list []User
	err := c.send(http.MethodGet, "/api/admin/users", nil, &list)
	return list, err
}

func (c *Client) CreateUser(email, password string) error {
	return c.send(http.MethodPost, "/api/admin/users",
		map[string]string{"email": email, "password": password}, nil)
}

// UpdateUser n'envoie que les champs remplis.
func (c *Client) UpdateUser(id int64, email, role string) error {
	in := map[string]string{}
	if email != "" {
		in["email"] = email
	}
	if role != "" {
		in["role"] = role
	}
	return c.send(http.MethodPatch, fmt.Sprintf("/api/admin/users/%d", id), in, nil)
}

func (c *Client) ConfirmUser(id int64) error {
	return c.send(http.MethodPatch, fmt.Sprintf("/api/admin/users/%d/confirm", id), nil, nil)
}

func (c *Client) DeleteUser(id int64) error {
	return c.send(http.MethodDelete, fmt.Sprintf("/api/admin/users/%d", id), nil, nil)
}

func (c *Client) AllOrders() ([]Order, error) {
	var list []Order
	err := c.send(http.MethodGet, "/api/admin/orders", nil, &list)
	return list, err
}

func (c *Client) CreateOrder(userID int64, lines []OrderLine) (Order, error) {
	in := map[string]any{"user_id": userID, "items": lines}

	var order Order
	err := c.send(http.MethodPost, "/api/admin/orders", in, &order)
	return order, err
}

func (c *Client) UpdateOrderStatus(reference, status, reason string) (Order, error) {
	in := map[string]string{"status": status, "cancel_reason": reason}

	var order Order
	err := c.send(http.MethodPatch, "/api/admin/orders/"+reference, in, &order)
	return order, err
}
