package cmd

import (
	"fmt"
	"log"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"ordin/internal/parser"
	"ordin/internal/planner"
	"ordin/internal/run"

	"github.com/spf13/cobra"
)

var (
	dryRun  bool
	workers int
)

var runCmd = &cobra.Command{
	Use:   "run <rules.yaml> <working-dir>",
	Short: "Plan and execute file organization rules",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		rulesPath, workingDir := args[0], args[1]

		rulesPath, err := filepath.Abs(rulesPath)
		if err != nil {
			log.Fatal(err)
		}
		workingDir, err = filepath.Abs(workingDir)
		if err != nil {
			log.Fatal(err)
		}

		rules, err := parser.LoadAndValidate(rulesPath)
		if err != nil {
			return err
		}

		compiled := planner.GetCompiledRules(rules)
		actions, err := planner.Planner(rules, compiled, workingDir)
		if err != nil {
			return err
		}

		if len(actions) == 0 {
			fmt.Fprintln(cmd.OutOrStdout(), "No matching files found.")
			return nil
		}

		if dryRun {
			out := cmd.OutOrStdout()
			for _, src := range slices.Sorted(maps.Keys(actions)) {
				act := actions[src]
				dests := slices.Sorted(maps.Keys(act.DestPaths))
				switch {
				case len(dests) == 1 && act.ToDelete:
					fmt.Fprintf(out, "MOVE   %s -> %s\n", src, dests[0])
				case len(dests) == 0 && act.ToDelete:
					fmt.Fprintf(out, "DELETE %s\n", src)
				default:
					fmt.Fprintf(out, "COPY   %s -> %s\n", src, strings.Join(dests, ", "))
					if act.ToDelete {
						fmt.Fprintf(out, "DELETE %s\n", src)
					}
				}
			}
			return nil
		}

		return run.Run(actions, cmd.Context(), workers)
	},
}

func init() {
	runCmd.Flags().BoolVar(&dryRun, "dry-run", false, "Print planned operations without modifying files")
	runCmd.Flags().IntVarP(&workers, "workers", "w", 4, "Number of concurrent workers")
	rootCmd.AddCommand(runCmd)
}
