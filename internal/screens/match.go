package screens

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"github.com/mtslzr/pokeapi-go"
	"github.com/mtslzr/pokeapi-go/structs"
)

func matchesUpdate(msg tea.Msg, m model) (model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "esc":
			m.currentScreen = Search
			m.cursor = 0
			m.results = nil
			m.errorMsg = ""
		case "down", "j":
			if m.cursor < len(m.results)-1 {
				m.cursor++
			}
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "enter", "space":
			m.currentScreen = LoadingSpinner
			cmd = tea.Batch(cmd, loadPokemon(m.results[m.cursor]))
		}
	}
	return m, cmd
}

func matchesView(m model) tea.View {
	str := fmt.Sprintf("Results for %s:\n\n", m.searchInput.Value())
	for i, name := range m.results {
		cursor := " "
		if m.cursor == i {
			cursor = ">"
		}
		str += fmt.Sprintf("%s %s\n", cursor, name)
	}
	str += "\n(esc to go back)"
	return tea.NewView(str)
}

type loadPokemonMsg struct {
	pkmn structs.Pokemon
}

type loadPokemonErrorMsg struct {
	err error
}

func loadPokemon(name string) tea.Cmd {
	return func() tea.Msg {
		pkmn, err := pokeapi.Pokemon(name)
		if err != nil {
			return loadPokemonErrorMsg{err: err}
		}
		return loadPokemonMsg{pkmn: pkmn}
	}
}
