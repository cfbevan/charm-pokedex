package screens

import (
	"fmt"
	"net/http"

	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func loadingSpinnerUpdate(msg tea.Msg, m model) (model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case loadPokemonMsg:
		m.data = &msg.pkmn
		m.moveTable.SetColumns([]table.Column{
			{Title: "Move", Width: 15},
			{Title: "Method", Width: 10},
			{Title: "level", Width: 5},
		})
		var columns = []table.Column{
			{Title: "Move", Width: 15},
			{Title: "Method", Width: 10},
			{Title: "level", Width: 5},
		}
		var rows []table.Row
		for _, move := range m.data.Moves {
			lastVersion := move.VersionGroupDetails[len(move.VersionGroupDetails)-1]
			rows = append(rows, table.Row{
				move.Move.Name,
				lastVersion.MoveLearnMethod.Name,
				fmt.Sprintf("%d", lastVersion.LevelLearnedAt),
			})
		}

		s := table.DefaultStyles()
		s.Header = s.Header.
			BorderStyle(lipgloss.NormalBorder()).
			BorderForeground(lipgloss.Color("240")).
			BorderBottom(true).
			Bold(false)
		s.Selected = s.Selected.
			Foreground(lipgloss.Color("229")).
			Background(lipgloss.Color("57")).
			Bold(false)

		m.moveTable = table.New(
			table.WithColumns(columns),
			table.WithRows(rows),
			table.WithFocused(true),
			table.WithHeight(20),
			table.WithStyles(s),
		)

		m.TabContent = []string{
			pkmnInfoView(m),
			pkmnStatView(m),
			pkmnMoveView(m),
			pkmnSpriteView(m),
			pkmnCryView(m),
		}
		cmd = tea.Batch(loadSprite(m))
		m.currentScreen = Pkmn
	case loadPokemonErrorMsg:
		m.errorMsg = msg.err.Error()
	case tea.KeyPressMsg:
		switch msg.String() {
		case "esc":
			if m.errorMsg != "" {
				m.currentScreen = Pkmn
				m.errorMsg = ""
			}
		}
	default:
		m.spinner, cmd = m.spinner.Update(msg)
	}
	return m, cmd
}

func loadingSpinnerView(m model) tea.View {
	if m.errorMsg != "" {
		return tea.NewView("Error: " + m.errorMsg + "\n\n(esc to go back)")
	}
	str := fmt.Sprintf("Loading %s %s", m.results[m.cursor], m.spinner.View())
	return tea.NewView(str)
}

type spriteResultMsg struct {
	image []byte
}

type spriteErrorMsg struct {
	err error
}

func loadSprite(m model) tea.Cmd {
	return func() tea.Msg {
		img, err := http.Get(m.data.Sprites.FrontDefault)
		if err != nil {
			return spriteErrorMsg{err: err}
		}
		if img.StatusCode != http.StatusOK {
			return spriteErrorMsg{err: fmt.Errorf("HTTP error: %s", img.Status)}
		}
		defer img.Body.Close()
		imageData := make([]byte, img.ContentLength)
		_, err = img.Body.Read(imageData)
		if err != nil {
			return spriteErrorMsg{err: err}
		}
		return spriteResultMsg{image: imageData}
	}
}
