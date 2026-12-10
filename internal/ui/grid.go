package ui

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/table"
)

// Largeur minimale de la colonne flexible.
const minFlexWidth = 14

// column décrit une colonne de tableau.
type column struct {
	title    string
	width    int                          // largeur du texte (0 = prend la place restante)
	right    bool                         // aligné à droite (prix, quantités)
	optional bool                         // cachée si le terminal est trop étroit
	style    func(row int) lipgloss.Style // couleur des cellules (nil = texte normal)
}

// grid est un tableau avec une ligne sélectionnée.
// Il est dessiné par lipgloss/table, ce qui permet une couleur par cellule
// (références en vert, statuts colorés...).
type grid struct {
	columns []column
	rows    [][]string
	cursor  int // ligne sélectionnée
	offset  int // première ligne affichée
	height  int // nombre de lignes affichées (on fait défiler au-delà)
}

func newGrid(columns ...column) *grid {
	return &grid{columns: columns, height: maxRows}
}

// setRows remplace le contenu en gardant la sélection si possible.
func (g *grid) setRows(rows [][]string) {
	g.rows = rows
	g.move(0)
}

// move déplace la sélection et fait défiler pour qu'elle reste visible.
func (g *grid) move(delta int) {
	if len(g.rows) == 0 {
		g.cursor, g.offset = 0, 0
		return
	}
	g.cursor = min(max(g.cursor+delta, 0), len(g.rows)-1)

	if g.cursor < g.offset {
		g.offset = g.cursor
	}
	if g.cursor >= g.offset+g.height {
		g.offset = g.cursor - g.height + 1
	}
	g.offset = min(g.offset, max(len(g.rows)-g.height, 0))
}

// handleKey gère les touches de déplacement.
func (g *grid) handleKey(msg tea.KeyPressMsg) {
	switch {
	case key.Matches(msg, keys.Up):
		g.move(-1)
	case key.Matches(msg, keys.Down):
		g.move(1)
	case key.Matches(msg, keys.PageUp):
		g.move(-g.height)
	case key.Matches(msg, keys.PageDown):
		g.move(g.height)
	case key.Matches(msg, keys.Home):
		g.move(-len(g.rows))
	case key.Matches(msg, keys.End):
		g.move(len(g.rows))
	}
}

// View dessine le tableau sur width colonnes et rows lignes.
func (g *grid) View(width, rows int) string {
	// La hauteur dépend du terminal : on garde la sélection visible
	g.height = rows
	g.move(0)

	widths := g.widths(width)

	// Une colonne étroite en tête : la barre ▌ de la ligne sélectionnée.
	// visible donne, pour chaque colonne affichée, sa position dans g.columns.
	headers := []string{" "}
	var visible []int
	for i, c := range g.columns {
		if widths[i] > 0 {
			headers = append(headers, fit(c.title, widths[i], c.right))
			visible = append(visible, i)
		}
	}

	// Seules les lignes visibles sont dessinées
	var lines [][]string
	end := min(g.offset+g.height, len(g.rows))
	for i := g.offset; i < end; i++ {
		marker := " "
		if i == g.cursor {
			marker = "▌"
		}
		cells := []string{marker}
		for _, j := range visible {
			cells = append(cells, fit(g.rows[i][j], widths[j], g.columns[j].right))
		}
		lines = append(lines, cells)
	}

	t := table.New().
		Headers(headers...).
		Rows(lines...).
		Border(lipgloss.NormalBorder()).
		BorderStyle(borderStyle).
		BorderTop(false).BorderBottom(false).BorderLeft(false).BorderRight(false).
		BorderColumn(false).
		BorderHeader(true). // trait sous les titres
		StyleFunc(func(row, col int) lipgloss.Style {
			if col == 0 {
				return g.cellStyle(row, -1)
			}
			return g.cellStyle(row, visible[col-1])
		})

	view := t.Render()

	// Position quand tout ne tient pas : 3 / 12
	if len(g.rows) > g.height {
		position := fmt.Sprintf("%d / %d", g.cursor+1, len(g.rows))
		view += "\n" + alignRight(mutedStyle.Render(position), lipgloss.Width(view))
	}
	return view
}

// widths calcule la largeur de chaque colonne pour tenir dans total.
// La colonne flexible prend la place restante ; s'il en manque,
// les colonnes facultatives sont cachées (largeur 0).
func (g *grid) widths(total int) []int {
	widths := make([]int, len(g.columns))
	free := total - 1 // la barre de sélection
	flex := -1
	for i, c := range g.columns {
		widths[i] = c.width
		free -= c.width + 2 // 2 = marges de la cellule
		if c.width == 0 {
			flex = i
		}
	}

	for i, c := range g.columns {
		if free >= minFlexWidth {
			break
		}
		if c.optional {
			free += widths[i] + 2
			widths[i] = 0
		}
	}

	if flex >= 0 {
		widths[flex] = max(free, minFlexWidth)
	}
	return widths
}

// cellStyle donne le style d'une cellule.
// row = ligne affichée (-1 pour l'en-tête), col = colonne (-1 pour la barre de sélection).
func (g *grid) cellStyle(row, col int) lipgloss.Style {
	selected := row != table.HeaderRow && g.offset+row == g.cursor

	// La barre de sélection, collée au bord
	if col == -1 {
		if selected {
			return accentStyle.Background(colorSelected)
		}
		return accentStyle
	}

	if row == table.HeaderRow {
		return mutedStyle.Padding(0, 1)
	}

	style := textStyle
	if c := g.columns[col]; c.style != nil {
		style = c.style(g.offset + row)
	}

	style = style.Padding(0, 1)
	if selected {
		style = style.Background(colorSelected).Bold(true)
	}
	return style
}

// Styles de colonnes courants.
func accentRow(int) lipgloss.Style { return accentStyle }
func mutedRow(int) lipgloss.Style  { return mutedStyle }

// fit coupe ou complète un texte pour qu'il fasse exactement width caractères.
func fit(text string, width int, right bool) string {
	runes := []rune(text)
	if len(runes) > width {
		return string(runes[:width-1]) + "…"
	}
	padding := strings.Repeat(" ", width-len(runes))
	if right {
		return padding + text
	}
	return text + padding
}
