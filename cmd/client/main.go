package main

import (
	"log"

	tea "charm.land/bubbletea/v2"

	"ecommerce-go/internal/ui"
)

func main() {
	if _, err := tea.NewProgram(ui.NewClientApp()).Run(); err != nil {
		log.Fatal(err)
	}
}
