package cmd

import (
	"fmt"

	"ordin/internal/undo"

	"github.com/spf13/cobra"
)

var undoCmd = &cobra.Command{
	Use:   "undo",
	Short: "Undo the most recent ordin session",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := undo.Undo(); err != nil {
			return err
		}
		fmt.Fprintln(cmd.OutOrStdout(), "Undo complete.")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(undoCmd)
}
