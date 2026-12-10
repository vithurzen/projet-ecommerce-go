package ui

import (
	"strings"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"ecommerce-go/internal/ui/api"
)

// screen est un écran de l'application (connexion, panier...).
type screen interface {
	Init() tea.Cmd
	Update(msg tea.Msg) (screen, tea.Cmd)
	View() string
}

// session contient l'état partagé par tous les écrans.
type session struct {
	client    *api.Client
	admin     bool   // true pour l'application d'administration
	me        api.Me // compte connecté (ID 0 si personne)
	notice    string // message affiché sous l'écran
	noticeErr bool
	main      *tabsScreen // écran à onglets du client connecté
	width     int         // taille du terminal
	height    int
}

// showLogo indique s'il y a assez de hauteur pour afficher le logo.
func (s *session) showLogo() bool {
	return s.height >= 32
}

// inform affiche un message de succès sous l'écran.
func (s *session) inform(text string) {
	s.notice = text
	s.noticeErr = false
}

// fail affiche une erreur et renvoie l'écran à afficher ensuite :
// current, ou l'écran d'accès si la session a expiré.
func (s *session) fail(err error, current screen) screen {
	s.notice = err.Error()
	s.noticeErr = true

	if api.IsUnauthorized(err) && s.me.ID != 0 {
		s.me = api.Me{}
		s.client.SetToken("")
		s.notice = "session expirée, reconnectez-vous"
		return startScreen(s)
	}
	return current
}

// App est le modèle Bubble Tea racine.
type App struct {
	session *session
	screen  screen
	help    help.Model // affichage des raccourcis dans la barre d'état
}

// NewClientApp crée l'application client.
func NewClientApp() *App {
	return newApp(false)
}

// NewAdminApp crée l'application d'administration.
func NewAdminApp() *App {
	return newApp(true)
}

func newApp(admin bool) *App {
	s := &session{client: api.New(), admin: admin}
	return &App{session: s, screen: startScreen(s), help: newHelp()}
}

// startScreen est l'écran affiché quand personne n'est connecté.
func startScreen(s *session) screen {
	return authMenu(s)
}

func (a *App) Init() tea.Cmd {
	return a.screen.Init()
}

func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.session.width = msg.Width
		a.session.height = msg.Height
	case tea.KeyPressMsg:
		if key.Matches(msg, keys.Quit) {
			return a, tea.Quit
		}
	}

	next, cmd := a.screen.Update(msg)

	// Nouvel écran : on l'initialise
	if next != a.screen {
		a.screen = next
		cmd = tea.Batch(cmd, next.Init())
	}
	return a, cmd
}

func (a *App) View() tea.View {
	width, height := a.session.width, a.session.height

	// Logo fixe en haut de l'écran (caché si le terminal est trop petit)
	logo := ""
	if a.session.showLogo() {
		logo = lipgloss.PlaceHorizontal(width, lipgloss.Center, "\n"+Logo()) + "\n"
	}

	// Panneau et message centrés dans l'espace restant (au-dessus de la barre d'état)
	content := lipgloss.JoinVertical(lipgloss.Center, a.screen.View(), a.noticeView())
	free := max(height-2-lipgloss.Height(logo)+1, 0)
	body := lipgloss.Place(width, free, lipgloss.Center, lipgloss.Center, content)

	// Barre d'état collée en bas
	view := tea.NewView(logo + body + "\n" + a.statusBar())
	view.AltScreen = true
	view.BackgroundColor = colorBackground
	return view
}

// noticeView affiche le dernier message (succès ou erreur) sous le panneau.
func (a *App) noticeView() string {
	line := lipgloss.NewStyle().Width(panelWidth).PaddingLeft(1)

	switch {
	case a.session.notice == "":
		return line.Render("")
	case a.session.noticeErr:
		return line.Render(errorStyle.Render("✗ " + a.session.notice))
	default:
		return line.Render(accentStyle.Render("› " + a.session.notice + "_"))
	}
}

// statusBar affiche le compte connecté à gauche et les raccourcis à droite.
func (a *App) statusBar() string {
	user := mutedStyle.Render("○ hors ligne")
	badge := ""
	if a.session.me.ID != 0 {
		badge = clientBadgeStyle.Render("CLIENT")
		if a.session.me.Role == "admin" {
			badge = adminBadgeStyle.Render("ADMIN")
		}
		user = badge + " " + textStyle.Render(a.session.me.Email)
	}

	// Raccourcis de l'écran affiché (bubbles/help)
	shortcuts := ""
	if km, ok := a.screen.(help.KeyMap); ok {
		a.help.SetWidth(0) // 0 = sans limite, pour mesurer la largeur complète
		shortcuts = a.help.ShortHelpView(km.ShortHelp())

		// Terminal étroit : on ne garde que le badge du rôle,
		// puis help coupe les raccourcis qui ne tiennent pas (…)
		if a.session.width-4-lipgloss.Width(user)-lipgloss.Width(shortcuts) < 0 && badge != "" {
			user = badge
		}
		a.help.SetWidth(a.session.width - 4 - lipgloss.Width(user))
		shortcuts = a.help.ShortHelpView(km.ShortHelp())
	}

	// Espace pour coller les raccourcis à droite
	gap := max(a.session.width-2-lipgloss.Width(user)-lipgloss.Width(shortcuts), 2)

	separator := borderStyle.Render(strings.Repeat("─", a.session.width))
	return separator + "\n " + user + strings.Repeat(" ", gap) + shortcuts
}

// shortcut affiche une touche et son action : esc retour
func shortcut(key, action string) string {
	return keyStyle.Render(key) + " " + descStyle.Render(action)
}
