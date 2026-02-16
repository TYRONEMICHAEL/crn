package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/tyroneavnit/crn/internal/runner"
	"github.com/tyroneavnit/crn/internal/store"
)

var rmCmd = &cobra.Command{
	Use:   "rm <name>",
	Short: "Remove a job",
	Args:  cobra.ExactArgs(1),
	RunE:  runRm,
}

func init() {
	rootCmd.AddCommand(rmCmd)
}

func runRm(cmd *cobra.Command, args []string) error {
	repoRoot, _ := os.Getwd()
	name := args[0]

	if err := store.RequireInit(repoRoot); err != nil {
		return err
	}

	r := runner.New(repoRoot)
	if err := r.Remove(name); err != nil {
		return err
	}

	if humanOutput {
		fmt.Printf("\033[32m✓ Removed %s\033[0m\n", name)
	} else {
		json.NewEncoder(os.Stdout).Encode(map[string]interface{}{
			"name":   name,
			"status": "removed",
		})
	}

	return nil
}
