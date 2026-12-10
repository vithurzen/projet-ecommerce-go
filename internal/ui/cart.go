package ui

import (
	"fmt"
	"strconv"

	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/table"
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
	table   table.Model
	loading bool
	spinner spinner.Model
}

func newCartScreen(s *session) *cartScreen {
	columns := []table.Column{
		{Title: "RÉFÉRENCE", Width: 10},
		{Title: "NOM", Width: 20},
		{Title: alignRight("QTÉ", 4), Width: 4},
		{Title: alignRight("P.U. TTC", 9), Width: 9},
		{Title: alignRight("TOTAL", 9), Width: 9},
	}
	return &cartScreen{session: s, table: newTable(columns), spinner: newSpinner()}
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
			return c.session.fail(msg.err, c), nil
		}
		c.cart = msg.cart
		c.showItems()
		if msg.info != "" {
			c.session.inform(msg.info)
		}
		return c, nil

	case spinner.TickMsg:
		if !c.loading {
			return c, nil
		}
		var cmd tea.Cmd
		c.spinner, cmd = c.spinner.Update(msg)
		return c, cmd

	case tea.KeyPressMsg:
		// On attend la réponse précédente avant une nouvelle modification
		if c.loading || len(c.cart.Items) == 0 {
			return c, nil
		}
		item := c.cart.Items[c.table.Cursor()]

		switch msg.String() {
		case "+":
			return c, c.setQuantity(item, item.Quantity+1)
		case "-":
			return c, c.setQuantity(item, item.Quantity-1)
		case "delete", "backspace":
			return c, c.setQuantity(item, 0)
		case "enter":
			c.session.notice = ""
			return paymentScreen(c.session, c.cart.TotalTTCCents), nil
		}
	}

	var cmd tea.Cmd
	c.table, cmd = c.table.Update(msg)
	return c, cmd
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
	rows := make([]table.Row, len(c.cart.Items))
	for i, item := range c.cart.Items {
		price := item.Product.PriceTTCCents
		rows[i] = table.Row{
			item.Product.Reference,
			item.Product.Name,
			alignRight(strconv.FormatInt(item.Quantity, 10), 4),
			alignRight(Price(price), 9),
			alignRight(Price(price*item.Quantity), 9),
		}
	}
	setRows(&c.table, rows)
}

func (c *cartScreen) View() string {
	mark := loadingMark(c.loading, c.spinner.View())

	if len(c.cart.Items) == 0 {
		content := mutedStyle.Render("votre panier est vide") + mark + "\n\n" +
			shortcut("1", "aller au catalogue")
		return WidePanel("panier", content)
	}

	reference := accentStyle.Render(c.cart.Reference) + mark
	total := alignRight(mutedStyle.Render("TOTAL TTC  ")+accentStyle.Render(Price(c.cart.TotalTTCCents)), tableWidth)
	hints := shortcut("+ -", "quantité") + "   " +
		shortcut("suppr", "retirer") + "   " +
		shortcut("entrée", "payer "+Price(c.cart.TotalTTCCents))

	content := reference + "\n\n" + textStyle.Render(c.table.View()) + "\n\n" + total + "\n\n" + hints
	return WidePanel("panier", content)
}
