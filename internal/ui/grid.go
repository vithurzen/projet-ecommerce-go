package ui

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/table"
)

// Nombre de lignes affichées dans un tableau (on fait défiler au-delà).
const gridHeight = 10

// column décrit une colonne de tableau.
type column struct {
	title string
	width int                          // largeur du texte
	right bool                         // aligné à droite (prix, quantités)
	style func(row int) lipgloss.Style // couleur des cellules (nil = texte normal)
}

// grid est un tableau avec une ligne sélectionnée.
// Il est dessiné par lipgloss/table, ce qui permet une couleur par cellule
// (références en vert, statuts colorés...).
type grid struct {
	columns []column
	rows    [][]string
	cursor  int // ligne sélectionnée
	offset  int // première ligne affichée
}

func newGrid(columns ...column) *grid {
	return &grid{columns: columns}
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
	if g.cursor >= g.offset+gridHeight {
		g.offset = g.cursor - gridHeight + 1
	}
	g.offset = min(g.offset, max(len(g.rows)-gridHeight, 0))
}

// handleKey gère les touches de déplacement.
func (g *grid) handleKey(key string) {
	switch key {
	case "up", "k":
		g.move(-1)
	case "down", "j":
		g.move(1)
	case "pgup":
		g.move(-gridHeight)
	case "pgdown":
		g.move(gridHeight)
	case "home":
		g.move(-len(g.rows))
	case "end":
		g.move(len(g.rows))
	}
}

func (g *grid) View() string {
	// Une colonne étroite en tête : la barre ▌ de la ligne sélectionnée
	headers := []string{" "}
	for _, c := range g.columns {
		headers = append(headers, fit(c.title, c.width, c.right))
	}

	// Seules les lignes visibles sont dessinées
	var rows [][]string
	end := min(g.offset+gridHeight, len(g.rows))
	for i := g.offset; i < end; i++ {
		marker := " "
		if i == g.cursor {
			marker = "▌"
		}
		cells := []string{marker}
		for j, c := range g.columns {
			cells = append(cells, fit(g.rows[i][j], c.width, c.right))
		}
		rows = append(rows, cells)
	}

	t := table.New().
		Headers(headers...).
		Rows(rows...).
		Border(lipgloss.NormalBorder()).
		BorderStyle(borderStyle).
		BorderTop(false).BorderBottom(false).BorderLeft(false).BorderRight(false).
		BorderColumn(false).
		BorderHeader(true). // trait sous les titres
		StyleFunc(func(row, col int) lipgloss.Style {
			return g.cellStyle(row, col)
		})

	view := t.Render()

	// Position quand tout ne tient pas : 3 / 12
	if len(g.rows) > gridHeight {
		position := fmt.Sprintf("%d / %d", g.cursor+1, len(g.rows))
		view += "\n" + alignRight(mutedStyle.Render(position), lipgloss.Width(view))
	}
	return view
}

// cellStyle donne le style d'une cellule (row = ligne affichée, -1 pour l'en-tête).
func (g *grid) cellStyle(row, col int) lipgloss.Style {
	// Colonne 0 : la barre de sélection, collée au bord
	if col == 0 {
		style := accentStyle
		if row != table.HeaderRow && g.offset+row == g.cursor {
			style = style.Background(colorSelected)
		}
		return style
	}

	if row == table.HeaderRow {
		return mutedStyle.Padding(0, 1)
	}

	index := g.offset + row
	style := textStyle
	if c := g.columns[col-1]; c.style != nil {
		style = c.style(index)
	}

	style = style.Padding(0, 1)
	if index == g.cursor {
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
