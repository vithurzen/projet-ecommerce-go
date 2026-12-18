package ui

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"

	"ecommerce-go/internal/ui/api"
)

// usersMsg est la réponse du chargement des utilisateurs.
type usersMsg struct {
	list []api.User
	err  error
}

// usersScreen est l'onglet administrateur de gestion des utilisateurs.
type usersScreen struct {
	session *session
	all     []api.User
	users   []api.User // utilisateurs affichés (après la recherche)
	search  string
	grid    *grid
	loading bool
	spinner spinner.Model
}

func newUsersScreen(s *session) *usersScreen {
	u := &usersScreen{session: s, spinner: newSpinner()}
	u.grid = newGrid(
		column{title: "ID", width: 4, right: true, style: mutedRow},
		column{title: "EMAIL"}, // prend la place restante
		// ADMIN en rouge, comme le badge de la barre d'état
		column{title: "RÔLE", width: 6, style: func(row int) lipgloss.Style {
			if u.users[row].Role == "admin" {
				return errorStyle
			}
			return textStyle
		}},
		// Compte non confirmé en ambre
		column{title: "COMPTE", width: 12, optional: true, style: func(row int) lipgloss.Style {
			if !u.users[row].Confirmed {
				return warningStyle
			}
			return mutedStyle
		}},
	)
	return u
}

func (u *usersScreen) Title() string {
	return "UTILISATEURS"
}

func (u *usersScreen) Init() tea.Cmd {
	u.loading = true
	s := u.session
	load := func() tea.Msg {
		list, err := s.client.Users()
		return usersMsg{list: list, err: err}
	}
	return tea.Batch(load, u.spinner.Tick)
}

func (u *usersScreen) Update(msg tea.Msg) (screen, tea.Cmd) {
	switch msg := msg.(type) {
	case usersMsg:
		u.loading = false
		if msg.err != nil {
			return u.session.fail(msg.err, nil), nil
		}
		u.all = msg.list
		u.showUsers()

	case spinner.TickMsg:
		if u.loading {
			var cmd tea.Cmd
			u.spinner, cmd = u.spinner.Update(msg)
			return nil, cmd
		}

	case tea.KeyPressMsg:
		return u.handleKey(msg)
	}
	return nil, nil
}

// handleKey ouvre la fenêtre de l'action demandée.
func (u *usersScreen) handleKey(msg tea.KeyPressMsg) (screen, tea.Cmd) {
	s := u.session
	switch {
	case key.Matches(msg, keys.New):
		return createUserScreen(s), nil
	case key.Matches(msg, keys.Search):
		return textSearchScreen(s, &u.search), nil
	case key.Matches(msg, keys.ClearFilter) && u.search != "":
		u.search = ""
		u.showUsers()
		return nil, nil
	}
	if len(u.users) == 0 || u.loading {
		return nil, nil
	}

	user := u.users[u.grid.cursor]
	switch {
	case key.Matches(msg, keys.Edit):
		return editUserScreen(s, user), nil
	case key.Matches(msg, keys.ConfirmUser) && !user.Confirmed:
		return askScreen(s, "confirmer le compte", "Confirmer ce compte ?", user.Email,
			func() error { return s.client.ConfirmUser(user.ID) }, "compte confirmé"), nil
	case key.Matches(msg, keys.Delete):
		return askScreen(s, "supprimer", "Supprimer cet utilisateur ?", user.Email,
			func() error { return s.client.DeleteUser(user.ID) }, "utilisateur supprimé"), nil
	}
	u.grid.handleKey(msg) // flèches
	return nil, nil
}

func (u *usersScreen) Grid() *grid {
	return u.grid
}

// Keys : raccourcis de l'onglet pour l'aide.
func (u *usersScreen) Keys() []key.Binding {
	bindings := []key.Binding{keys.New, keys.Search}
	if u.search != "" {
		bindings = append(bindings, keys.ClearFilter)
	}
	if len(u.users) == 0 {
		return bindings
	}
	bindings = append(bindings, keys.Edit)
	if !u.users[u.grid.cursor].Confirmed {
		bindings = append(bindings, keys.ConfirmUser)
	}
	return append(bindings, keys.Delete)
}

// showUsers remplit le tableau avec les utilisateurs qui correspondent à la recherche.
func (u *usersScreen) showUsers() {
	u.users = []api.User{}
	for _, user := range u.all {
		if matches(u.search, fmt.Sprint(user.ID), user.Email, user.Role, accountLabel(user.Confirmed)) {
			u.users = append(u.users, user)
		}
	}

	rows := make([][]string, len(u.users))
	for i, user := range u.users {
		rows[i] = []string{
			fmt.Sprint(user.ID),
			user.Email,
			user.Role,
			accountLabel(user.Confirmed),
		}
	}
	u.grid.setRows(rows)
}

func (u *usersScreen) Content(width, rows int) string {
	header := filterHeader(u.search, "tous les utilisateurs") + loadingMark(u.loading, u.spinner.View())
	if len(u.users) == 0 {
		return header + "\n\n" + mutedStyle.Render("aucun utilisateur")
	}
	return header + "\n\n" + u.grid.View(width, rows)
}

// Detail affiche l'utilisateur sélectionné.
func (u *usersScreen) Detail(width int) (string, string) {
	if len(u.users) == 0 {
		return "utilisateur", ""
	}
	user := u.users[u.grid.cursor]

	content := textStyle.Bold(true).Width(width).Render(user.Email) + "\n\n" +
		infoLine("Identifiant", textStyle.Render(fmt.Sprint(user.ID)), width) + "\n" +
		infoLine("Rôle", textStyle.Render(user.Role), width) + "\n" +
		infoLine("Compte", textStyle.Render(accountLabel(user.Confirmed)), width) + "\n" +
		infoLine("Créé le", textStyle.Render(shortDate(user.CreatedAt)), width)
	return fmt.Sprintf("utilisateur %d", user.ID), content
}

// accountLabel décrit l'état du compte.
func accountLabel(confirmed bool) string {
	if confirmed {
		return "confirmé"
	}
	return "non confirmé"
}

// createUserScreen : fenêtre de création d'un compte client (non confirmé).
func createUserScreen(s *session) screen {
	var email, password string

	build := func() *huh.Form {
		return huh.NewForm(huh.NewGroup(
			huh.NewInput().Title("Email").Value(&email).Validate(required),
			huh.NewInput().Title("Mot de passe").Value(&password).
				EchoMode(huh.EchoModePassword).Validate(validPassword),
		))
	}

	action := func() result {
		if err := s.client.CreateUser(strings.TrimSpace(email), password); err != nil {
			return result{err: err}
		}
		return result{next: s.main, info: "utilisateur créé"}
	}

	return modalForm(s, "nouvel utilisateur", build, action)
}

// editUserScreen : fenêtre de modification de l'email et du rôle.
func editUserScreen(s *session, user api.User) screen {
	email, role := user.Email, user.Role

	build := func() *huh.Form {
		return huh.NewForm(huh.NewGroup(
			huh.NewInput().Title("Email").Value(&email).Validate(required),
			huh.NewSelect[string]().Title("Rôle").
				Options(huh.NewOption("client", "client"), huh.NewOption("admin", "admin")).
				Value(&role),
		))
	}

	action := func() result {
		if err := s.client.UpdateUser(user.ID, strings.TrimSpace(email), role); err != nil {
			return result{err: err}
		}
		return result{next: s.main, info: "utilisateur modifié"}
	}

	return modalForm(s, fmt.Sprintf("utilisateur %d", user.ID), build, action)
}

// askScreen demande oui / non avant une action, puis l'exécute si la réponse est oui.
// subject (l'email concerné) est affiché sous la question.
func askScreen(s *session, title, question, subject string, do func() error, info string) screen {
	var yes bool

	build := func() *huh.Form {
		return huh.NewForm(huh.NewGroup(
			huh.NewConfirm().Title(question).Description(subject).Affirmative("Oui").Negative("Non").Value(&yes),
		))
	}

	action := func() result {
		if !yes {
			return result{next: s.main}
		}
		if err := do(); err != nil {
			return result{err: err}
		}
		return result{next: s.main, info: info}
	}

	return modalForm(s, title, build, action)
}

// modalForm crée un formulaire ouvert par-dessus les onglets : esc revient aux onglets.
func modalForm(s *session, title string, build func() *huh.Form, action func() result) screen {
	f := newFormScreen(s, title, build, action)
	f.back = func() screen { return s.main }
	return f
}
