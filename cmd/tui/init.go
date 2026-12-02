// Package dryrun TUI stuff
package tui

import (
	"fmt"
	"os"

	"ordin/internal/domain"

	"charm.land/bubbles/v2/help"
	tea "charm.land/bubbletea/v2"
)

type model struct {
	displayPathActions []displayPathAction
	cursor             int
	keys               keyMap
	help               help.Model
	confirmed          bool
}

func getRows(destPaths []string) []row {
	rows := []row{}
	for _, path := range destPaths {
		rows = append(rows, row{path: path, selected: true})
	}

	return rows
}

func (r rows) returnChosenRows() []string {
	destPaths := []string{}
	for _, row := range r {
		if row.selected {
			destPaths = append(destPaths, row.path)
		}
	}

	return destPaths
}

func (m model) returnChosenPathActions() []domain.Action {
	chosenPathActions := []domain.Action{}
	for _, pa := range m.displayPathActions {
		y := domain.Action{DestPaths: pa.destPaths.returnChosenRows(), ToDelete: pa.toDelete, SrcPath: pa.Srcpath, FileName: pa.fileName}
		chosenPathActions = append(chosenPathActions, y)
	}

	return chosenPathActions
}

func InitializeDryRun(pathActions map[string]*domain.Action) []domain.Action {
	p := tea.NewProgram(initializeModel(pathActions))
	tmodel, err := p.Run()
	if err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}

	m, ok := tmodel.(model)
	if !ok || !m.confirmed {
		return nil
	}

	return m.returnChosenPathActions()
}
