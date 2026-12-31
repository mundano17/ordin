package cmd

import (
	"fmt"

	"ordin/internal/parser"

	"github.com/spf13/cobra"
)

var checkCmd = &cobra.Command{
	Use:   "check <rules.yaml>",
	Short: "Validate a rules YAML configuration file",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := parser.ValidateFile(args[0]); err != nil {
			return err
		}
		fmt.Fprintln(cmd.OutOrStdout(), "Rules are valid.")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(checkCmd)
}
