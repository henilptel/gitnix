package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// CheckItem is a single diagnostic line rendered in the terminal UI.
type CheckItem struct {
	Name   string
	Status string
	Detail string
}

type checksModel struct {
	items []CheckItem
}

func newChecksModel(items []CheckItem) checksModel {
	copied := make([]CheckItem, len(items))
	copy(copied, items)
	return checksModel{items: copied}
}

func (m checksModel) Init() tea.Cmd {
	return nil
}

func (m checksModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch message := msg.(type) {
	case tea.KeyMsg:
		switch message.String() {
		case "q", "esc", "ctrl+c", "enter":
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m checksModel) View() string {
	header := lipgloss.NewStyle().Bold(true).Render("Gitnix Doctor")
	rows := make([]string, 0, len(m.items)+2)
	rows = append(rows, header, "")
	for _, item := range m.items {
		rows = append(rows, fmt.Sprintf("- %s: %s (%s)", item.Name, item.Status, item.Detail))
	}
	rows = append(rows, "", "Press Enter to exit")
	return lipgloss.NewStyle().Padding(1, 2).Render(lipgloss.JoinVertical(lipgloss.Left, rows...))
}

// RunChecks opens an interactive doctor summary view.
func RunChecks(items []CheckItem) error {
	model := newChecksModel(items)
	program := tea.NewProgram(model)
	_, err := program.Run()
	return err
}
