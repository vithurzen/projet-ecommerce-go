package ui

import (
	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
)

// keyMap regroupe tous les raccourcis clavier.
// Chaque raccourci est déclaré une seule fois avec bubbles/key : il sert à la fois
// à réagir aux touches (key.Matches) et à afficher l'aide (bubbles/help).
type keyMap struct {
	// Déplacement dans les tableaux
	Up, Down, PageUp, PageDown, Home, End key.Binding

	// Onglets et compte
	NextTab, PrevTab, JumpTab, Help, Logout, Quit key.Binding

	// Formulaires
	Submit, NextField, Back key.Binding

	// Actions des onglets
	Add, Search, ClearFilter key.Binding // catalogue
	Plus, Minus, Remove, Pay key.Binding // panier
	Detail                   key.Binding // commandes

	// Actions de l'administrateur
	New, Edit, ConfirmUser, Delete, ChangeStatus key.Binding
}

var keys = keyMap{
	Up:       key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("↑", "monter")),
	Down:     key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("↓", "descendre")),
	PageUp:   key.NewBinding(key.WithKeys("pgup"), key.WithHelp("pgup", "page précédente")),
	PageDown: key.NewBinding(key.WithKeys("pgdown"), key.WithHelp("pgdown", "page suivante")),
	Home:     key.NewBinding(key.WithKeys("home"), key.WithHelp("début", "premier")),
	End:      key.NewBinding(key.WithKeys("end"), key.WithHelp("fin", "dernier")),

	NextTab: key.NewBinding(key.WithKeys("tab", "right"), key.WithHelp("tab", "onglet suivant")),
	PrevTab: key.NewBinding(key.WithKeys("shift+tab", "left"), key.WithHelp("shift+tab", "onglet précédent")),
	JumpTab: key.NewBinding(key.WithKeys("1", "2", "3"), key.WithHelp("1-3", "aller à l'onglet")),
	Help:    key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "aide")),
	Logout:  key.NewBinding(key.WithKeys("ctrl+d"), key.WithHelp("ctrl+d", "déconnexion")),
	Quit:    key.NewBinding(key.WithKeys("ctrl+c"), key.WithHelp("ctrl+c", "quitter")),

	Submit:    key.NewBinding(key.WithKeys("enter"), key.WithHelp("entrée", "valider")),
	NextField: key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "champ suivant")),
	Back:      key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "retour")),

	Add:         key.NewBinding(key.WithKeys("enter"), key.WithHelp("entrée", "ajouter au panier")),
	Search:      key.NewBinding(key.WithKeys("/"), key.WithHelp("/", "rechercher")),
	ClearFilter: key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "tout afficher")),

	Plus:   key.NewBinding(key.WithKeys("+", "="), key.WithHelp("+", "quantité +1")),
	Minus:  key.NewBinding(key.WithKeys("-"), key.WithHelp("-", "quantité -1")),
	Remove: key.NewBinding(key.WithKeys("delete", "backspace"), key.WithHelp("suppr", "retirer")),
	Pay:    key.NewBinding(key.WithKeys("enter"), key.WithHelp("entrée", "payer")),

	Detail: key.NewBinding(key.WithKeys("enter"), key.WithHelp("entrée", "détail")),

	New:         key.NewBinding(key.WithKeys("n"), key.WithHelp("n", "nouveau")),
	Edit:        key.NewBinding(key.WithKeys("e"), key.WithHelp("e", "modifier")),
	ConfirmUser: key.NewBinding(key.WithKeys("c"), key.WithHelp("c", "confirmer le compte")),
	Delete:      key.NewBinding(key.WithKeys("delete", "backspace"), key.WithHelp("suppr", "supprimer")),

	ChangeStatus: key.NewBinding(key.WithKeys("enter"), key.WithHelp("entrée", "changer le statut")),
}

// newHelp crée l'affichage de l'aide aux couleurs du thème.
func newHelp() help.Model {
	h := help.New()
	h.ShortSeparator = "   "
	h.Styles.ShortKey = keyStyle
	h.Styles.ShortDesc = descStyle
	h.Styles.ShortSeparator = borderStyle
	h.Styles.FullKey = keyStyle
	h.Styles.FullDesc = descStyle
	h.Styles.FullSeparator = borderStyle
	h.Styles.Ellipsis = mutedStyle
	return h
}

// helpScreen affiche l'aide complète (touche ?).
type helpScreen struct {
	back   screen
	groups [][]key.Binding
}

func (h *helpScreen) Init() tea.Cmd {
	return nil
}

func (h *helpScreen) Update(msg tea.Msg) (screen, tea.Cmd) {
	if k, ok := msg.(tea.KeyPressMsg); ok && key.Matches(k, keys.Back, keys.Help) {
		return h.back, nil
	}
	return h, nil
}

func (h *helpScreen) View() string {
	return WidePanel("aide", newHelp().FullHelpView(h.groups))
}

// ShortHelp et FullHelp : l'aide de l'écran d'aide lui-même.
func (h *helpScreen) ShortHelp() []key.Binding {
	return []key.Binding{keys.Back, keys.Quit}
}

func (h *helpScreen) FullHelp() [][]key.Binding {
	return [][]key.Binding{h.ShortHelp()}
}
