package ui

import (
	"errors"
	"strings"

	"charm.land/huh/v2"

	"ecommerce-go/internal/ui/api"
)

// authMenu est le menu affiché quand personne n'est connecté.
func authMenu(s *session) screen {
	var choice string

	build := func() *huh.Form {
		return huh.NewForm(huh.NewGroup(
			huh.NewSelect[string]().
				Title("Que voulez-vous faire ?").
				Options(
					huh.NewOption("Se connecter", "login"),
					huh.NewOption("Quitter", "quit"),
				).
				Value(&choice),
		))
	}

	action := func() result {
		switch choice {
		case "login":
			return result{next: loginScreen(s)}
		default:
			return result{quit: true}
		}
	}

	return newFormScreen(s, "accès", build, action)
}

// loginScreen : connexion avec email et mot de passe.
func loginScreen(s *session) screen {
	var email, password string

	build := func() *huh.Form {
		return huh.NewForm(huh.NewGroup(
			huh.NewInput().Title("Email").Value(&email).Validate(required),
			huh.NewInput().Title("Mot de passe").Value(&password).
				EchoMode(huh.EchoModePassword).Validate(required),
		))
	}

	action := func() result {
		if err := s.client.Login(strings.TrimSpace(email), password); err != nil {
			return result{err: err}
		}

		me, err := s.client.Me()
		if err != nil {
			return result{err: err}
		}

		// L'application admin refuse les comptes clients
		if s.admin && me.Role != "admin" {
			s.client.Logout()
			return result{err: errors.New("accès réservé aux administrateurs")}
		}

		return result{next: homeScreen(s), me: &me, info: "connexion établie"}
	}

	f := newFormScreen(s, "connexion", build, action)
	f.back = func() screen { return authMenu(s) }
	return f
}

// homeScreen est le menu principal une fois connecté.
func homeScreen(s *session) screen {
	var choice string

	build := func() *huh.Form {
		return huh.NewForm(huh.NewGroup(
			huh.NewSelect[string]().
				Title("Menu principal").
				Options(
					huh.NewOption("Se déconnecter", "logout"),
					huh.NewOption("Quitter", "quit"),
				).
				Value(&choice),
		))
	}

	action := func() result {
		switch choice {
		case "logout":
			s.client.Logout()
			return result{next: authMenu(s), me: &api.Me{}, info: "déconnecté"}
		default:
			return result{quit: true}
		}
	}

	return newFormScreen(s, "accueil", build, action)
}

// required refuse un champ vide.
func required(value string) error {
	if strings.TrimSpace(value) == "" {
		return errors.New("champ obligatoire")
	}
	return nil
}
