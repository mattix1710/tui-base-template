package main

import (
	"fmt"
	"os"

	"tui-template/models" // replace "tui-template" with project name

	tea "github.com/charmbracelet/bubbletea"
)

func main() {

	mainRecycler := models.NewRecyclerModel()
	p := tea.NewProgram(mainRecycler, tea.WithAltScreen())

	output_model, err := p.Run()
	if err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}

	_ = output_model
}
