package internal

import (
	"context"
	"ordin/internal/domain"
	"ordin/internal/executor"
	"ordin/internal/parser"
	"ordin/internal/planner"
	"ordin/internal/recovery"
	"os"
	"path/filepath"
	"time"
)

type Ordin struct {
	Execution *executor.Execution
}

func NewOrdin() *Ordin {
	return &Ordin{}
}

func (o *Ordin) Check(rulesdest string) error {
	return parser.ValidateFile(rulesdest)
}

func (o *Ordin) DryRun(rulesdest string, workingDir string) (map[string]*domain.Action, error) {
	rules, err := parser.ValidateAndSort(rulesdest)
	if err != nil {
		return nil, err
	}

	compiledRules := planner.GetCompiledRules(rules)
	return planner.Planner(rules, compiledRules, workingDir)
}

func (o *Ordin) NewSession(actions []domain.Action) error {
	now := time.Now()
	timestamp := now.Format("2006-01-02_15-04-05")
	base, err := os.UserConfigDir()
	if err != nil {
		return err
	}

	dirString := filepath.Join(base, "ordin", "session", timestamp)
	err = os.MkdirAll(dirString, 0o750)
	if err != nil {
		return err
	}

	trashPath := filepath.Join(dirString, "trash")
	err = os.MkdirAll(trashPath, 0o750)
	if err != nil {
		return err
	}

	logDirPath := filepath.Join(dirString, "log")
	err = os.MkdirAll(logDirPath, 0o750)
	if err != nil {
		return err
	}

	logPath := filepath.Join(logDirPath, "log.ndjson")
	errPath := filepath.Join(logDirPath, "err.ndjson")

	o.Execution, err = executor.NewExecution(logPath, errPath, trashPath, actions)
	return err
}

func (o *Ordin) Execute(actions []domain.Action, context context.Context, numWorkers int) (*domain.RunRes, error) {
	if err := o.NewSession(actions); err != nil {
		return nil, err
	}

	return o.Execution.Execute(context, numWorkers)
}

func (o *Ordin) Recover() (*domain.RunRes, error) {
	return recovery.Recover()
}
