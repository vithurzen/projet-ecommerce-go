package ui

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"

	"ecommerce-go/internal/ui/api"
)

// adminOrdersMsg est la réponse du chargement de l'onglet :
// les commandes, et les utilisateurs et produits pour créer une commande.
type adminOrdersMsg struct {
	orders   []api.Order
	users    []api.User
	products []api.Product
	err      error
}

// adminOrdersScreen est l'onglet administrateur de toutes les commandes.
type adminOrdersScreen struct {
	session  *session
	all      []api.Order
	orders   []api.Order // commandes affichées (après la recherche)
	search   string
	users    []api.User
	products []api.Product
	grid     *grid
	loading  bool
	spinner  spinner.Model
}

func newAdminOrdersScreen(s *session) *adminOrdersScreen {
	o := &adminOrdersScreen{session: s, spinner: newSpinner()}
	o.grid = newGrid(
		column{title: "RÉFÉRENCE", width: 10, style: accentRow},
		column{title: "CLIENT"}, // prend la place restante
		column{title: "DATE", width: 16, optional: true, style: mutedRow},
		column{title: "STATUT", width: 14, style: func(row int) lipgloss.Style {
			return statusStyle(o.orders[row].Status)
		}},
		column{title: "TOTAL TTC", width: 10, right: true},
	)
	return o
}

func (o *adminOrdersScreen) Title() string {
	return "COMMANDES"
}

func (o *adminOrdersScreen) Init() tea.Cmd {
	o.loading = true
	s := o.session
	load := func() tea.Msg {
		orders, err := s.client.AllOrders()
		if err != nil {
			return adminOrdersMsg{err: err}
		}
		users, err := s.client.Users()
		if err != nil {
			return adminOrdersMsg{err: err}
		}
		products, err := s.client.SearchProducts("", "", "", "", "")
		return adminOrdersMsg{orders: orders, users: users, products: products, err: err}
	}
	return tea.Batch(load, o.spinner.Tick)
}

func (o *adminOrdersScreen) Update(msg tea.Msg) (screen, tea.Cmd) {
	switch msg := msg.(type) {
	case adminOrdersMsg:
		o.loading = false
		if msg.err != nil {
			return o.session.fail(msg.err, nil), nil
		}
		o.all, o.users, o.products = msg.orders, msg.users, msg.products
		o.showOrders()

	case spinner.TickMsg:
		if o.loading {
			var cmd tea.Cmd
			o.spinner, cmd = o.spinner.Update(msg)
			return nil, cmd
		}

	case tea.KeyPressMsg:
		switch {
		case o.loading:
		case key.Matches(msg, keys.New):
			return createOrderScreen(o.session, o.users, o.products), nil
		case key.Matches(msg, keys.Search):
			return textSearchScreen(o.session, &o.search), nil
		case key.Matches(msg, keys.ClearFilter) && o.search != "":
			o.search = ""
			o.showOrders()
			return nil, nil
		case key.Matches(msg, keys.ChangeStatus) && len(o.orders) > 0:
			return statusScreen(o.session, o.orders[o.grid.cursor]), nil
		}
		o.grid.handleKey(msg) // flèches
	}
	return nil, nil
}

func (o *adminOrdersScreen) Grid() *grid {
	return o.grid
}

// Keys : raccourcis de l'onglet pour l'aide.
func (o *adminOrdersScreen) Keys() []key.Binding {
	bindings := []key.Binding{keys.New, keys.Search}
	if o.search != "" {
		bindings = append(bindings, keys.ClearFilter)
	}
	if len(o.orders) == 0 {
		return bindings
	}
	return append([]key.Binding{keys.ChangeStatus}, bindings...)
}

// showOrders remplit le tableau avec les commandes qui correspondent à la recherche.
func (o *adminOrdersScreen) showOrders() {
	o.orders = []api.Order{}
	for _, order := range o.all {
		if matches(o.search, order.Reference, o.email(order.UserID), statusLabel(order.Status), shortDate(order.CreatedAt)) {
			o.orders = append(o.orders, order)
		}
	}

	rows := make([][]string, len(o.orders))
	for i, order := range o.orders {
		rows[i] = []string{
			order.Reference,
			o.email(order.UserID),
			shortDate(order.CreatedAt),
			statusLabel(order.Status),
			Euros(order.TotalTTC),
		}
	}
	o.grid.setRows(rows)
}

// email retrouve l'email d'un utilisateur à partir de son identifiant.
func (o *adminOrdersScreen) email(userID int64) string {
	for _, user := range o.users {
		if user.ID == userID {
			return user.Email
		}
	}
	return fmt.Sprintf("utilisateur %d", userID)
}

func (o *adminOrdersScreen) Content(width, rows int) string {
	header := filterHeader(o.search, "toutes les commandes") + loadingMark(o.loading, o.spinner.View())
	if len(o.orders) == 0 {
		return header + "\n\n" + mutedStyle.Render("aucune commande")
	}
	return header + "\n\n" + o.grid.View(width, rows)
}

// Detail affiche le client puis le détail de la commande sélectionnée.
func (o *adminOrdersScreen) Detail(width int) (string, string) {
	if len(o.orders) == 0 {
		return "commande", ""
	}
	order := o.orders[o.grid.cursor]
	client := textStyle.Bold(true).Width(width).Render(o.email(order.UserID))
	return order.Reference, client + "\n" + orderDetail(order, width)
}

// statusScreen : fenêtre de changement de statut.
// La raison n'est demandée que si l'on choisit « annulé » (obligatoire dans ce cas).
func statusScreen(s *session, order api.Order) screen {
	status, reason := order.Status, order.CancelReason

	build := func() *huh.Form {
		var options []huh.Option[string]
		for _, step := range append(orderSteps, "cancelled") {
			options = append(options, huh.NewOption(statusLabels[step], step))
		}

		return huh.NewForm(
			huh.NewGroup(
				huh.NewSelect[string]().Title("Statut").Options(options...).Value(&status),
			),
			// Deuxième étape, affichée seulement pour une annulation
			huh.NewGroup(
				huh.NewInput().Title("Raison de l'annulation").Value(&reason).Validate(required),
			).WithHideFunc(func() bool { return status != "cancelled" }),
		)
	}

	action := func() result {
		if status != "cancelled" {
			reason = ""
		}
		if _, err := s.client.UpdateOrderStatus(order.Reference, status, strings.TrimSpace(reason)); err != nil {
			return result{err: err}
		}
		return result{next: s.main, info: order.Reference + " · " + statusLabels[status]}
	}

	return modalForm(s, order.Reference, build, action)
}

// createOrderScreen : première fenêtre de création d'une commande.
// L'administrateur choisit le client et un ou plusieurs produits ;
// les quantités sont demandées sur l'écran suivant.
func createOrderScreen(s *session, users []api.User, products []api.Product) screen {
	// Par défaut : le premier client et aucun produit
	var userID int64
	if len(users) > 0 {
		userID = users[0].ID
	}
	var chosenIDs []int64

	build := func() *huh.Form {
		var userOptions []huh.Option[int64]
		for _, user := range users {
			userOptions = append(userOptions, huh.NewOption(user.Email, user.ID))
		}
		var productOptions []huh.Option[int64]
		for _, p := range products {
			label := fit(p.Name, 30, false) + " " + Price(p.PriceTTCCents)
			productOptions = append(productOptions, huh.NewOption(label, p.ID))
		}

		return huh.NewForm(huh.NewGroup(
			huh.NewSelect[int64]().Title("Client").Options(userOptions...).Value(&userID).Height(6),
			huh.NewMultiSelect[int64]().Title("Produits").Description("espace pour cocher").
				Options(productOptions...).Value(&chosenIDs).Height(6).
				Validate(func(ids []int64) error {
					if len(ids) == 0 {
						return errors.New("choisir au moins un produit")
					}
					return nil
				}),
		))
	}

	action := func() result {
		// On garde les produits cochés, dans l'ordre du catalogue
		chosen := []api.Product{}
		for _, p := range products {
			if slices.Contains(chosenIDs, p.ID) {
				chosen = append(chosen, p)
			}
		}
		return result{next: orderQuantitiesScreen(s, userID, chosen)}
	}

	return modalForm(s, "nouvelle commande", build, action)
}

// orderQuantitiesScreen : seconde fenêtre, une quantité par produit choisi.
func orderQuantitiesScreen(s *session, userID int64, chosen []api.Product) screen {
	quantities := make([]string, len(chosen))
	for i := range quantities {
		quantities[i] = "1"
	}

	build := func() *huh.Form {
		fields := []huh.Field{}
		for i, p := range chosen {
			fields = append(fields, huh.NewInput().
				Title("Quantité · "+p.Name).
				Value(&quantities[i]).
				Validate(validQuantity))
		}
		return huh.NewForm(huh.NewGroup(fields...))
	}

	action := func() result {
		lines := []api.OrderLine{}
		for i, p := range chosen {
			q, _ := strconv.Atoi(strings.TrimSpace(quantities[i])) // déjà vérifiée par le formulaire
			lines = append(lines, api.OrderLine{ProductID: p.ID, Quantity: q})
		}

		order, err := s.client.CreateOrder(userID, lines)
		if err != nil {
			return result{err: err}
		}
		return result{next: s.main, info: "commande créée · " + order.Reference}
	}

	return modalForm(s, "quantités", build, action)
}
