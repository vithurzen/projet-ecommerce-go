package ui

import (
	"errors"
	"math"
	"strconv"
	"strings"

	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"ecommerce-go/internal/ui/api"
)

// searchScreen : recherche de produits (tous les champs sont facultatifs).
func searchScreen(s *session) screen {
	var name, description, category, priceHT, priceTTC string

	build := func() *huh.Form {
		return huh.NewForm(huh.NewGroup(
			huh.NewInput().Title("Nom").Value(&name),
			huh.NewInput().Title("Description").Value(&description),
			huh.NewInput().Title("Catégorie").Value(&category),
			huh.NewInput().Title("Prix HT exact").Placeholder("30,00").
				Value(&priceHT).Validate(validPrice),
			huh.NewInput().Title("Prix TTC exact").Placeholder("36,00").
				Value(&priceTTC).Validate(validPrice),
		))
	}

	// f est déclaré avant l'action pour que la liste puisse revenir sur cet écran
	var f *formScreen

	action := func() result {
		ht, _ := centsParam(priceHT)
		ttc, _ := centsParam(priceTTC)

		list, err := s.client.SearchProducts(name, description, category, ht, ttc)
		if err != nil {
			return result{err: err}
		}
		if len(list) == 0 {
			return result{info: "aucun produit trouvé"}
		}
		return result{next: newProductsScreen(s, list, f)}
	}

	f = newFormScreen(s, "recherche", build, action)
	f.back = func() screen { return homeScreen(s) }
	return f
}

// productsScreen affiche le résultat d'une recherche dans un tableau.
type productsScreen struct {
	session  *session
	products []api.Product
	table    table.Model
	back     screen // formulaire de recherche
}

func newProductsScreen(s *session, list []api.Product, back screen) *productsScreen {
	columns := []table.Column{
		{Title: "RÉFÉRENCE", Width: 10},
		{Title: "NOM", Width: 22},
		{Title: "CATÉGORIE", Width: 12},
		{Title: alignRight("PRIX TTC", 10), Width: 10},
	}

	rows := make([]table.Row, len(list))
	for i, p := range list {
		rows[i] = table.Row{p.Reference, p.Name, p.Category, alignRight(Price(p.PriceTTCCents), 10)}
	}

	return &productsScreen{session: s, products: list, table: newTable(columns, rows), back: back}
}

func (p *productsScreen) Init() tea.Cmd {
	return nil
}

func (p *productsScreen) Update(msg tea.Msg) (screen, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok {
		switch key.String() {
		case "esc":
			p.session.notice = ""
			return p.back, nil
		case "enter":
			p.session.notice = ""
			product := p.products[p.table.Cursor()]
			return addToCartScreen(p.session, product, p), nil
		}
	}

	var cmd tea.Cmd
	p.table, cmd = p.table.Update(msg)
	return p, cmd
}

func (p *productsScreen) View() string {
	selected := p.products[p.table.Cursor()]
	description := mutedStyle.Width(tableWidth).Render(selected.Description)

	hints := shortcut("↑↓", "naviguer") + "   " + shortcut("entrée", "ajouter au panier")

	content := textStyle.Render(p.table.View()) + "\n\n" + description + "\n\n" + hints
	return WidePanel("produits", content)
}

// addToCartScreen : choix de la quantité avant l'ajout au panier.
func addToCartScreen(s *session, p api.Product, back screen) screen {
	quantity := "1"

	build := func() *huh.Form {
		return huh.NewForm(huh.NewGroup(
			huh.NewInput().Title("Quantité").
				Description(p.Name + " · " + Price(p.PriceTTCCents)).
				Value(&quantity).Validate(validQuantity),
		))
	}

	action := func() result {
		q, _ := strconv.ParseInt(strings.TrimSpace(quantity), 10, 64)
		if err := s.client.AddToCart(p.ID, q); err != nil {
			return result{err: err}
		}
		return result{next: back, info: p.Name + " ajouté au panier"}
	}

	f := newFormScreen(s, "ajout au panier", build, action)
	f.back = func() screen { return back }
	return f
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

// validPrice accepte un champ vide ou un prix valide.
func validPrice(value string) error {
	_, err := centsParam(value)
	return err
}

// validQuantity exige un entier supérieur à zéro.
func validQuantity(value string) error {
	q, err := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
	if err != nil || q <= 0 {
		return errors.New("entier supérieur à zéro")
	}
	return nil
}
