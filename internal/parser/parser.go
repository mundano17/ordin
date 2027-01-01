// Package parser parses and validate rules given in the YAML file.
package parser

import (
	"cmp"
	"os"
	"slices"

	"gopkg.in/yaml.v3"
)

type Rule struct {
	Name    string
	Options RuleOptions
}

func Validate(data []Rule) error {
	for _, rule := range data {
		if err := rule.validate(); err != nil {
			return err
		}
	}
	return nil
}

func loadFile(path string) ([]Rule, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	r, err := LoadRules(data)
	if err != nil {
		return nil, err
	}
	return r, nil
}

func sortByPriority(data []Rule) {
	slices.SortFunc(data, func(a, b Rule) int {
		return cmp.Compare(a.Options.Priority, b.Options.Priority)
	})
}

func ValidateAndSortByBytes(data []byte) ([]Rule, error) {
	rules, err := LoadRules(data)
	if err != nil {
		return nil, err
	}
	if err := Validate(rules); err != nil {
		return nil, err
	}

	sortByPriority(rules)
	return rules, nil
}

func LoadRules(data []byte) ([]Rule, error) {
	t := map[string]RuleOptions{}
	rules := []Rule{}
	err := yaml.Unmarshal(data, &t)
	if err != nil {
		return nil, err
	}

	for name, opts := range t {
		opts.normalize()
		newRule := Rule{Name: name, Options: opts}
		rules = append(rules, newRule)
	}
	return rules, nil
}

func ValidateFile(path string) error {
	r, err := loadFile(path)
	if err != nil {
		return err
	}

	return Validate(r)
}

func ValidateAndSort(path string) ([]Rule, error) {
	r, err := loadFile(path)
	if err != nil {
		return nil, err
	}

	if err = Validate(r); err != nil {
		return nil, err
	}

	sortByPriority(r)
	return r, nil
}
