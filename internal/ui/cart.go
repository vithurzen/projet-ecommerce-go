package ui

import (
	"fmt"
	"strconv"
	"strings"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"

	"ecommerce-go/internal/ui/api"
)

// cartMsg est la réponse d'un appel sur le panier.
type cartMsg struct {
	cart api.Cart
	info string // message de succès (ex : "Clavier ajouté au panier")
	err  error
}

// loadCart charge le panier (appelé dans un tea.Cmd).
func loadCart(s *session, info string) tea.Msg {
	basket, err := s.client.Cart()
	return cartMsg{cart: basket, info: info, err: err}
}

// cartScreen est l'onglet panier.
type cartScreen struct {
	session *session
	cart    api.Cart
	grid    *grid
	loading bool
	spinner spinner.Model
}

func newCartScreen(s *session) *cartScreen {
	grid := newGrid(
		column{title: "RÉFÉRENCE", width: 10, style: accentRow},
		column{title: "NOM"}, // largeur 0 : prend la place restante
		column{title: "QTÉ", width: 4, right: true},
		column{title: "P.U. TTC", width: 9, right: true, optional: true, style: mutedRow},
		column{title: "TOTAL", width: 9, right: true},
	)
	return &cartScreen{session: s, grid: grid, spinner: newSpinner()}
}

// Title affiche le nombre d'articles : PANIER (3)
func (c *cartScreen) Title() string {
	var count int64
	for _, item := range c.cart.Items {
		count += item.Quantity
	}
	if count == 0 {
		return "PANIER"
	}
	return fmt.Sprintf("PANIER (%d)", count)
}

func (c *cartScreen) Init() tea.Cmd {
	c.loading = true
	load := func() tea.Msg { return loadCart(c.session, "") }
	return tea.Batch(load, c.spinner.Tick)
}

func (c *cartScreen) Update(msg tea.Msg) (screen, tea.Cmd) {
	switch msg := msg.(type) {
	case cartMsg:
		c.loading = false
		if msg.err != nil {
			return c.session.fail(msg.err, nil), nil
		}
		c.cart = msg.cart
		c.showItems()
		if msg.info != "" {
			c.session.inform(msg.info)
		}

	case spinner.TickMsg:
		if c.loading {
			var cmd tea.Cmd
			c.spinner, cmd = c.spinner.Update(msg)
			return nil, cmd
		}

	case tea.KeyPressMsg:
		c.grid.handleKey(msg) // flèches

		// On attend la réponse précédente avant une nouvelle modification
		if c.loading || len(c.cart.Items) == 0 {
			return nil, nil
		}
		item := c.cart.Items[c.grid.cursor]

		switch {
		case key.Matches(msg, keys.Plus):
			return nil, c.setQuantity(item, item.Quantity+1)
		case key.Matches(msg, keys.Minus):
			return nil, c.setQuantity(item, item.Quantity-1)
		case key.Matches(msg, keys.Remove):
			return nil, c.setQuantity(item, 0)
		case key.Matches(msg, keys.Pay):
			return paymentScreen(c.session, c.cart.TotalTTCCents), nil
		}
	}
	return nil, nil
}

func (c *cartScreen) Grid() *grid {
	return c.grid
}

// Keys : raccourcis du panier pour l'aide.
func (c *cartScreen) Keys() []key.Binding {
	if len(c.cart.Items) == 0 {
		return []key.Binding{keys.JumpTab}
	}
	return []key.Binding{keys.Pay, keys.Plus, keys.Minus, keys.Remove}
}

// setQuantity change la quantité d'un article (0 = le retirer) puis recharge le panier.
func (c *cartScreen) setQuantity(item api.CartItem, quantity int64) tea.Cmd {
	c.loading = true
	s := c.session

	change := func() tea.Msg {
		if quantity == 0 {
			if err := s.client.RemoveCartItem(item.Product.ID); err != nil {
				return cartMsg{err: err}
			}
			return loadCart(s, item.Product.Name+" retiré du panier")
		}

		if err := s.client.UpdateCartItem(item.Product.ID, quantity); err != nil {
			return cartMsg{err: err}
		}
		return loadCart(s, "")
	}
	return tea.Batch(change, c.spinner.Tick)
}

// showItems remplit le tableau avec les articles du panier.
func (c *cartScreen) showItems() {
	rows := make([][]string, len(c.cart.Items))
	for i, item := range c.cart.Items {
		price := item.Product.PriceTTCCents
		rows[i] = []string{
			item.Product.Reference,
			item.Product.Name,
			strconv.FormatInt(item.Quantity, 10),
			Price(price),
			Price(price * item.Quantity),
		}
	}
	c.grid.setRows(rows)
}

func (c *cartScreen) Content(width, rows int) string {
	mark := loadingMark(c.loading, c.spinner.View())

	if len(c.cart.Items) == 0 {
		return mutedStyle.Render("votre panier est vide") + mark + "\n\n" +
			mutedStyle.Render("ajoutez des produits depuis le catalogue (touche 1)")
	}

	reference := accentStyle.Render(c.cart.Reference) + mark
	total := alignRight(mutedStyle.Render("TOTAL TTC  ")+accentStyle.Render(Price(c.cart.TotalTTCCents)), width)
	return reference + "\n\n" + c.grid.View(width, rows) + "\n\n" + total
}

// Detail affiche le récapitulatif du panier : articles, HT, TVA, TTC.
func (c *cartScreen) Detail(width int) (string, string) {
	if len(c.cart.Items) == 0 {
		return "récapitulatif", ""
	}

	var count, totalHT int64
	for _, item := range c.cart.Items {
		count += item.Quantity
		totalHT += item.Product.PriceHTCents * item.Quantity
	}
	totalTTC := c.cart.TotalTTCCents

	content := infoLine("Articles", textStyle.Render(fmt.Sprint(count)), width) + "\n\n" +
		infoLine("Total HT", textStyle.Render(Price(totalHT)), width) + "\n" +
		infoLine("TVA", textStyle.Render(Price(totalTTC-totalHT)), width) + "\n" +
		borderStyle.Render(strings.Repeat("─", width)) + "\n" +
		infoLine("Total TTC", accentStyle.Bold(true).Render(Price(totalTTC)), width) + "\n\n" +
		shortcut("entrée", "payer "+Price(totalTTC))
	return "récapitulatif", content
}
