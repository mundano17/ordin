// Package rules aims to parse, validate, plan and execute rules
package rules

import (
	"cmp"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

type Action struct {
	Move   string `yaml:"move"`
	Delete bool   `yaml:"delete"`
	Copy   string `yaml:"copy"`
}

type DataSize struct {
	Enable bool    `yaml:"enable"`
	Max    float32 `yaml:"max,omitempty"`
	Min    float32 `yaml:"min,omitempty"`
	Equal  float32 `yaml:"equal,omitempty"`
	Unit   string  `yaml:"unit,omitempty"`
}

type RuleOptions struct {
	Name      string   `yaml:"name"`
	Extension string   `yaml:"extension"`
	Action    Action   `yaml:"action"`
	DataSize  DataSize `yaml:"dataSize"`
	Enable    bool     `yaml:"enable"`
	Priority  int      `yaml:"priority"`
}

type Rule struct {
	Name    string
	Options RuleOptions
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

func validateRegex(data string) error {
	_, err := regexp.Compile(data)
	return err
}

func validatePath(path string) error {
	_, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("path does not exist: %s\n", path)
		}
		return err
	}
	return nil
}

func (r *RuleOptions) normalize() {
	if r.Name == "" {
		r.Name = "."
	}
	if r.Extension == "" {
		r.Extension = "."
	}
	r.Action.Copy = strings.TrimSpace(r.Action.Copy)
	r.Action.Move = strings.TrimSpace(r.Action.Move)
	r.DataSize.Unit = strings.ToUpper(strings.TrimSpace(r.DataSize.Unit))
}

func (data Action) validate() error {
	if data.Copy == "" && data.Move == "" && !data.Delete {
		return fmt.Errorf("action field is redundant")
	}

	if err := validatePath(data.Move); err != nil && data.Move != "" {
		return fmt.Errorf("path error in move, %w", err)
	}

	if err := validatePath(data.Copy); err != nil && data.Copy != "" {
		return fmt.Errorf("path error in copy, %w", err)
	}

	return nil
}

func (data DataSize) validate() error {
	if data.Unit != "KB" && data.Unit != "MB" && data.Unit != "GB" {
		return fmt.Errorf("invalid data unit, use 'KB' or 'MB' or 'GB'")
	}

	if data.Min < 0 {
		return fmt.Errorf("min is negative")
	}

	if data.Equal < 0 {
		return fmt.Errorf("equal is negative")
	}

	if data.Max < 0 {
		return fmt.Errorf("max is negative")
	}

	if data.Min >= data.Max && data.Max != 0 {
		return fmt.Errorf("max is lesser than min")
	}

	return nil
}

func (r Rule) validate() error {
	if err := validateRegex(r.Options.Name); err != nil {
		return fmt.Errorf("%s: %w", r.Name, err)
	}

	if err := validateRegex(r.Options.Extension); err != nil {
		return fmt.Errorf("%s: %w", r.Name, err)
	}

	if err := r.Options.Action.validate(); err != nil {
		return fmt.Errorf("%s: %w", r.Name, err)
	}

	if err := r.Options.DataSize.validate(); err != nil {
		return fmt.Errorf("%s: %w", r.Name, err)
	}

	return nil
}

func validate(data []Rule) error {
	for _, rule := range data {
		if err := rule.validate(); err != nil {
			return err
		}
	}
	return nil
}

// ValidateFile function is made for the check command
func ValidateFile(rulesDest string) error {
	data, err := os.ReadFile(rulesDest)
	if err != nil {
		return err
	}

	r, err := LoadRules(data)
	if err != nil {
		return err
	}

	return validate(r)
}

// ValidateAndSort is made for dryrun and run commands.
func ValidateAndSort(rulesDest string) ([]Rule, error) {
	data, err := os.ReadFile(rulesDest)
	if err != nil {
		return nil, err
	}

	r, err := LoadRules(data)
	if err != nil {
		return nil, err
	}

	if err = validate(r); err != nil {
		return nil, err
	}

	sortByPriority(r)
	return r, nil
}

func sortByPriority(data []Rule) {
	slices.SortFunc(data, func(a, b Rule) int {
		return cmp.Compare(a.Options.Priority, b.Options.Priority)
	})
}
