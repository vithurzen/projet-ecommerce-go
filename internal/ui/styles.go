package ui

import (
	"fmt"
	"strings"

	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
)

// Palette du thème sombre.
var (
	colorBackground = lipgloss.Color("#0A0C0A")
	colorPanel      = lipgloss.Color("#121612")
	colorSelected   = lipgloss.Color("#1A221A")
	colorText       = lipgloss.Color("#C8D3C8")
	colorMuted      = lipgloss.Color("#5F6B5F")
	colorAccent     = lipgloss.Color("#39FF14")
	colorAccentDim  = lipgloss.Color("#1F8A0E")
	colorBorder     = lipgloss.Color("#2A322A")
	colorError      = lipgloss.Color("#FF3B3B")
	colorWarning    = lipgloss.Color("#E0B341")
)

// Styles partagés par tous les écrans.
var (
	// Fond de toute l'application
	appStyle = lipgloss.NewStyle().
			Background(colorBackground).
			Foreground(colorText).
			Padding(1, 2)

	// Logo en haut de l'écran
	logoStyle = lipgloss.NewStyle().
			Foreground(colorAccent).
			Bold(true)

	// Titre de section : // PRODUITS
	titleStyle = lipgloss.NewStyle().
			Foreground(colorAccent).
			Bold(true).
			MarginBottom(1)

	textStyle   = lipgloss.NewStyle().Foreground(colorText)
	mutedStyle  = lipgloss.NewStyle().Foreground(colorMuted)
	accentStyle = lipgloss.NewStyle().Foreground(colorAccent)
	errorStyle  = lipgloss.NewStyle().Foreground(colorError)
	okStyle     = lipgloss.NewStyle().Foreground(colorAccent)

	// Panneau inactif
	panelStyle = lipgloss.NewStyle().
			Background(colorPanel).
			Border(lipgloss.NormalBorder()).
			BorderForeground(colorBorder).
			Padding(0, 1)

	// Panneau actif (bordure verte)
	activePanelStyle = panelStyle.
				BorderForeground(colorAccentDim)

	// Ligne sélectionnée dans une liste
	selectedStyle = lipgloss.NewStyle().
			Background(colorSelected).
			Foreground(colorAccent).
			Bold(true)

	// Barre d'état en bas de l'écran
	statusBarStyle = lipgloss.NewStyle().
			Foreground(colorMuted).
			Border(lipgloss.NormalBorder(), true, false, false, false).
			BorderForeground(colorBorder).
			MarginTop(1)
)

const logo = `  ▄▄█████▄▄
 ███████████
 ██   █   ██
  ▀███▄███▀
   █▀█▀█▀█`

// Logo affiche le logo et un sous-titre discret.
func Logo(subtitle string) string {
	return logoStyle.Render(logo) + "  " + mutedStyle.Render("// "+subtitle)
}

// formTheme applique la palette aux formulaires Huh.
func formTheme(isDark bool) *huh.Styles {
	t := huh.ThemeBase(isDark)

	t.Focused.Base = t.Focused.Base.BorderStyle(lipgloss.NormalBorder()).BorderForeground(colorAccentDim)
	t.Focused.Title = t.Focused.Title.Foreground(colorAccent).Bold(true)
	t.Focused.Description = t.Focused.Description.Foreground(colorMuted)
	t.Focused.ErrorIndicator = t.Focused.ErrorIndicator.Foreground(colorError)
	t.Focused.ErrorMessage = t.Focused.ErrorMessage.Foreground(colorError)
	t.Focused.SelectSelector = lipgloss.NewStyle().Foreground(colorAccent).SetString("> ")
	t.Focused.Option = t.Focused.Option.Foreground(colorText)
	t.Focused.SelectedOption = t.Focused.SelectedOption.Foreground(colorAccent)
	t.Focused.FocusedButton = t.Focused.FocusedButton.Foreground(colorBackground).Background(colorAccent).Bold(true)
	t.Focused.BlurredButton = t.Focused.BlurredButton.Foreground(colorMuted).Background(colorSelected)
	t.Focused.Next = t.Focused.FocusedButton
	t.Focused.TextInput.Cursor = t.Focused.TextInput.Cursor.Foreground(colorAccent)
	t.Focused.TextInput.Prompt = t.Focused.TextInput.Prompt.Foreground(colorAccent)
	t.Focused.TextInput.Text = t.Focused.TextInput.Text.Foreground(colorText)
	t.Focused.TextInput.Placeholder = t.Focused.TextInput.Placeholder.Foreground(colorMuted)

	// Champs inactifs : même style, en plus discret
	t.Blurred = t.Focused
	t.Blurred.Base = t.Focused.Base.BorderStyle(lipgloss.HiddenBorder())
	t.Blurred.Title = t.Focused.Title.Foreground(colorMuted).Bold(false)
	t.Blurred.TextInput.Prompt = t.Focused.TextInput.Prompt.Foreground(colorMuted)

	t.Help.ShortKey = t.Help.ShortKey.Foreground(colorAccentDim)
	t.Help.ShortDesc = t.Help.ShortDesc.Foreground(colorMuted)
	t.Help.ShortSeparator = t.Help.ShortSeparator.Foreground(colorBorder)
	return t
}

// Title affiche un titre de section : // PRODUITS
func Title(text string) string {
	return titleStyle.Render("// " + strings.ToUpper(text))
}

// Price formate des centimes : 3000 -> "30,00 €"
func Price(cents int64) string {
	return fmt.Sprintf("%d,%02d €", cents/100, cents%100)
}

// statusLabels traduit les statuts de commande.
var statusLabels = map[string]string{
	"pending":   "EN ATTENTE",
	"paid":      "PAYÉ",
	"shipping":  "EN LIVRAISON",
	"delivered": "LIVRÉ",
	"cancelled": "ANNULÉ",
}

// StatusBadge affiche un statut en couleur : [PAYÉ]
func StatusBadge(status string) string {
	label, ok := statusLabels[status]
	if !ok {
		label = strings.ToUpper(status)
	}

	style := textStyle
	switch status {
	case "pending":
		style = lipgloss.NewStyle().Foreground(colorWarning)
	case "paid":
		style = accentStyle
	case "shipping":
		style = lipgloss.NewStyle().Foreground(colorAccentDim)
	case "cancelled":
		style = errorStyle
	}

	return style.Bold(true).Render("[" + label + "]")
}
