package ui

import (
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"ecommerce-go/internal/ui/api"
)

// result est la réponse d'une action (souvent un appel HTTP).
type result struct {
	next screen  // écran suivant (nil = rester sur place)
	info string  // message de succès
	err  error   // erreur à afficher
	me   *api.Me // nouveau compte connecté (connexion / déconnexion)
	quit bool    // quitter l'application
}

// formScreen est un écran composé d'un formulaire Huh.
// Une fois le formulaire validé, l'action est lancée en arrière-plan.
type formScreen struct {
	session *session
	title   string
	build   func() *huh.Form // recrée le formulaire (les valeurs sont gardées)
	action  func() result    // exécutée dans un tea.Cmd
	back    func() screen    // écran précédent (touche esc), nil si aucun

	form    *huh.Form
	loading bool
	spinner spinner.Model
}

func newFormScreen(s *session, title string, build func() *huh.Form, action func() result) *formScreen {
	f := &formScreen{
		session: s,
		title:   title,
		build:   build,
		action:  action,
		spinner: newSpinner(),
	}
	f.reset()
	return f
}

// Init recrée le formulaire : utile quand on revient sur un écran déjà validé.
func (f *formScreen) Init() tea.Cmd {
	return f.reset()
}

func (f *formScreen) Update(msg tea.Msg) (screen, tea.Cmd) {
	switch msg := msg.(type) {
	case result:
		return f.handleResult(msg)

	case spinner.TickMsg:
		if f.loading {
			var cmd tea.Cmd
			f.spinner, cmd = f.spinner.Update(msg)
			return f, cmd
		}

	case tea.KeyPressMsg:
		if key.Matches(msg, keys.Back) && f.back != nil && !f.loading {
			f.session.notice = ""
			return f.back(), nil
		}
	}

	if f.loading {
		return f, nil
	}

	model, cmd := f.form.Update(msg)
	f.form = model.(*huh.Form)

	// Formulaire validé : on lance l'action
	if f.form.State == huh.StateCompleted {
		f.loading = true
		f.session.notice = ""
		action := func() tea.Msg { return f.action() }
		return f, tea.Batch(action, f.spinner.Tick)
	}
	return f, cmd
}

// ShortHelp : raccourcis des formulaires pour la barre d'état.
func (f *formScreen) ShortHelp() []key.Binding {
	bindings := []key.Binding{keys.Submit, keys.NextField}
	if f.back != nil {
		bindings = append(bindings, keys.Back)
	}
	return append(bindings, keys.Quit)
}

func (f *formScreen) FullHelp() [][]key.Binding {
	return [][]key.Binding{f.ShortHelp()}
}

// handleResult applique la réponse de l'action.
func (f *formScreen) handleResult(r result) (screen, tea.Cmd) {
	f.loading = false
	s := f.session

	if r.quit {
		return f, tea.Quit
	}

	if r.err != nil {
		// Session expirée : retour à l'écran d'accès
		if next := s.fail(r.err, f); next != f {
			return next, nil
		}

		// On recrée le formulaire pour pouvoir corriger
		return f, f.reset()
	}

	s.notice = r.info
	s.noticeErr = false
	if r.me != nil {
		s.me = *r.me
	}
	if r.next == nil {
		return f, f.reset()
	}
	return r.next, nil
}

// reset recrée le formulaire (les valeurs saisies sont gardées).
func (f *formScreen) reset() tea.Cmd {
	f.form = f.build().
		WithTheme(huh.ThemeFunc(formTheme)).
		WithWidth(panelWidth - 6). // place laissée par la bordure et les marges du panneau
		WithShowHelp(false)        // les raccourcis sont dans la barre d'état
	return f.form.Init()
}

func (f *formScreen) View() string {
	if f.loading {
		return Panel(f.title, f.spinner.View()+mutedStyle.Render(" transmission en cours..."))
	}
	return Panel(f.title, f.form.View())
}
