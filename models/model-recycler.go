package models

import (
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/term"
)

type sessionState uint

const (
	firstView sessionState = iota
	secondView
)

var (
	windowSelectedStyle = lipgloss.NewStyle().
				Width(100).
				Height(5).
				Align(lipgloss.Left, lipgloss.Center).
				BorderStyle(lipgloss.DoubleBorder())
	windowBlurStyle = lipgloss.NewStyle().
			Width(100).
			Height(5).
			Align(lipgloss.Left, lipgloss.Center).
			BorderStyle(lipgloss.NormalBorder())
	helpStyle                = lipgloss.NewStyle().Foreground(lipgloss.Color("241")).Background(lipgloss.Color("#D3D3D3"))
	windowSelectedInputStyle = lipgloss.NewStyle().
					Width(100).
					Height(10).
					Align(lipgloss.Left, lipgloss.Center).
					BorderStyle(lipgloss.DoubleBorder())
)

type recyclerModel struct {
	state sessionState
	// models
	err error
}

func NewRecyclerModel() recyclerModel {
	return recyclerModel{
		// models: newModels()
	}
}

func (m recyclerModel) Init() tea.Cmd {
	return nil
}

func (m recyclerModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	var cmds []tea.Cmd

	_ = cmd

	// INFO: dynamically adjust width based on terminal size
	w, _, _ := term.GetSize(os.Stdout.Fd())
	windowSelectedStyle = windowSelectedStyle.Width(w - 5)
	windowBlurStyle = windowBlurStyle.Width(w - 5)
	windowSelectedInputStyle = windowSelectedInputStyle.Width(w - 5)

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case tea.KeyCtrlC.String():
			return m, tea.Quit
		}
		switch m.state {
		case firstView:
			// firstViewUpdate
		case secondView:
			// secondViewUpdate
		}
	case error:
		m.err = msg
		return m, nil
	}
	return m, tea.Batch(cmds...)
}

func (m recyclerModel) View() string {
	var s string
	if m.state == firstView {
		s += ""
	} else if m.state == secondView {
		s += ""
	}
	return s
}
