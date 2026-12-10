package ui

import (
	"fmt"
	"strconv"
	"strings"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"ecommerce-go/internal/ui/api"
)

// tab est un onglet de l'écran principal (catalogue, panier...).
// L'onglet fournit son contenu ; le cadre et la mise en page sont faits par tabsScreen.
type tab interface {
	Init() tea.Cmd
	// Update renvoie l'écran à afficher à la place des onglets (nil = rester).
	Update(msg tea.Msg) (screen, tea.Cmd)
	Title() string
	// Content est la partie principale (tableau), sur width colonnes et rows lignes de tableau.
	Content(width, rows int) string
	// Detail est la fiche affichée à droite quand le terminal est assez large.
	Detail(width int) (title, content string)
	// Keys donne les raccourcis propres à l'onglet, pour l'aide.
	Keys() []key.Binding
	// Grid donne le tableau de l'onglet (pour la molette de la souris).
	Grid() *grid
}

// Mise en page selon la taille du terminal.
const (
	maxWidth    = 140 // au-delà, on n'étire plus
	wideMin     = 110 // largeur minimale pour afficher la fiche à droite
	detailWidth = 38  // largeur de la fiche (cadre compris)
	maxRows     = 10  // lignes de tableau au maximum
)

// Position des onglets de l'application client.
const (
	catalogTab = iota
	cartTab
	ordersTab
)

// mainScreen crée l'écran affiché après la connexion : les onglets client ou administrateur.
func mainScreen(s *session) screen {
	tabs := []tab{newCatalogScreen(s), newCartScreen(s), newOrdersScreen(s)}
	if s.admin {
		tabs = []tab{newUsersScreen(s), newCatalogScreen(s), newAdminOrdersScreen(s)}
	}
	s.main = &tabsScreen{session: s, tabs: tabs}
	return s.main
}

// tabsScreen affiche les onglets en haut et l'onglet actif en dessous.
type tabsScreen struct {
	session *session
	tabs    []tab
	active  int
	modal   screen // fenêtre ouverte par-dessus les onglets (nil si aucune)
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
	// Souris : ignorée quand une fenêtre est ouverte
	if mouse, ok := msg.(tea.MouseMsg); ok {
		if t.modal == nil {
			t.handleMouse(mouse)
		}
		return t, nil
	}

	if t.modal != nil {
		return t.updateModal(msg)
	}
	pressed, isKey := msg.(tea.KeyPressMsg)

	// Les réponses HTTP et le spinner vont à tous les onglets :
	// chacun ne traite que ses propres messages.
	if !isKey {
		var cmds []tea.Cmd
		for _, tb := range t.tabs {
			next, cmd := tb.Update(msg)
			if next != nil {
				return next, cmd // session expirée
			}
			cmds = append(cmds, cmd)
		}
		return t, tea.Batch(cmds...)
	}

	switch {
	case key.Matches(pressed, keys.NextTab):
		return t.show((t.active + 1) % len(t.tabs))
	case key.Matches(pressed, keys.PrevTab):
		return t.show((t.active + len(t.tabs) - 1) % len(t.tabs))
	case key.Matches(pressed, keys.JumpTab):
		n, _ := strconv.Atoi(pressed.String()) // touche 1, 2 ou 3
		return t.show(n - 1)
	case key.Matches(pressed, keys.Logout):
		return t.logout()
	case key.Matches(pressed, keys.Help):
		return t.open(&helpScreen{back: t, groups: t.FullHelp()}, nil)
	}

	// Les autres touches vont à l'onglet affiché
	next, cmd := t.tabs[t.active].Update(msg)
	if next != nil {
		return t.open(next, cmd) // formulaire ou détail ouvert par l'onglet
	}
	return t, cmd
}

// open affiche une fenêtre par-dessus les onglets.
func (t *tabsScreen) open(window screen, cmd tea.Cmd) (screen, tea.Cmd) {
	t.modal = window
	return t, tea.Batch(cmd, window.Init())
}

// updateModal envoie les messages à la fenêtre ouverte.
func (t *tabsScreen) updateModal(msg tea.Msg) (screen, tea.Cmd) {
	var cmds []tea.Cmd

	// Les réponses HTTP des onglets continuent d'arriver derrière la fenêtre
	if _, isKey := msg.(tea.KeyPressMsg); !isKey {
		for _, tb := range t.tabs {
			next, cmd := tb.Update(msg)
			if next != nil {
				return next, cmd // session expirée
			}
			cmds = append(cmds, cmd)
		}
	}

	next, cmd := t.modal.Update(msg)
	cmds = append(cmds, cmd)

	switch next {
	case t.modal: // la fenêtre reste ouverte
		return t, tea.Batch(cmds...)
	case t: // la fenêtre se ferme : on recharge les onglets
		t.modal = nil
		return t, tea.Batch(append(cmds, t.Init())...)
	default: // un autre écran (session expirée)
		return next, tea.Batch(cmds...)
	}
}

// show affiche un autre onglet.
func (t *tabsScreen) show(index int) (screen, tea.Cmd) {
	t.active = index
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
	if t.modal == nil {
		return t.tabsView()
	}
	return overlay(t.tabsView(), t.modal.View())
}

// overlay pose une fenêtre au centre d'un fond assombri, avec les calques Lip Gloss.
func overlay(background, window string) string {
	// Marge vide autour de la fenêtre, pour la détacher du fond
	window = lipgloss.NewStyle().Padding(1, 2).Render(window)

	// Fond assombri : on retire ses couleurs et on l'écrit en gris foncé.
	// Il est agrandi si besoin pour que la fenêtre tienne dedans.
	width := max(lipgloss.Width(background), lipgloss.Width(window))
	height := max(lipgloss.Height(background), lipgloss.Height(window))
	dim := lipgloss.NewStyle().
		Foreground(colorBorder).
		Width(width).
		Height(height).
		Render(ansi.Strip(background))

	x := (width - lipgloss.Width(window)) / 2
	y := (height - lipgloss.Height(window)) / 2

	view := lipgloss.NewCompositor(
		lipgloss.NewLayer(dim),
		lipgloss.NewLayer(window).X(x).Y(y).Z(1), // Z(1) : au-dessus du fond
	).Render()

	// Le compositeur retire les espaces en fin de ligne : on redonne à toutes
	// les lignes la même largeur, sinon le centrage de l'écran les décale.
	return lipgloss.NewStyle().Width(width).Render(view)
}

// tabsView dessine la barre d'onglets et l'onglet actif.
func (t *tabsScreen) tabsView() string {
	s := t.session

	// Largeur utilisée : tout le terminal, sans dépasser maxWidth
	total := min(max(s.width-4, 40), maxWidth)
	wide := s.width >= wideMin
	listWidth := total
	if wide {
		listWidth = total - detailWidth - 1 // 1 espace entre les deux cadres
	}

	// Lignes de tableau qui tiennent en hauteur
	free := s.height - 14
	if s.showLogo() {
		free -= 6
	}
	rows := min(max(free, 3), maxRows)

	// Tous les cadres ont la hauteur du plus grand contenu : rien ne bouge en changeant d'onglet
	height := 0
	for _, tb := range t.tabs {
		height = max(height, lipgloss.Height(tb.Content(listWidth-6, rows)))
		if wide {
			_, detail := tb.Detail(detailWidth - 6)
			height = max(height, lipgloss.Height(detail))
		}
	}
	fill := lipgloss.NewStyle().Height(height)

	active := t.tabs[t.active]
	view := panel(active.Title(), fill.Render(active.Content(listWidth-6, rows)), listWidth)

	// Terminal large : la fiche détail à droite
	if wide {
		title, detail := active.Detail(detailWidth - 6)
		view = lipgloss.JoinHorizontal(lipgloss.Top, view, " ", panel(title, fill.Render(detail), detailWidth))
	}

	return t.tabBar(total) + "\n\n" + view
}

// tabBar affiche les titres des onglets, l'onglet actif surligné.
func (t *tabsScreen) tabBar(width int) string {
	var titles []string
	for i := range t.tabs {
		titles = append(titles, t.tabLabel(i))
	}
	return lipgloss.NewStyle().Width(width).Render(strings.Join(titles, " "))
}

// tabLabel dessine le titre d'un onglet : 2 PANIER (3)
// Onglet actif : surligné. Autres onglets : le chiffre (la touche) en vert, comme dans l'aide.
func (t *tabsScreen) tabLabel(i int) string {
	number := fmt.Sprint(i + 1)
	if i == t.active {
		return activeTabStyle.Render(number + " " + t.tabs[i].Title())
	}
	return tabStyle.Render(keyStyle.Render(number) + " " + mutedStyle.Render(t.tabs[i].Title()))
}

// ShortHelp : raccourcis affichés dans la barre d'état (ceux de la fenêtre si elle est ouverte).
func (t *tabsScreen) ShortHelp() []key.Binding {
	if window, ok := t.modal.(help.KeyMap); ok {
		return window.ShortHelp()
	}
	return append(t.tabs[t.active].Keys(), keys.NextTab, keys.Help)
}

// FullHelp : aide complète (touche ?), en deux colonnes :
// la navigation à gauche, les actions de l'onglet et du compte à droite.
func (t *tabsScreen) FullHelp() [][]key.Binding {
	navigation := []key.Binding{keys.Up, keys.Down, keys.PageUp, keys.PageDown,
		keys.NextTab, keys.PrevTab, keys.JumpTab}
	actions := append(t.tabs[t.active].Keys(), keys.Help, keys.Logout, keys.Quit)
	return [][]key.Binding{navigation, actions}
}

// loadingMark affiche le spinner pendant un appel HTTP.
func loadingMark(loading bool, view string) string {
	if !loading {
		return ""
	}
	return "  " + view
}
