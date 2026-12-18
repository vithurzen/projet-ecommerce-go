package ui

import (
	"strings"

	"charm.land/huh/v2"
)

// matches indique si l'un des champs contient le texte recherché (sans tenir compte des majuscules).
func matches(search string, fields ...string) bool {
	search = strings.ToLower(search)
	for _, field := range fields {
		if strings.Contains(strings.ToLower(field), search) {
			return true
		}
	}
	return false
}

// filterHeader affiche le filtre actif, ou ce qui est affiché sans filtre.
func filterHeader(search, all string) string {
	if search == "" {
		return mutedStyle.Render(all)
	}
	return mutedStyle.Render("filtre : ") + textStyle.Render("\""+search+"\"")
}

// textSearchScreen : recherche libre dans la liste de l'onglet.
func textSearchScreen(s *session, search *string) screen {
	text := *search

	build := func() *huh.Form {
		return huh.NewForm(huh.NewGroup(
			huh.NewInput().Title("Rechercher").Value(&text),
		))
	}

	action := func() result {
		*search = strings.TrimSpace(text)
		return result{next: s.main}
	}

	return modalForm(s, "recherche", build, action)
}
