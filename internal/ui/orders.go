package ui

import (
	"fmt"
	"math"
	"strings"

	"charm.land/bubbles/v2/key"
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
		column{title: "DATE", width: 16, optional: true, style: mutedRow},
		// Chaque statut a sa couleur
		column{title: "STATUT", style: func(row int) lipgloss.Style { // prend la place restante
			return statusStyle(o.orders[row].Status)
		}},
		column{title: "TOTAL TTC", width: 10, right: true},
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
			return o.session.fail(msg.err, nil), nil
		}
		o.orders = msg.list
		o.showOrders()

	case spinner.TickMsg:
		if o.loading {
			var cmd tea.Cmd
			o.spinner, cmd = o.spinner.Update(msg)
			return nil, cmd
		}

	case tea.KeyPressMsg:
		if key.Matches(msg, keys.Detail) && len(o.orders) > 0 {
			return newOrderScreen(o.session, o.orders[o.grid.cursor]), nil
		}
		o.grid.handleKey(msg) // flèches
	}
	return nil, nil
}

func (o *ordersScreen) Grid() *grid {
	return o.grid
}

// Keys : raccourcis des commandes pour l'aide.
func (o *ordersScreen) Keys() []key.Binding {
	if len(o.orders) == 0 {
		return nil
	}
	return []key.Binding{keys.Detail}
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

func (o *ordersScreen) Content(width, rows int) string {
	mark := loadingMark(o.loading, o.spinner.View())

	if len(o.orders) == 0 {
		return mutedStyle.Render("aucune commande pour le moment") + mark
	}

	return o.grid.View(width, rows) + mark
}

// Detail affiche la commande sélectionnée.
func (o *ordersScreen) Detail(width int) (string, string) {
	if len(o.orders) == 0 {
		return "commande", ""
	}
	order := o.orders[o.grid.cursor]
	return order.Reference, orderDetail(order, width)
}

// orderScreen affiche le détail d'une commande en plein écran.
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
	if k, ok := msg.(tea.KeyPressMsg); ok && key.Matches(k, keys.Back) {
		return o.session.main, nil
	}
	return o, nil
}

func (o *orderScreen) ShortHelp() []key.Binding {
	return []key.Binding{keys.Back, keys.Quit}
}

func (o *orderScreen) FullHelp() [][]key.Binding {
	return [][]key.Binding{o.ShortHelp()}
}

func (o *orderScreen) View() string {
	return WidePanel(o.order.Reference, orderDetail(o.order, tableWidth))
}

// orderDetail décrit une commande : statut, date, articles et total.
func orderDetail(order api.Order, width int) string {
	header := mutedStyle.Render("passée le "+shortDate(order.CreatedAt)) + "\n\n"
	if order.Status == "cancelled" {
		header += StatusBadge(order.Status) + "\n" + errorStyle.Width(width).Render("raison : "+order.CancelReason)
	} else {
		header += orderTimeline(order.Status)
	}

	// Deux lignes par article : le nom, puis quantité × prix unitaire et total de la ligne
	var lines []string
	for _, item := range order.Items {
		lineTotal := Euros(item.UnitPriceTTC * float64(item.Quantity))
		quantity := fmt.Sprintf("  %d × %s", item.Quantity, Euros(item.UnitPriceTTC))
		lines = append(lines,
			textStyle.Render(fit(item.ProductName, width, false)),
			mutedStyle.Render(quantity)+alignRight(textStyle.Render(lineTotal), width-lipgloss.Width(quantity)))
	}

	total := alignRight(mutedStyle.Render("TOTAL TTC  ")+accentStyle.Bold(true).Render(Euros(order.TotalTTC)), width)

	return header + "\n\n" + strings.Join(lines, "\n") + "\n\n" + total
}

// Étapes d'une commande, dans l'ordre.
var orderSteps = []string{"pending", "paid", "shipping", "delivered"}

// orderTimeline dessine l'avancement de la commande :
//
//	● EN ATTENTE
//	│
//	◉ PAYÉ          <- étape actuelle
//	│
//	○ EN LIVRAISON  <- étapes à venir
func orderTimeline(status string) string {
	// Position de l'étape actuelle
	current := 0
	for i, step := range orderSteps {
		if step == status {
			current = i
		}
	}

	doneStyle := lipgloss.NewStyle().Foreground(colorAccentDim)
	var lines []string
	for i, step := range orderSteps {
		label := statusLabels[step]
		switch {
		case i < current: // étape passée
			lines = append(lines, doneStyle.Render("●")+" "+textStyle.Render(label))
		case i == current: // étape actuelle
			lines = append(lines, accentStyle.Render("◉")+" "+accentStyle.Bold(true).Render(label))
		default: // étape à venir
			lines = append(lines, borderStyle.Render("○")+" "+mutedStyle.Render(label))
		}

		// Trait vers l'étape suivante : vert si elle est atteinte
		if i < len(orderSteps)-1 {
			if i < current {
				lines = append(lines, doneStyle.Render("│"))
			} else {
				lines = append(lines, borderStyle.Render("│"))
			}
		}
	}
	return strings.Join(lines, "\n")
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
