package ui

import (
	"fmt"
	"math"
	"strings"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"ecommerce-go/internal/ui/api"
)

// ordersMsg est la réponse du chargement des commandes.
type ordersMsg struct {
	list []api.Order
	err  error
}

// ordersScreen est l'onglet des commandes du client.
type ordersScreen struct {
	session *session
	orders  []api.Order
	grid    *grid
	loading bool
	spinner spinner.Model
}

func newOrdersScreen(s *session) *ordersScreen {
	o := &ordersScreen{session: s, spinner: newSpinner()}
	o.grid = newGrid(
		column{title: "RÉFÉRENCE", width: 10, style: accentRow},
		column{title: "DATE", width: 16, style: mutedRow},
		// Chaque statut a sa couleur
		column{title: "STATUT", width: 14, style: func(row int) lipgloss.Style {
			return statusStyle(o.orders[row].Status)
		}},
		column{title: "TOTAL TTC", width: 12, right: true},
	)
	return o
}

func (o *ordersScreen) Title() string {
	return "COMMANDES"
}

func (o *ordersScreen) Init() tea.Cmd {
	o.loading = true
	s := o.session
	load := func() tea.Msg {
		list, err := s.client.MyOrders(s.me.ID)
		return ordersMsg{list: list, err: err}
	}
	return tea.Batch(load, o.spinner.Tick)
}

func (o *ordersScreen) Update(msg tea.Msg) (screen, tea.Cmd) {
	switch msg := msg.(type) {
	case ordersMsg:
		o.loading = false
		if msg.err != nil {
			return o.session.fail(msg.err, o), nil
		}
		o.orders = msg.list
		o.showOrders()
		return o, nil

	case spinner.TickMsg:
		if !o.loading {
			return o, nil
		}
		var cmd tea.Cmd
		o.spinner, cmd = o.spinner.Update(msg)
		return o, cmd

	case tea.KeyPressMsg:
		if msg.String() == "enter" && len(o.orders) > 0 {
			o.session.notice = ""
			return newOrderScreen(o.session, o.orders[o.grid.cursor]), nil
		}
	}

	// Flèches : déplacement dans le tableau
	if key, ok := msg.(tea.KeyPressMsg); ok {
		o.grid.handleKey(key.String())
	}
	return o, nil
}

// showOrders remplit le tableau (les commandes arrivent de la plus récente à la plus ancienne).
func (o *ordersScreen) showOrders() {
	rows := make([][]string, len(o.orders))
	for i, order := range o.orders {
		rows[i] = []string{
			order.Reference,
			shortDate(order.CreatedAt),
			statusLabel(order.Status),
			Euros(order.TotalTTC),
		}
	}
	o.grid.setRows(rows)
}

func (o *ordersScreen) View() string {
	mark := loadingMark(o.loading, o.spinner.View())

	if len(o.orders) == 0 {
		return mutedStyle.Render("aucune commande pour le moment") + mark
	}

	hints := shortcut("↑↓", "naviguer") + "   " + shortcut("entrée", "détail")
	content := o.grid.View() + mark + "\n\n" + hints
	return content
}

// orderScreen affiche le détail d'une commande.
type orderScreen struct {
	session *session
	order   api.Order
}

func newOrderScreen(s *session, order api.Order) *orderScreen {
	return &orderScreen{session: s, order: order}
}

func (o *orderScreen) Init() tea.Cmd {
	return nil
}

func (o *orderScreen) Update(msg tea.Msg) (screen, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok && key.String() == "esc" {
		return o.session.main, nil
	}
	return o, nil
}

func (o *orderScreen) View() string {
	order := o.order

	// En-tête : référence, statut et date
	header := accentStyle.Render(order.Reference) + "  " + StatusBadge(order.Status) +
		"  " + mutedStyle.Render(shortDate(order.CreatedAt))
	if order.Status == "cancelled" {
		header += "\n" + errorStyle.Render("raison : "+order.CancelReason)
	}

	// Une ligne par article : nom, quantité × prix unitaire, total de la ligne
	var lines []string
	for _, item := range order.Items {
		lineTotal := item.UnitPriceTTC * float64(item.Quantity)
		lines = append(lines, fmt.Sprintf("%-28.28s %4d × %9s %10s",
			item.ProductName, item.Quantity, Euros(item.UnitPriceTTC), Euros(lineTotal)))
	}

	total := alignRight(mutedStyle.Render("TOTAL TTC  ")+accentStyle.Render(Euros(order.TotalTTC)), tableWidth)

	content := header + "\n\n" + textStyle.Render(strings.Join(lines, "\n")) + "\n\n" + total
	return WidePanel("commande", content)
}

// Euros formate un montant en euros : 30.5 -> "30,50 €"
func Euros(amount float64) string {
	return Price(int64(math.Round(amount * 100)))
}

// shortDate garde la date et l'heure : "2026-12-10T14:03:00Z" -> "2026-12-10 14:03"
func shortDate(date string) string {
	date = strings.Replace(date, "T", " ", 1)
	if len(date) > 16 {
		date = date[:16]
	}
	return date
}
