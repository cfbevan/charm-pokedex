package screens

import (
	"fmt"

	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/table"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/blacktop/go-termimg"
	"github.com/mtslzr/pokeapi-go/structs"
)

type Screen int

const (
	Search Screen = iota
	SearchSpinner
	Matches
	LoadingSpinner
	Pkmn
)

type styles struct {
	doc         lipgloss.Style
	highlight   lipgloss.Style
	inactiveTab lipgloss.Style
	activeTab   lipgloss.Style
	window      lipgloss.Style
}

func tabBorderWithBottom(left, middle, right string) lipgloss.Border {
	border := lipgloss.RoundedBorder()
	border.BottomLeft = left
	border.Bottom = middle
	border.BottomRight = right
	return border
}

func newStyles(bgIsDark bool) *styles {
	lightDark := lipgloss.LightDark(bgIsDark)

	inactiveTabBorder := tabBorderWithBottom("┴", "─", "┴")
	activeTabBorder := tabBorderWithBottom("┘", " ", "└")
	highlightColor := lightDark(lipgloss.Color("#874BFD"), lipgloss.Color("#7D56F4"))

	s := new(styles)
	s.doc = lipgloss.NewStyle().
		Padding(1, 2, 1, 2)
	s.inactiveTab = lipgloss.NewStyle().
		Border(inactiveTabBorder, true).
		BorderForeground(highlightColor).
		Padding(0, 1)
	s.activeTab = s.inactiveTab.
		Border(activeTabBorder, true)
	s.window = lipgloss.NewStyle().
		BorderForeground(highlightColor).
		Padding(2, 1).
		Align(lipgloss.Left).
		Border(lipgloss.NormalBorder()).
		UnsetBorderTop()
	return s
}

type model struct {
	currentScreen Screen
	results       []string
	cursor        int
	data          *structs.Pokemon
	// subcomponents
	searchInput textinput.Model
	errorMsg    string
	spinner     spinner.Model
	// For pkmn screen
	Tabs       []string
	TabContent []string
	styles     *styles
	activeTab  int
	sprite     *termimg.ImageWidget
	moveTable  table.Model
}

func NewModel() model {
	ti := textinput.New()
	ti.Placeholder = "pikachu"
	ti.SetVirtualCursor(false)
	ti.Focus()
	ti.CharLimit = 156
	ti.SetWidth(20)

	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))

	return model{
		currentScreen: Search,
		results:       []string{},
		cursor:        0,
		data:          nil,
		searchInput:   ti,
		errorMsg:      "",
		spinner:       s,
		Tabs:          []string{"Info", "Stats", "Moves", "Sprite", "Cries"},
		TabContent:    []string{"", ""},
		styles:        newStyles(true),
		activeTab:     0,
		sprite:        nil,
		moveTable:     table.New(),
	}
}

func (m model) Init() tea.Cmd {
	// Just return `nil`, which means "no I/O right now, please."
	return m.spinner.Tick
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	// Is it a key press?
	case tea.KeyPressMsg:

		// Cool, what was the actual key pressed?
		switch msg.String() {

		// These keys should exit the program.
		case "ctrl+c":
			return m, tea.Quit
		}
	}

	// Hand off the message and model to the appropriate update function for the
	// appropriate view based on the current state.
	switch m.currentScreen {
	case Search:
		return searchUpdate(msg, m)
	case SearchSpinner:
		return searchSpinnerUpdate(msg, m)
	case Matches:
		return matchesUpdate(msg, m)
	case LoadingSpinner:
		return loadingSpinnerUpdate(msg, m)
	case Pkmn:
		return pkmnUpdate(msg, m)
	default:
		return m, nil
	}
}

func (m model) View() tea.View {
	switch m.currentScreen {
	case Search:
		return searchView(m)
	case SearchSpinner:
		return searchSpinnerView(m)
	case Matches:
		return matchesView(m)
	case LoadingSpinner:
		return loadingSpinnerView(m)
	case Pkmn:
		return pkmnView(m)
	default:
		return tea.NewView(fmt.Sprintf("Error Unknown screen: %d", m.currentScreen))
	}
}
