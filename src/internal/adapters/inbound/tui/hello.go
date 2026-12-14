package tui

import tea "github.com/charmbracelet/bubbletea"

type helloScreen struct {
	greeting string
}

func (helloScreen) Init() tea.Cmd { return nil }

func (m helloScreen) Update(message tea.Msg) (tea.Model, tea.Cmd) {
	if key, ok := message.(tea.KeyMsg); ok {
		switch key.String() {
		case "q", "esc", "ctrl+c":
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m helloScreen) View() string {
	return m.greeting + "\n\nPress q or Esc to exit.\n"
}
