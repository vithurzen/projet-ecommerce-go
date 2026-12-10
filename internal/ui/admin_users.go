package ui

import (
	"fmt"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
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
	users   []api.User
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
		u.users = msg.list
		u.showUsers()

	case spinner.TickMsg:
		if u.loading {
			var cmd tea.Cmd
			u.spinner, cmd = u.spinner.Update(msg)
			return nil, cmd
		}

	case tea.KeyPressMsg:
		u.grid.handleKey(msg) // flèches
	}
	return nil, nil
}

func (u *usersScreen) Grid() *grid {
	return u.grid
}

// Keys : raccourcis de l'onglet pour l'aide.
func (u *usersScreen) Keys() []key.Binding {
	return nil
}

// showUsers remplit le tableau.
func (u *usersScreen) showUsers() {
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
	mark := loadingMark(u.loading, u.spinner.View())
	if len(u.users) == 0 {
		return mutedStyle.Render("aucun utilisateur") + mark
	}
	return u.grid.View(width, rows) + mark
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
