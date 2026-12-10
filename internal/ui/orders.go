package ui

import (
	"fmt"
	"math"
	"strings"

	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"

	"ecommerce-go/internal/ui/api"
)

// openOrders charge les commandes du compte connecté puis les affiche.
func openOrders(s *session) result {
	list, err := s.client.MyOrders(s.me.ID)
	if err != nil {
		return result{err: err}
	}
	if len(list) == 0 {
		return result{info: "aucune commande"}
	}
	return result{next: newOrdersScreen(s, list)}
}

// ordersScreen affiche la liste des commandes dans un tableau.
type ordersScreen struct {
	session *session
	orders  []api.Order
	table   table.Model
}

func newOrdersScreen(s *session, list []api.Order) *ordersScreen {
	columns := []table.Column{
		{Title: "RÉFÉRENCE", Width: 10},
		{Title: "DATE", Width: 16},
		{Title: "STATUT", Width: 14},
		{Title: alignRight("TOTAL TTC", 12), Width: 12},
	}

	rows := make([]table.Row, len(list))
	for i, o := range list {
		rows[i] = table.Row{
			o.Reference,
			shortDate(o.CreatedAt),
			"[" + statusLabels[o.Status] + "]",
			alignRight(Euros(o.TotalTTC), 12),
		}
	}

	return &ordersScreen{session: s, orders: list, table: newTable(columns, rows)}
}

func (o *ordersScreen) Init() tea.Cmd {
	return nil
}

func (o *ordersScreen) Update(msg tea.Msg) (screen, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok {
		switch key.String() {
		case "esc":
			o.session.notice = ""
			return homeScreen(o.session), nil
		case "enter":
			o.session.notice = ""
			return newOrderScreen(o.session, o.orders[o.table.Cursor()], o), nil
		}
	}

	var cmd tea.Cmd
	o.table, cmd = o.table.Update(msg)
	return o, cmd
}

func (o *ordersScreen) View() string {
	hints := shortcut("↑↓", "naviguer") + "   " + shortcut("entrée", "détail")
	content := textStyle.Render(o.table.View()) + "\n\n" + hints
	return WidePanel("mes commandes", content)
}

// orderScreen affiche le détail d'une commande.
type orderScreen struct {
	session *session
	order   api.Order
	back    screen
}

func newOrderScreen(s *session, order api.Order, back screen) *orderScreen {
	return &orderScreen{session: s, order: order, back: back}
}

func (o *orderScreen) Init() tea.Cmd {
	return nil
}

func (o *orderScreen) Update(msg tea.Msg) (screen, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok && key.String() == "esc" {
		o.session.notice = ""
		return o.back, nil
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
