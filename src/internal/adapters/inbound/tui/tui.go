package tui

import (
	"io"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/guesant/discreet-fs/src/internal/application/ports/inbound"
)

func Run(query inbound.HelloQuery, input io.Reader, output io.Writer) error {
	_, err := tea.NewProgram(helloScreen{greeting: query.Hello()},
		tea.WithInput(input), tea.WithOutput(output), tea.WithAltScreen()).Run()
	return err
}
