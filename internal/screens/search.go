package screens

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/mtslzr/pokeapi-go"
)

func searchUpdate(msg tea.Msg, m model) (model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "esc":
			return m, tea.Quit
		case "enter", "space":
			if len(m.searchInput.Value()) > 0 {
				// swap to the spinner screen and kick off the search
				m.currentScreen = SearchSpinner
				cmd = tea.Batch(cmd, searchPokemon(m.searchInput.Value()))
			}
		default:
			m.searchInput, cmd = m.searchInput.Update(msg)
		}
	}
	return m, cmd
}

func searchView(m model) tea.View {
	var c *tea.Cursor
	header := "Search for a Pokémon:\n"
	footer := "\n(esc to quit)"
	if !m.searchInput.VirtualCursor() {
		c = m.searchInput.Cursor()
		c.Y += lipgloss.Height(header)
	}

	str := lipgloss.JoinVertical(lipgloss.Top, header, m.searchInput.View(), footer)

	v := tea.NewView(str)
	v.Cursor = c
	return v
}

type searchResultMsg struct {
	results []string
}

type searchErrorMsg struct {
	err error
}

func searchPokemon(term string) tea.Cmd {
	return func() tea.Msg {
		results, err := pokeapi.Search("pokemon", strings.ToLower(term))
		if err != nil {
			return searchErrorMsg{err: err}
		}
		names := make([]string, len(results.Results))
		for i, r := range results.Results {
			names[i] = r.Name
		}
		return searchResultMsg{results: names}
	}
}
