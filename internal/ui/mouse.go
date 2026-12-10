package ui

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// handleMouse gère la souris sur l'écran à onglets :
// la molette fait défiler le tableau, un clic sur un titre change d'onglet.
func (t *tabsScreen) handleMouse(msg tea.MouseMsg) {
	m := msg.Mouse()

	switch msg.(type) {
	case tea.MouseWheelMsg:
		grid := t.tabs[t.active].Grid()
		switch m.Button {
		case tea.MouseWheelUp:
			grid.move(-1)
		case tea.MouseWheelDown:
			grid.move(1)
		}

	case tea.MouseClickMsg:
		// Position du clic dans l'écran à onglets : la barre d'onglets est sur la ligne 0
		x := m.X - t.session.originX
		y := m.Y - t.session.originY
		if m.Button != tea.MouseLeft || y != 0 {
			return
		}

		// On cherche le titre sous la souris en additionnant leurs largeurs
		left := 0
		for i := range t.tabs {
			width := lipgloss.Width(t.tabLabel(i))
			if x >= left && x < left+width {
				t.active = i
				return
			}
			left += width + 1 // 1 espace entre les titres
		}
	}
}
