package main

import (
	"errors"
	"log"
	"os"

	tea "charm.land/bubbletea/v2"
	"charm.land/ssh"
	"charm.land/wish/v2"
	"charm.land/wish/v2/activeterm"
	"charm.land/wish/v2/bubbletea"
	"charm.land/wish/v2/logging"

	"ecommerce-go/internal/ui"
)

const address = "0.0.0.0:23234"
const hostKeyPath = "data/ssh_host_ed25519"

func main() {
	if err := os.MkdirAll("data", 0755); err != nil {
		log.Fatal(err)
	}

	server, err := wish.NewServer(
		wish.WithAddress(address),
		wish.WithHostKeyPath(hostKeyPath),
		wish.WithMiddleware(
			bubbletea.Middleware(startApp),
			activeterm.Middleware(),
			logging.Middleware(),
		),
	)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("Serveur SSH démarré sur le port 23234")

	err = server.ListenAndServe()
	if err != nil && !errors.Is(err, ssh.ErrServerClosed) {
		log.Fatal(err)
	}
}

func startApp(session ssh.Session) (tea.Model, []tea.ProgramOption) {
	if session.User() == "admin" {
		return ui.NewAdminApp(), bubbletea.MakeOptions(session)
	}

	return ui.NewClientApp(), bubbletea.MakeOptions(session)
}
