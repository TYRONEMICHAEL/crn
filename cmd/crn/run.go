package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/tyroneavnit/crn/internal/runner"
	"github.com/tyroneavnit/crn/internal/store"
)

var runJobCmd = &cobra.Command{
	Use:   "run <name>",
	Short: "Run a job immediately",
	Args:  cobra.ExactArgs(1),
	RunE:  runRunJob,
}

func init() {
	rootCmd.AddCommand(runJobCmd)
}

func runRunJob(cmd *cobra.Command, args []string) error {
	repoRoot, _ := os.Getwd()
	name := args[0]

	if err := store.RequireInit(repoRoot); err != nil {
		return err
	}

	r := runner.New(repoRoot)
	if err := r.Run(name); err != nil {
		return err
	}

	if humanOutput {
		fmt.Printf("\033[32m✓ Ran %s\033[0m\n", name)
	} else {
		json.NewEncoder(os.Stdout).Encode(map[string]interface{}{
			"name":   name,
			"status": "completed",
		})
	}

	return nil
}
