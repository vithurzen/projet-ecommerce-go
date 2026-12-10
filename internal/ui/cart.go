package ui

import (
	"strconv"
	"strings"

	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"ecommerce-go/internal/ui/api"
)

// openCart charge le panier puis l'affiche (appelé depuis une action de formulaire).
func openCart(s *session, info string) result {
	basket, err := s.client.Cart()
	if err != nil {
		return result{err: err}
	}
	return result{next: newCartScreen(s, basket), info: info}
}

// cartScreen affiche le contenu du panier dans un tableau.
type cartScreen struct {
	session *session
	cart    api.Cart
	table   table.Model
}

func newCartScreen(s *session, basket api.Cart) *cartScreen {
	columns := []table.Column{
		{Title: "RÉFÉRENCE", Width: 10},
		{Title: "NOM", Width: 18},
		{Title: alignRight("QTÉ", 4), Width: 4},
		{Title: alignRight("P.U. TTC", 9), Width: 9},
		{Title: alignRight("TOTAL", 9), Width: 9},
	}

	rows := make([]table.Row, len(basket.Items))
	for i, item := range basket.Items {
		price := item.Product.PriceTTCCents
		rows[i] = table.Row{
			item.Product.Reference,
			item.Product.Name,
			alignRight(strconv.FormatInt(item.Quantity, 10), 4),
			alignRight(Price(price), 9),
			alignRight(Price(price*item.Quantity), 9),
		}
	}

	return &cartScreen{session: s, cart: basket, table: newTable(columns, rows)}
}

func (c *cartScreen) Init() tea.Cmd {
	return nil
}

func (c *cartScreen) Update(msg tea.Msg) (screen, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok {
		if key.String() == "esc" {
			c.session.notice = ""
			return homeScreen(c.session), nil
		}

		// Les autres touches agissent sur l'article sélectionné
		if len(c.cart.Items) > 0 {
			item := c.cart.Items[c.table.Cursor()]
			switch key.String() {
			case "enter":
				c.session.notice = ""
				return quantityScreen(c.session, item, c), nil
			case "x":
				c.session.notice = ""
				return removeItemScreen(c.session, item, c), nil
			case "p":
				c.session.notice = ""
				return paymentScreen(c.session, c.cart.TotalTTCCents, c), nil
			}
		}
	}

	var cmd tea.Cmd
	c.table, cmd = c.table.Update(msg)
	return c, cmd
}

func (c *cartScreen) View() string {
	if len(c.cart.Items) == 0 {
		return WidePanel("panier", mutedStyle.Render("votre panier est vide"))
	}

	reference := accentStyle.Render(c.cart.Reference)
	total := alignRight(mutedStyle.Render("TOTAL TTC  ")+accentStyle.Render(Price(c.cart.TotalTTCCents)), tableWidth)
	hints := shortcut("↑↓", "naviguer") + "   " +
		shortcut("entrée", "quantité") + "   " +
		shortcut("x", "retirer") + "   " +
		shortcut("p", "payer")

	content := reference + "\n\n" + textStyle.Render(c.table.View()) + "\n\n" + total + "\n\n" + hints
	return WidePanel("panier", content)
}

// quantityScreen : modification de la quantité d'un article.
func quantityScreen(s *session, item api.CartItem, back screen) screen {
	quantity := strconv.FormatInt(item.Quantity, 10)

	build := func() *huh.Form {
		return huh.NewForm(huh.NewGroup(
			huh.NewInput().Title("Nouvelle quantité").
				Description(item.Product.Name + " · " + Price(item.Product.PriceTTCCents)).
				Value(&quantity).Validate(validQuantity),
		))
	}

	action := func() result {
		q, _ := strconv.ParseInt(strings.TrimSpace(quantity), 10, 64)
		if err := s.client.UpdateCartItem(item.Product.ID, q); err != nil {
			return result{err: err}
		}
		return openCart(s, "quantité mise à jour")
	}

	f := newFormScreen(s, "quantité", build, action)
	f.back = func() screen { return back }
	return f
}

// removeItemScreen : confirmation avant de retirer un article du panier.
func removeItemScreen(s *session, item api.CartItem, back screen) screen {
	var confirm bool

	build := func() *huh.Form {
		return huh.NewForm(huh.NewGroup(
			huh.NewConfirm().
				Title("Retirer " + item.Product.Name + " du panier ?").
				Affirmative("Retirer").
				Negative("Annuler").
				Value(&confirm),
		))
	}

	action := func() result {
		if !confirm {
			return result{next: back}
		}
		if err := s.client.RemoveCartItem(item.Product.ID); err != nil {
			return result{err: err}
		}
		return openCart(s, item.Product.Name+" retiré du panier")
	}

	f := newFormScreen(s, "retirer", build, action)
	f.back = func() screen { return back }
	return f
}
