package ui

import (
	"strings"
	"time"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"ecommerce-go/internal/ui/api"
)

// Nom écrit avec les lettres gothiques Unicode (Fraktur) : aucune police à installer.
const appName = "𝕯𝖆𝖗𝖐𝕮𝖆𝖗𝖙 𝕺𝖋 𝕯𝖊𝖆𝖙𝖍"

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
	notice    string // message temporaire affiché dans la barre d'état
	noticeErr bool
	noticeID  int         // numéro du message, pour ne pas effacer un message plus récent
	main      *tabsScreen // écran à onglets du client connecté
	width     int         // taille du terminal
	height    int
	originX   int // position de l'écran affiché dans le terminal (pour la souris)
	originY   int
}

// showLogo indique s'il y a assez de hauteur pour afficher le logo.
func (s *session) showLogo() bool {
	return s.height >= 32
}

// inform affiche un message de succès sous l'écran.
func (s *session) inform(text string) {
	s.notice = text
	s.noticeErr = false
	s.noticeID++
}

// fail affiche une erreur et renvoie l'écran à afficher ensuite :
// current, ou l'écran d'accès si la session a expiré.
func (s *session) fail(err error, current screen) screen {
	s.notice = err.Error()
	s.noticeErr = true
	s.noticeID++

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

// Durée d'affichage des messages.
const (
	infoDuration  = 3 * time.Second
	errorDuration = 6 * time.Second
)

// clearNoticeMsg demande d'effacer le message numéro id.
type clearNoticeMsg struct {
	id int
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
	case clearNoticeMsg:
		// On n'efface que si aucun message plus récent n'est arrivé entre-temps
		if msg.id == a.session.noticeID {
			a.session.notice = ""
		}
		return a, nil
	}

	s := a.session
	before := s.noticeID
	next, cmd := a.screen.Update(msg)

	// Nouvel écran : on l'initialise
	if next != a.screen {
		a.screen = next
		cmd = tea.Batch(cmd, next.Init())
	}

	// Nouveau message : on programme son effacement
	if s.noticeID != before && s.notice != "" {
		duration := infoDuration
		if s.noticeErr {
			duration = errorDuration
		}
		id := s.noticeID
		clear := tea.Tick(duration, func(time.Time) tea.Msg { return clearNoticeMsg{id: id} })
		cmd = tea.Batch(cmd, clear)
	}
	return a, cmd
}

func (a *App) View() tea.View {
	width, height := a.session.width, a.session.height

	// Logo fixe en haut de l'écran (caché si le terminal est trop petit)
	logo := ""
	if a.session.showLogo() {
		brand := Logo()
		if a.session.me.ID == 0 {
			brand = lipgloss.JoinVertical(lipgloss.Center, Logo(), "", panelTitleStyle.Render(appName))
		}
		logo = lipgloss.PlaceHorizontal(width, lipgloss.Center, "\n"+brand) + "\n"
	}

	// Écran centré dans l'espace restant (au-dessus de la barre d'état).
	// Sa position est gardée : un clic de souris est converti en position dans l'écran.
	top := lipgloss.Height(logo) - 1 // lignes occupées par le logo (0 sans logo)
	free := max(height-2-top, 0)
	screenView := a.screen.View()
	x := max((width-lipgloss.Width(screenView))/2, 0)
	y := max((free-lipgloss.Height(screenView))/2, 0)
	a.session.originX, a.session.originY = x, top+y

	body := lipgloss.NewStyle().
		Width(width).Height(free).MaxHeight(free).
		PaddingLeft(x).PaddingTop(y).
		Render(screenView)

	// Barre d'état collée en bas
	view := tea.NewView(logo + body + "\n" + a.statusBar())
	view.AltScreen = true
	view.BackgroundColor = colorBackground

	// Souris (clic et molette) sur l'écran à onglets seulement :
	// ailleurs, on garde la sélection de texte du terminal
	if _, ok := a.screen.(*tabsScreen); ok {
		view.MouseMode = tea.MouseModeCellMotion
	}
	return view
}

// noticeView affiche le message en cours : vert si succès, rouge si erreur.
// MaxWidth coupe un message trop long pour la barre d'état.
func (a *App) noticeView(width int) string {
	if a.session.noticeErr {
		return errorStyle.MaxWidth(width).Render("✗ " + a.session.notice)
	}
	return accentStyle.MaxWidth(width).Render("› " + a.session.notice + "_")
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

	// Un message récent prend la place des raccourcis
	if a.session.notice != "" {
		shortcuts = a.noticeView(a.session.width - 4 - lipgloss.Width(user))
	}

	// Espace pour coller les raccourcis à droite
	gap := max(a.session.width-2-lipgloss.Width(user)-lipgloss.Width(shortcuts), 2)

	separator := borderStyle.Render(strings.Repeat("─", a.session.width))

	if a.session.me.ID != 0 {
		name := panelTitleStyle.Render(appName)
		left := (gap - lipgloss.Width(name)) / 2
		right := gap - lipgloss.Width(name) - left
		if left >= 2 && right >= 2 {
			return separator + "\n " + user + strings.Repeat(" ", left) + name + strings.Repeat(" ", right) + shortcuts
		}
	}

	return separator + "\n " + user + strings.Repeat(" ", gap) + shortcuts
}

// shortcut affiche une touche et son action : esc retour
func shortcut(key, action string) string {
	return keyStyle.Render(key) + " " + descStyle.Render(action)
}
