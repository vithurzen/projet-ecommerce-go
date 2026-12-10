package ui

import (
	"fmt"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"ecommerce-go/internal/ui/api"
)

// tab est un onglet de l'écran principal (catalogue, panier...).
// Son View renvoie seulement le contenu : le cadre est dessiné par tabsScreen.
type tab interface {
	screen
	Title() string
}

// Position des onglets de l'application client.
const (
	catalogTab = iota
	cartTab
	ordersTab
)

// mainScreen crée l'écran affiché après la connexion.
func mainScreen(s *session) screen {
	if s.admin {
		return homeScreen(s)
	}
	s.main = &tabsScreen{
		session: s,
		tabs:    []tab{newCatalogScreen(s), newCartScreen(s), newOrdersScreen(s)},
	}
	return s.main
}

// tabsScreen affiche les onglets en haut et l'onglet actif en dessous.
type tabsScreen struct {
	session *session
	tabs    []tab
	active  int
}

// Init recharge tous les onglets (à la connexion et au retour d'un formulaire).
func (t *tabsScreen) Init() tea.Cmd {
	var cmds []tea.Cmd
	for _, tb := range t.tabs {
		cmds = append(cmds, tb.Init())
	}
	return tea.Batch(cmds...)
}

func (t *tabsScreen) Update(msg tea.Msg) (screen, tea.Cmd) {
	key, isKey := msg.(tea.KeyPressMsg)

	// Les réponses HTTP et le spinner vont à tous les onglets :
	// chacun ne traite que ses propres messages.
	if !isKey {
		var cmds []tea.Cmd
		for _, tb := range t.tabs {
			next, cmd := tb.Update(msg)
			if next != tb {
				return next, cmd // session expirée
			}
			cmds = append(cmds, cmd)
		}
		return t, tea.Batch(cmds...)
	}

	switch key.String() {
	case "tab", "right":
		return t.show((t.active + 1) % len(t.tabs))
	case "shift+tab", "left":
		return t.show((t.active + len(t.tabs) - 1) % len(t.tabs))
	case "ctrl+d":
		return t.logout()
	}

	// Touches 1, 2, 3 : accès direct à un onglet
	if n, err := strconv.Atoi(key.String()); err == nil && n >= 1 && n <= len(t.tabs) {
		return t.show(n - 1)
	}

	// Les autres touches vont à l'onglet affiché
	next, cmd := t.tabs[t.active].Update(msg)
	if next != t.tabs[t.active] {
		return next, cmd // formulaire ouvert par l'onglet
	}
	return t, cmd
}

// show affiche un autre onglet.
func (t *tabsScreen) show(index int) (screen, tea.Cmd) {
	t.active = index
	t.session.notice = ""
	return t, nil
}

// logout ferme la session et revient à l'écran d'accès.
func (t *tabsScreen) logout() (screen, tea.Cmd) {
	s := t.session
	s.me = api.Me{}
	s.inform("déconnecté")

	// L'appel HTTP se fait en arrière-plan
	logout := func() tea.Msg {
		s.client.Logout()
		return nil
	}
	return authMenu(s), logout
}

func (t *tabsScreen) View() string {
	var titles []string
	for i, tb := range t.tabs {
		label := fmt.Sprintf("%d %s", i+1, tb.Title())
		if i == t.active {
			titles = append(titles, activeTabStyle.Render(label))
		} else {
			titles = append(titles, tabStyle.Render(label))
		}
	}

	bar := lipgloss.NewStyle().Width(widePanelWidth).Render(strings.Join(titles, " "))

	// Tous les cadres ont la hauteur du plus grand contenu : rien ne bouge en changeant d'onglet
	height := 0
	for _, tb := range t.tabs {
		height = max(height, lipgloss.Height(tb.View()))
	}
	active := t.tabs[t.active]
	content := lipgloss.NewStyle().Height(height).Render(active.View())

	return bar + "\n\n" + WidePanel(active.Title(), content)
}

// loadingMark affiche le spinner pendant un appel HTTP.
func loadingMark(loading bool, view string) string {
	if !loading {
		return ""
	}
	return "  " + view
}
