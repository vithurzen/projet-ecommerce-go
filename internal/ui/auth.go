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
		options := []huh.Option[string]{huh.NewOption("Se connecter", "login")}

		// Seuls les clients peuvent créer leur compte
		if !s.admin {
			options = append(options,
				huh.NewOption("Créer un compte", "register"),
				huh.NewOption("Confirmer un compte", "confirm"),
			)
		}
		options = append(options,
			huh.NewOption("Mot de passe oublié", "forgot"),
			huh.NewOption("Quitter", "quit"),
		)

		return huh.NewForm(huh.NewGroup(
			huh.NewSelect[string]().
				Title("Que voulez-vous faire ?").
				Options(options...).
				Value(&choice),
		))
	}

	action := func() result {
		switch choice {
		case "login":
			return result{next: loginScreen(s)}
		case "register":
			return result{next: registerScreen(s)}
		case "confirm":
			return result{next: confirmScreen(s, "")}
		case "forgot":
			return result{next: forgotScreen(s)}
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

// registerScreen : création d'un compte client.
func registerScreen(s *session) screen {
	var email, password, again string

	build := func() *huh.Form {
		return huh.NewForm(huh.NewGroup(
			huh.NewInput().Title("Email").Value(&email).Validate(required),
			huh.NewInput().Title("Mot de passe").Description("8 à 72 caractères").
				Value(&password).EchoMode(huh.EchoModePassword).Validate(validPassword),
			huh.NewInput().Title("Confirmer le mot de passe").Value(&again).
				EchoMode(huh.EchoModePassword).Validate(func(v string) error {
				if v != password {
					return errors.New("les mots de passe sont différents")
				}
				return nil
			}),
		))
	}

	action := func() result {
		email = strings.TrimSpace(email)
		if err := s.client.Register(email, password); err != nil {
			return result{err: err}
		}
		return result{next: confirmScreen(s, email), info: "code de confirmation envoyé par email"}
	}

	f := newFormScreen(s, "inscription", build, action)
	f.back = func() screen { return authMenu(s) }
	return f
}

// confirmScreen : confirmation du compte avec le code reçu par email.
func confirmScreen(s *session, email string) screen {
	var code string

	build := func() *huh.Form {
		return huh.NewForm(huh.NewGroup(
			huh.NewInput().Title("Email").Value(&email).Validate(required),
			huh.NewInput().Title("Code reçu par email").Value(&code).Validate(required),
		))
	}

	action := func() result {
		if err := s.client.Confirm(strings.TrimSpace(email), strings.TrimSpace(code)); err != nil {
			return result{err: err}
		}
		return result{next: loginScreen(s), info: "compte confirmé, vous pouvez vous connecter"}
	}

	f := newFormScreen(s, "confirmation", build, action)
	f.back = func() screen { return authMenu(s) }
	return f
}

// forgotScreen : demande d'un code de réinitialisation par email.
func forgotScreen(s *session) screen {
	var email string

	build := func() *huh.Form {
		return huh.NewForm(huh.NewGroup(
			huh.NewInput().Title("Email du compte").Value(&email).Validate(required),
		))
	}

	action := func() result {
		email = strings.TrimSpace(email)
		if err := s.client.ForgotPassword(email); err != nil {
			return result{err: err}
		}
		return result{next: resetScreen(s, email), info: "si le compte existe, un code a été envoyé"}
	}

	f := newFormScreen(s, "mot de passe oublié", build, action)
	f.back = func() screen { return authMenu(s) }
	return f
}

// resetScreen : nouveau mot de passe avec le code reçu par email.
func resetScreen(s *session, email string) screen {
	var code, password string

	build := func() *huh.Form {
		return huh.NewForm(huh.NewGroup(
			huh.NewInput().Title("Email").Value(&email).Validate(required),
			huh.NewInput().Title("Code reçu par email").Value(&code).Validate(required),
			huh.NewInput().Title("Nouveau mot de passe").Description("8 à 72 caractères").
				Value(&password).EchoMode(huh.EchoModePassword).Validate(validPassword),
		))
	}

	action := func() result {
		err := s.client.ResetPassword(strings.TrimSpace(email), strings.TrimSpace(code), password)
		if err != nil {
			return result{err: err}
		}
		return result{next: loginScreen(s), info: "mot de passe modifié, reconnectez-vous"}
	}

	f := newFormScreen(s, "nouveau mot de passe", build, action)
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
				Options(homeOptions(s)...).
				Value(&choice),
		))
	}

	action := func() result {
		switch choice {
		case "catalogue":
			return result{next: searchScreen(s)}
		case "panier":
			return openCart(s, "")
		case "commandes":
			return openOrders(s)
		case "logout":
			s.client.Logout()
			return result{next: authMenu(s), me: &api.Me{}, info: "déconnecté"}
		default:
			return result{quit: true}
		}
	}

	return newFormScreen(s, "accueil", build, action)
}

// validPassword vérifie la longueur demandée par l'API.
func validPassword(value string) error {
	if len(value) < 8 || len(value) > 72 {
		return errors.New("entre 8 et 72 caractères")
	}
	return nil
}

// homeOptions donne les choix du menu principal selon l'application.
func homeOptions(s *session) []huh.Option[string] {
	var options []huh.Option[string]
	if !s.admin {
		options = append(options,
			huh.NewOption("Catalogue", "catalogue"),
			huh.NewOption("Panier", "panier"),
			huh.NewOption("Mes commandes", "commandes"),
		)
	}
	return append(options,
		huh.NewOption("Se déconnecter", "logout"),
		huh.NewOption("Quitter", "quit"),
	)
}

// required refuse un champ vide.
func required(value string) error {
	if strings.TrimSpace(value) == "" {
		return errors.New("champ obligatoire")
	}
	return nil
}
