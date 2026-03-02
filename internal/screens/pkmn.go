package screens

import (
	"bytes"
	"fmt"
	"image"
	"strings"

	"charm.land/bubbles/v2/progress"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/blacktop/go-termimg"
)

func pkmnUpdate(msg tea.Msg, m model) (model, tea.Cmd) {
	var cmd, cmd1, cmd2 tea.Cmd
	switch msg := msg.(type) {
	case spriteResultMsg:
		img, _, err := image.Decode(bytes.NewReader(msg.image))
		if err != nil {
			m.errorMsg = fmt.Sprintf("Failed to decode sprite image: %v", err)
			return m, nil
		}
		timg := termimg.Image{}
		timg.Source = img
		m.sprite = termimg.NewImageWidget(&timg)
		m.sprite.SetSize(80, 48).SetProtocol(termimg.Auto)
		m.TabContent[3] = pkmnSpriteView(m)
	case spriteErrorMsg:
		m.errorMsg = msg.err.Error()
		m.TabContent[3] = pkmnSpriteView(m)
	case tea.KeyPressMsg:
		switch msg.String() {
		case "esc":
			m.currentScreen = Search
			m.cursor = 0
			m.results = nil
			m.errorMsg = ""
			m.data = nil
			m.searchInput.Reset()
			m.TabContent = []string{"", ""}
			m.activeTab = 0
		case "left", "h":
			if m.activeTab > 0 {
				m.activeTab--
			}
		case "right", "l":
			if m.activeTab < len(m.Tabs)-1 {
				m.activeTab++
			}
		default:
			if m.activeTab == 2 {
				m.moveTable, cmd = m.moveTable.Update(msg)
			}
		}
	default:
		if m.activeTab == 2 {
			m.moveTable, cmd1 = m.moveTable.Update(msg)
		}
		if m.activeTab == 3 {
			m.spinner, cmd2 = m.spinner.Update(msg)
			m.TabContent[3] = pkmnSpriteView(m)
		}
		cmd = tea.Batch(cmd1, cmd2)
	}
	return m, cmd
}

func pkmnView(m model) tea.View {

	doc := strings.Builder{}
	doc.WriteString(pkmnHeaderView(m))
	doc.WriteString("\n")

	// update dynamic content for the active tab
	switch m.activeTab {
	case 2:
		m.TabContent[2] = pkmnMoveView(m)
	}

	s := m.styles
	var renderedTabs []string
	for i, t := range m.Tabs {
		var style lipgloss.Style
		isFirst, isLast, isActive := i == 0, i == len(m.Tabs)-1, i == m.activeTab
		if isActive {
			style = s.activeTab
		} else {
			style = s.inactiveTab
		}
		border, _, _, _, _ := style.GetBorder()
		if isFirst && isActive {
			border.BottomLeft = "│"
		} else if isFirst && !isActive {
			border.BottomLeft = "├"
		} else if isLast && isActive {
			border.BottomRight = "│"
		} else if isLast && !isActive {
			border.BottomRight = "┤"
		}
		style = style.Border(border)
		renderedTabs = append(renderedTabs, style.Render(t))
	}

	row := lipgloss.JoinHorizontal(lipgloss.Top, renderedTabs...)
	doc.WriteString(row)
	doc.WriteString("\n")
	doc.WriteString(s.window.Width((lipgloss.Width(row))).Render(m.TabContent[m.activeTab]))
	return tea.NewView(s.doc.Render(doc.String()))

}

func pkmnHeaderView(m model) string {
	var style = lipgloss.NewStyle().
		Bold(true).
		Reverse(true).
		Inline(true)
	return style.Render(fmt.Sprintf("#%d %s\n\n", m.data.Order, initialCap(m.data.Name)))
}

var TypeColors map[string]string = map[string]string{
	"normal":   "#A8A77A",
	"fire":     "#EE8130",
	"water":    "#6390F0",
	"electric": "#F7D02C",
	"grass":    "#7AC74C",
	"ice":      "#96D9D6",
	"fighting": "#C22E28",
	"poison":   "#A33EA1",
	"ground":   "#E2BF65",
	"flying":   "#A98FF3",
	"psychic":  "#F95587",
	"bug":      "#A6B91A",
	"rock":     "#B6A136",
	"ghost":    "#735797",
	"dragon":   "#6F35FC",
	"dark":     "#705746",
	"steel":    "#B7B7CE",
	"fairy":    "#D685AD",
}

func initialCap(s string) string {
	if len(s) == 0 {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

func pkmnTypeView(types []string) string {
	section := strings.Builder{}
	for _, t := range types {
		style := lipgloss.NewStyle().
			Foreground(lipgloss.Color(TypeColors[t])).
			Bold(true).Inline(true)
		section.WriteString(style.Render(initialCap(t)))
		section.WriteString(" ")
	}
	return section.String()
}

func pkmnAbilityView(abilities []struct {
	Ability struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"ability"`
	IsHidden bool `json:"is_hidden"`
	Slot     int  `json:"slot"`
}) string {
	section := strings.Builder{}
	for i, a := range abilities {
		style := lipgloss.NewStyle().Foreground(lipgloss.Color("#874BFD")).Inline(true)
		if i > 0 {
			section.WriteString(style.Render(" | "))
		}
		ability := a.Ability.Name
		if a.IsHidden {
			ability += " (hidden)"
		}
		section.WriteString(initialCap(ability))

	}
	return section.String()
}

func pkmnInfoView(m model) string {
	ptypes := []string{}
	for _, t := range m.data.Types {
		ptypes = append(ptypes, t.Type.Name)
	}
	section := strings.Builder{}

	fmt.Fprintf(&section, "Species: %s\n", initialCap(m.data.Species.Name))
	fmt.Fprintf(&section, "Type: %s\n", pkmnTypeView(ptypes))
	fmt.Fprintf(&section, "Height: %.1f m\n", float64(m.data.Height)/10.0)
	fmt.Fprintf(&section, "Weight: %.1f lbs\n", float64(m.data.Weight)*0.2204623)
	fmt.Fprintf(&section, "Abilities: %s\n", pkmnAbilityView(m.data.Abilities))

	return section.String()
}

func pkmnStatView(m model) string {
	section := strings.Builder{}

	bar := progress.New(progress.WithScaled(true), progress.WithColors(lipgloss.Color("#874BFD")), progress.WithoutPercentage())
	bar.SetWidth(40)

	fmt.Fprintf(&section, "HP: %d\n%s\n", m.data.Stats[0].BaseStat, bar.ViewAs(float64(m.data.Stats[0].BaseStat)/255.0))
	fmt.Fprintf(&section, "Attack: %d\n%s\n", m.data.Stats[1].BaseStat, bar.ViewAs(float64(m.data.Stats[1].BaseStat)/255.0))
	fmt.Fprintf(&section, "Defense: %d\n%s\n", m.data.Stats[2].BaseStat, bar.ViewAs(float64(m.data.Stats[2].BaseStat)/255.0))
	fmt.Fprintf(&section, "Special Attack: %d\n%s\n", m.data.Stats[3].BaseStat, bar.ViewAs(float64(m.data.Stats[3].BaseStat)/255.0))
	fmt.Fprintf(&section, "Special Defense: %d\n%s\n", m.data.Stats[4].BaseStat, bar.ViewAs(float64(m.data.Stats[4].BaseStat)/255.0))
	fmt.Fprintf(&section, "Speed: %d\n%s\n", m.data.Stats[5].BaseStat, bar.ViewAs(float64(m.data.Stats[5].BaseStat)/255.0))
	section.WriteString("\n")
	fmt.Fprintf(&section, "Total: %d", m.data.Stats[0].BaseStat+m.data.Stats[1].BaseStat+m.data.Stats[2].BaseStat+m.data.Stats[3].BaseStat+m.data.Stats[4].BaseStat+m.data.Stats[5].BaseStat)

	return section.String()
}

var baseStyle = lipgloss.NewStyle().
	BorderStyle(lipgloss.NormalBorder()).
	BorderForeground(lipgloss.Color("240"))

func pkmnMoveView(m model) string {
	m.moveTable.Focus()
	return baseStyle.Render(m.moveTable.View())
}

func pkmnSpriteView(m model) string {
	if m.errorMsg != "" {
		return fmt.Sprintf("Error loading or rendering sprite :(\n%s", m.errorMsg)
	}
	if m.sprite == nil {
		return fmt.Sprintf("Loading %s", m.spinner.View())
	}
	img, err := m.sprite.Render()
	if err != nil {
		return fmt.Sprintf("Failed to render sprite :(\n%s", err.Error())
	}
	return img
}

func pkmnCryView(m model) string {
	return ""
}
