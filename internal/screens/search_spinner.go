package screens

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
)

func searchSpinnerUpdate(msg tea.Msg, m model) (model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case searchResultMsg:
		if len(msg.results) == 0 {
			m.errorMsg = fmt.Sprintf("No results found for %s", m.searchInput.Value())
			return m, cmd
		}
		m.results = msg.results
		m.currentScreen = Matches
	case searchErrorMsg:
		m.errorMsg = msg.err.Error()
	case tea.KeyPressMsg:
		switch msg.String() {
		case "esc":
			if m.errorMsg != "" {
				m.currentScreen = Search
				m.errorMsg = ""
			}
		}
	default:
		m.spinner, cmd = m.spinner.Update(msg)
	}
	return m, cmd
}

func searchSpinnerView(m model) tea.View {
	if m.errorMsg != "" {
		return tea.NewView("Error: " + m.errorMsg + "\n\n(esc to go back)")
	}
	str := fmt.Sprintf("Searching for %s %s", m.searchInput.Value(), m.spinner.View())
	return tea.NewView(str)
}
