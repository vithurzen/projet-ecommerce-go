package ui

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"ecommerce-go/internal/ui/api"
)

// productFilter contient les critères de recherche (vides = tous les produits).
type productFilter struct {
	name, description, category, priceHT, priceTTC string
}

// summary résume les critères remplis : nom "clavier" · catégorie "audio"
func (f productFilter) summary() string {
	var parts []string
	add := func(label, value string) {
		if strings.TrimSpace(value) != "" {
			parts = append(parts, label+" \""+strings.TrimSpace(value)+"\"")
		}
	}
	add("nom", f.name)
	add("description", f.description)
	add("catégorie", f.category)
	add("prix HT", f.priceHT)
	add("prix TTC", f.priceTTC)
	return strings.Join(parts, " · ")
}

// productsMsg est la réponse de la recherche de produits.
type productsMsg struct {
	list []api.Product
	err  error
}

// catalogScreen est l'onglet catalogue : la liste des produits.
type catalogScreen struct {
	session  *session
	products []api.Product
	filter   productFilter
	grid     *grid
	loading  bool
	spinner  spinner.Model
}

func newCatalogScreen(s *session) *catalogScreen {
	grid := newGrid(
		column{title: "RÉFÉRENCE", width: 10, style: accentRow},
		column{title: "NOM"}, // largeur 0 : prend la place restante
		column{title: "CATÉGORIE", width: 14, optional: true, style: mutedRow},
		column{title: "PRIX TTC", width: 10, right: true},
	)
	return &catalogScreen{session: s, grid: grid, spinner: newSpinner()}
}

func (c *catalogScreen) Title() string {
	if c.session.admin {
		return "PRODUITS"
	}
	return "CATALOGUE"
}

// Init charge les produits qui correspondent au filtre.
func (c *catalogScreen) Init() tea.Cmd {
	c.loading = true
	f := c.filter

	load := func() tea.Msg {
		ht, _ := centsParam(f.priceHT)
		ttc, _ := centsParam(f.priceTTC)
		list, err := c.session.client.SearchProducts(f.name, f.description, f.category, ht, ttc)
		return productsMsg{list: list, err: err}
	}
	return tea.Batch(load, c.spinner.Tick)
}

func (c *catalogScreen) Update(msg tea.Msg) (screen, tea.Cmd) {
	switch msg := msg.(type) {
	case productsMsg:
		c.loading = false
		if msg.err != nil {
			return c.session.fail(msg.err, nil), nil
		}
		c.products = msg.list
		c.showProducts()

	case spinner.TickMsg:
		if c.loading {
			var cmd tea.Cmd
			c.spinner, cmd = c.spinner.Update(msg)
			return nil, cmd
		}

	case tea.KeyPressMsg:
		switch {
		case key.Matches(msg, keys.Search):
			return searchScreen(c.session, &c.filter), nil
		case key.Matches(msg, keys.ClearFilter) && c.filtered():
			c.filter = productFilter{}
			return nil, c.Init()
		case key.Matches(msg, keys.New) && c.session.admin:
			return createProductScreen(c.session), nil
		case key.Matches(msg, keys.Add) && !c.session.admin && len(c.products) > 0:
			return addToCartScreen(c.session, c.products[c.grid.cursor]), nil
		default:
			c.grid.handleKey(msg) // flèches
		}
	}
	return nil, nil
}

func (c *catalogScreen) Grid() *grid {
	return c.grid
}

// filtered indique si une recherche est active.
func (c *catalogScreen) filtered() bool {
	return c.filter != (productFilter{})
}

// Keys : raccourcis du catalogue pour l'aide.
func (c *catalogScreen) Keys() []key.Binding {
	bindings := []key.Binding{keys.Search}
	if c.session.admin {
		bindings = append([]key.Binding{keys.New}, bindings...)
	} else if len(c.products) > 0 {
		bindings = append([]key.Binding{keys.Add}, bindings...)
	}
	if c.filtered() {
		bindings = append(bindings, keys.ClearFilter)
	}
	return bindings
}

// showProducts remplit le tableau avec les produits chargés.
func (c *catalogScreen) showProducts() {
	rows := make([][]string, len(c.products))
	for i, p := range c.products {
		rows[i] = []string{p.Reference, p.Name, p.Category, Price(p.PriceTTCCents)}
	}
	c.grid.setRows(rows)
}

func (c *catalogScreen) Content(width, rows int) string {
	// Première ligne : le filtre actif, ou "tous les produits"
	header := mutedStyle.Render("tous les produits")
	if c.filtered() {
		header = mutedStyle.Render("filtre : ") + textStyle.Render(c.filter.summary())
	}
	header += loadingMark(c.loading, c.spinner.View())

	if len(c.products) == 0 {
		return header + "\n\n" + mutedStyle.Render("aucun produit")
	}
	return header + "\n\n" + c.grid.View(width, rows)
}

// Detail affiche la fiche du produit sélectionné.
func (c *catalogScreen) Detail(width int) (string, string) {
	if len(c.products) == 0 {
		return "produit", ""
	}
	p := c.products[c.grid.cursor]

	content := textStyle.Bold(true).Width(width).Render(p.Name) + "\n" +
		mutedStyle.Render(p.Category) + "\n\n" +
		textStyle.Width(width).Render(p.Description) + "\n\n" +
		infoLine("Prix HT", textStyle.Render(Price(p.PriceHTCents)), width) + "\n" +
		infoLine("Prix TTC", accentStyle.Bold(true).Render(Price(p.PriceTTCCents)), width)
	if !c.session.admin {
		content += "\n\n" + shortcut("entrée", "ajouter au panier")
	}
	return p.Reference, content
}

// addToCartScreen : fenêtre avec la fiche du produit et la quantité à ajouter (1 par défaut).
func addToCartScreen(s *session, p api.Product) screen {
	quantity := "1"

	build := func() *huh.Form {
		details := p.Category + "\n\n" + p.Description + "\n\n" +
			"Prix HT  " + Price(p.PriceHTCents) + "\n" +
			"Prix TTC " + Price(p.PriceTTCCents)

		return huh.NewForm(huh.NewGroup(
			huh.NewNote().Title(p.Name).Description(details),
			huh.NewInput().Title("Quantité").
				// Le total se met à jour pendant la saisie
				DescriptionFunc(func() string {
					q, err := strconv.ParseInt(strings.TrimSpace(quantity), 10, 64)
					if err != nil || q <= 0 {
						return "Total : -"
					}
					return "Total : " + Price(q*p.PriceTTCCents)
				}, &quantity).
				Value(&quantity).Validate(validQuantity),
		))
	}

	// Au retour sur les onglets, le panier est rechargé (compteur à jour)
	action := func() result {
		q, _ := strconv.ParseInt(strings.TrimSpace(quantity), 10, 64)
		if err := s.client.AddToCart(p.ID, q); err != nil {
			return result{err: err}
		}
		return result{next: s.main, info: p.Name + " ajouté au panier"}
	}

	f := newFormScreen(s, p.Reference, build, action)
	f.back = func() screen { return s.main }
	return f
}

// validQuantity exige un entier supérieur à zéro.
func validQuantity(value string) error {
	q, err := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
	if err != nil || q <= 0 {
		return errors.New("entier supérieur à zéro")
	}
	return nil
}

// searchScreen : recherche par critères (tous les champs sont facultatifs).
func searchScreen(s *session, filter *productFilter) screen {
	// On modifie une copie : esc annule la saisie
	f := *filter

	build := func() *huh.Form {
		return huh.NewForm(huh.NewGroup(
			huh.NewInput().Title("Nom").Value(&f.name),
			huh.NewInput().Title("Description").Value(&f.description),
			huh.NewInput().Title("Catégorie").Value(&f.category),
			huh.NewInput().Title("Prix HT exact").Placeholder("30,00").
				Value(&f.priceHT).Validate(validPrice),
			huh.NewInput().Title("Prix TTC exact").Placeholder("36,00").
				Value(&f.priceTTC).Validate(validPrice),
		))
	}

	// Le catalogue se recharge avec le nouveau filtre au retour sur les onglets
	action := func() result {
		*filter = f
		return result{next: s.main}
	}

	form := newFormScreen(s, "recherche", build, action)
	form.back = func() screen { return s.main }
	return form
}

// centsParam convertit une saisie en euros en centimes : "30,00" -> "3000" ("" si vide).
func centsParam(text string) (string, error) {
	text = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(text), "€"))
	if text == "" {
		return "", nil
	}

	euros, err := strconv.ParseFloat(strings.ReplaceAll(text, ",", "."), 64)
	if err != nil || euros < 0 {
		return "", errors.New("prix invalide (ex : 30,00)")
	}
	return strconv.FormatInt(int64(math.Round(euros*100)), 10), nil
}

// Taux de TVA appliqué aux produits (20 %).
const vatPercent = 20

// withoutVAT calcule le prix HT à partir du prix TTC, arrondi au centime.
// Calcul en centimes entiers : (ttc × 100 + 60) / 120 arrondit au plus proche.
func withoutVAT(ttcCents int64) int64 {
	return (ttcCents*100 + (100+vatPercent)/2) / (100 + vatPercent)
}

// createProductScreen : fenêtre de création d'un produit (administrateur).
// Le prix TTC est saisi en euros (« 19,99 ») ; le prix HT est calculé (TVA 20 %).
func createProductScreen(s *session) screen {
	var name, description, category, priceTTC string

	build := func() *huh.Form {
		return huh.NewForm(huh.NewGroup(
			huh.NewInput().Title("Nom").Value(&name).Validate(required),
			huh.NewInput().Title("Description").Value(&description).Validate(required),
			huh.NewInput().Title("Catégorie").Value(&category).Validate(required),
			huh.NewInput().Title("Prix TTC").Value(&priceTTC).Validate(requiredPrice),
			// Sous le prix : le HT recalculé à chaque frappe (une note ne se remplit pas)
			huh.NewNote().TitleFunc(func() string {
				if requiredPrice(priceTTC) != nil {
					return fmt.Sprintf("Prix HT : -   (TVA %d %%)", vatPercent)
				}
				return fmt.Sprintf("Prix HT : %s   (TVA %d %%)", Price(withoutVAT(toCents(priceTTC))), vatPercent)
			}, &priceTTC),
		))
	}

	action := func() result {
		ttc := toCents(priceTTC)
		created, err := s.client.CreateProduct(api.Product{
			Name:          strings.TrimSpace(name),
			Description:   strings.TrimSpace(description),
			Category:      strings.TrimSpace(category),
			PriceHTCents:  withoutVAT(ttc),
			PriceTTCCents: ttc,
		})
		if err != nil {
			return result{err: err}
		}
		return result{next: s.main, info: "produit créé · " + created.Reference}
	}

	return modalForm(s, "nouveau produit", build, action)
}

// toCents convertit un prix déjà vérifié (« 19,99 ») en centimes (1999).
func toCents(text string) int64 {
	cents, _ := centsParam(text)
	value, _ := strconv.ParseInt(cents, 10, 64)
	return value
}

// requiredPrice refuse un champ vide ou un prix invalide.
func requiredPrice(value string) error {
	if err := required(value); err != nil {
		return err
	}
	return validPrice(value)
}

// validPrice accepte un champ vide ou un prix valide.
func validPrice(value string) error {
	_, err := centsParam(value)
	return err
}
