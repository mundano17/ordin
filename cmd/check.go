package cmd

import (
	"fmt"
	"log"
	"path/filepath"

	"ordin/internal/parser"

	"github.com/spf13/cobra"
)

var checkCmd = &cobra.Command{
	Use:   "check <rules.yaml>",
	Short: "Validate a rules YAML configuration file",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		rulesPath := args[0]
		rulesPath, err := filepath.Abs(rulesPath)
		if err != nil {
			log.Fatal(err)
		}
		if err := parser.ValidateFile(rulesPath); err != nil {
			return err
		}
		fmt.Fprintln(cmd.OutOrStdout(), "Rules are valid.")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(checkCmd)
}
