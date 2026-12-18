package ui

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/spinner"
	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
)

// Palette du thème sombre.
var (
	colorBackground = lipgloss.Color("#0A0C0A")
	colorSelected   = lipgloss.Color("#1A221A")
	colorText       = lipgloss.Color("#C8D3C8")
	colorMuted      = lipgloss.Color("#5F6B5F")
	colorAccent     = lipgloss.Color("#39FF14")
	colorAccentDim  = lipgloss.Color("#1F8A0E")
	colorBorder     = lipgloss.Color("#2A322A")
	colorError      = lipgloss.Color("#FF3B3B")
	colorWarning    = lipgloss.Color("#E0B341")
)

// Largeurs des panneaux (bordures comprises).
const (
	panelWidth     = 56 // formulaires
	widePanelWidth = 68 // tableaux
	tableWidth     = widePanelWidth - 6
)

// Styles partagés par tous les écrans.
var (
	textStyle    = lipgloss.NewStyle().Foreground(colorText)
	mutedStyle   = lipgloss.NewStyle().Foreground(colorMuted)
	borderStyle  = lipgloss.NewStyle().Foreground(colorBorder)
	accentStyle  = lipgloss.NewStyle().Foreground(colorAccent)
	errorStyle   = lipgloss.NewStyle().Foreground(colorError)
	warningStyle = lipgloss.NewStyle().Foreground(colorWarning)

	// Titre intégré dans la bordure du panneau
	panelTitleStyle = lipgloss.NewStyle().Foreground(colorAccent).Bold(true)

	// Corps du panneau (la bordure du haut est dessinée à la main)
	panelStyle = lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			BorderTop(false).
			BorderForeground(colorBorder).
			Padding(1, 2)

	// Raccourcis clavier de la barre d'état
	keyStyle  = lipgloss.NewStyle().Foreground(colorAccentDim).Bold(true)
	descStyle = lipgloss.NewStyle().Foreground(colorMuted)

	// Badge du rôle : CLIENT en vert, ADMIN en rouge
	clientBadgeStyle = lipgloss.NewStyle().
				Foreground(colorBackground).
				Background(colorAccentDim).
				Bold(true).
				Padding(0, 1)
	adminBadgeStyle = clientBadgeStyle.Background(colorError)

	// Onglets : l'onglet actif est surligné
	tabStyle       = lipgloss.NewStyle().Foreground(colorMuted).Padding(0, 1)
	activeTabStyle = tabStyle.Foreground(colorBackground).Background(colorAccentDim).Bold(true)
)

const logo = ` ▄▄█████▄▄
███████████
██   █   ██
 ▀███▄███▀
  █▀█▀█▀█`

// Logo affiche la tête de mort avec un dégradé vert, du néon au sombre.
func Logo() string {
	lines := strings.Split(logo, "\n")
	colors := lipgloss.Blend1D(len(lines), colorAccent, colorAccentDim)
	width := lipgloss.Width(logo)

	// Toutes les lignes ont la même largeur : le dessin reste intact une fois centré
	for i, line := range lines {
		line += strings.Repeat(" ", width-lipgloss.Width(line))
		lines[i] = lipgloss.NewStyle().Foreground(colors[i]).Bold(true).Render(line)
	}

	return strings.Join(lines, "\n")
}

// Panel encadre un formulaire avec son titre dans la bordure :
// ┌─ CONNEXION ──────────┐
func Panel(title, content string) string {
	return panel(title, content, panelWidth)
}

// WidePanel est un panneau plus large, pour les tableaux.
func WidePanel(title, content string) string {
	return panel(title, content, widePanelWidth)
}

func panel(title, content string, width int) string {
	body := panelStyle.Width(width).Render(content)

	label := " " + strings.ToUpper(title) + " "
	line := max(lipgloss.Width(body)-3-lipgloss.Width(label), 0)

	top := borderStyle.Render("┌─") +
		panelTitleStyle.Render(label) +
		borderStyle.Render(strings.Repeat("─", line)+"┐")

	return top + "\n" + body
}

// formTheme applique la palette aux formulaires Huh.
func formTheme(isDark bool) *huh.Styles {
	t := huh.ThemeBase(isDark)

	t.Focused.Base = t.Focused.Base.BorderStyle(lipgloss.NormalBorder()).BorderForeground(colorAccentDim)
	t.Focused.Title = t.Focused.Title.Foreground(colorAccent).Bold(true)
	t.Focused.Description = t.Focused.Description.Foreground(colorMuted)
	t.Focused.ErrorIndicator = t.Focused.ErrorIndicator.Foreground(colorError)
	t.Focused.ErrorMessage = t.Focused.ErrorMessage.Foreground(colorError)
	t.Focused.SelectSelector = lipgloss.NewStyle().Foreground(colorAccent).SetString("▸ ")
	t.Focused.Option = t.Focused.Option.Foreground(colorText)
	t.Focused.SelectedOption = t.Focused.SelectedOption.Foreground(colorAccent)
	t.Focused.FocusedButton = t.Focused.FocusedButton.Foreground(colorBackground).Background(colorAccent).Bold(true)
	t.Focused.BlurredButton = t.Focused.BlurredButton.Foreground(colorMuted).Background(colorSelected)
	t.Focused.Next = t.Focused.FocusedButton
	t.Focused.TextInput.Cursor = t.Focused.TextInput.Cursor.Foreground(colorAccent)
	t.Focused.TextInput.Prompt = lipgloss.NewStyle().Foreground(colorAccent)
	t.Focused.TextInput.Text = t.Focused.TextInput.Text.Foreground(colorText)
	t.Focused.TextInput.Placeholder = t.Focused.TextInput.Placeholder.Foreground(colorMuted)

	// Notes (fiche produit) : texte gris clair, titre en gras, sans le blanc par défaut du terminal
	t.Focused.Card = t.Focused.Base.Foreground(colorText)
	t.Focused.NoteTitle = lipgloss.NewStyle().Foreground(colorText).Bold(true)

	// Champs inactifs : même style, en plus discret
	t.Blurred = t.Focused
	t.Blurred.Base = t.Focused.Base.BorderStyle(lipgloss.HiddenBorder())
	t.Blurred.Card = t.Blurred.Base.Foreground(colorText) // une note n'est jamais active : pas de barre
	t.Blurred.Title = t.Focused.Title.Foreground(colorMuted).Bold(false)
	t.Blurred.SelectSelector = lipgloss.NewStyle().Foreground(colorMuted).SetString("▸ ") // choix gardé visible
	t.Blurred.TextInput.Prompt = t.Focused.TextInput.Prompt.Foreground(colorBorder)
	return t
}

// newSpinner crée le spinner affiché pendant les appels HTTP.
func newSpinner() spinner.Model {
	return spinner.New(spinner.WithSpinner(spinner.MiniDot), spinner.WithStyle(accentStyle))
}

// infoLine affiche un libellé à gauche et une valeur à droite :
// Total HT            242,51 €
func infoLine(label, value string, width int) string {
	return mutedStyle.Render(label) + alignRight(value, width-lipgloss.Width(label))
}

// alignRight complète un texte par la gauche pour l'aligner à droite.
func alignRight(text string, width int) string {
	return strings.Repeat(" ", max(width-lipgloss.Width(text), 0)) + text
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

// statusStyle donne la couleur d'un statut de commande.
func statusStyle(status string) lipgloss.Style {
	switch status {
	case "pending":
		return lipgloss.NewStyle().Foreground(colorWarning)
	case "paid":
		return accentStyle
	case "shipping":
		return lipgloss.NewStyle().Foreground(colorAccentDim)
	case "cancelled":
		return errorStyle
	}
	return textStyle
}

// statusLabel donne le libellé d'un statut : [PAYÉ]
func statusLabel(status string) string {
	label, ok := statusLabels[status]
	if !ok {
		label = strings.ToUpper(status)
	}
	return "[" + label + "]"
}

// StatusBadge affiche un statut en couleur : [PAYÉ]
func StatusBadge(status string) string {
	return statusStyle(status).Bold(true).Render(statusLabel(status))
}
