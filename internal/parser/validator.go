package parser

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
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
	if r.Action.Copy != "" {
		if abs, err := filepath.Abs(r.Action.Copy); err == nil {
			r.Action.Copy = abs
		}
	}
	r.Action.Move = strings.TrimSpace(r.Action.Move)
	if r.Action.Move != "" {
		if abs, err := filepath.Abs(r.Action.Move); err == nil {
			r.Action.Move = abs
		}
	}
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

func validateNonNegative(value float32, value_name string) error {
	if value < 0 {
		return fmt.Errorf("%s is negative", value_name)
	}
	return nil
}

func (data DataSize) validate() error {
	if data.Unit != "KB" && data.Unit != "MB" && data.Unit != "GB" {
		return fmt.Errorf("invalid data unit, use 'KB' or 'MB' or 'GB'")
	}

	if err := validateNonNegative(data.Equal, "equal"); err != nil {
		return err
	}

	if err := validateNonNegative(data.Max, "max"); err != nil {
		return err
	}

	if err := validateNonNegative(data.Min, "min"); err != nil {
		return err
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
