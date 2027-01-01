// Package planner provides functionality to plan file operations based on defined rules.
package planner

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"ordin/internal/parser"
)

type Action struct {
	FileName  string
	SrcPath   string
	ToDelete  bool
	DestPaths map[string]struct{}
}

func matchesDataSize(size parser.DataSize, fileSize int64) bool {
	if !size.Enable {
		return true
	}

	switch size.Unit {
	case "KB":
		fileSize /= 1024
	case "MB":
		fileSize /= 1024 * 1024
	case "GB":
		fileSize /= 1024 * 1024 * 1024
	}

	if size.Equal != 0 && fileSize == int64(size.Equal) {
		return true
	}

	if fileSize < int64(size.Min) {
		return false
	}

	if size.Max != 0 && fileSize > int64(size.Max) {
		return false
	}

	if size.Equal != 0 && fileSize != int64(size.Equal) {
		return false
	}

	return true
}

func addPath(act parser.Action, srcPath string, fileName string, m map[string]*Action) {
	if _, ok := m[srcPath]; !ok {
		f := Action{
			DestPaths: make(map[string]struct{}),
			ToDelete:  false,
			SrcPath:   srcPath,
			FileName:  fileName,
		}
		m[srcPath] = &f
	}

	if act.Delete && !m[srcPath].ToDelete {
		m[srcPath].ToDelete = act.Delete
	}

	if act.Copy != "" {
		m[srcPath].DestPaths[act.Copy] = struct{}{}
	}

	if act.Move != "" {
		m[srcPath].DestPaths[act.Move] = struct{}{}
		m[srcPath].ToDelete = true
	}
}

type compiledRule struct {
	rule parser.Rule
	re   *regexp.Regexp
}

func GetCompiledRules(rules []parser.Rule) []compiledRule {
	var compiled []compiledRule
	for _, rule := range rules {
		pattern := fmt.Sprintf("%s.*%s$", rule.Options.Name, rule.Options.Extension)
		if !rule.Options.Enable {
			continue
		}
		compiled = append(compiled, compiledRule{
			rule: rule,
			re:   regexp.MustCompile(pattern),
		})
	}

	return compiled
}

func Planner(rules []parser.Rule, compiled []compiledRule, workingDir string) (map[string]*Action, error) {
	actions := make(map[string]*Action)

	err := filepath.WalkDir(workingDir, func(srcPath string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			if strings.HasPrefix(d.Name(), ".ordin-temp-") || strings.HasPrefix(d.Name(), ".ordin-trash-") {
				return filepath.SkipDir
			}
			return nil
		}

		f, err := os.Lstat(srcPath)
		if err != nil {
			return err
		}

		if f.Mode()&fs.ModeSymlink != 0 {
			return nil
		}

		for _, cr := range compiled {
			if !cr.re.MatchString(d.Name()) {
				continue
			}

			if !matchesDataSize(cr.rule.Options.DataSize, f.Size()) {
				continue
			}

			addPath(cr.rule.Options.Action, srcPath, f.Name(), actions)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return actions, nil
}
