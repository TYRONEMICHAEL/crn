package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/tyroneavnit/crn/internal/store"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize crn in the current directory",
	RunE:  runInit,
}

func init() {
	rootCmd.AddCommand(initCmd)
}

func runInit(cmd *cobra.Command, args []string) error {
	repoRoot, err := os.Getwd()
	if err != nil {
		return err
	}

	crnDir := store.GetCrnDir(repoRoot)
	if _, err := os.Stat(crnDir); err == nil {
		if humanOutput {
			fmt.Println("crn is already initialized.")
		} else {
			json.NewEncoder(os.Stdout).Encode(map[string]interface{}{
				"status":  "exists",
				"message": "crn is already initialized",
				"path":    crnDir,
			})
		}
		return nil
	}

	if err := store.EnsureCrnDir(repoRoot); err != nil {
		return fmt.Errorf("failed to create .crn directory: %w", err)
	}

	jobsPath := store.GetJobsPath(repoRoot)
	f, err := os.Create(jobsPath)
	if err != nil {
		return fmt.Errorf("failed to create jobs file: %w", err)
	}
	f.Close()

	if humanOutput {
		fmt.Println("\033[32m✓ crn initialized\033[0m")
		fmt.Println()
		fmt.Println("Created .crn/ directory with empty job ledger.")
		fmt.Println("Add '.crn/index.sqlite' to .gitignore.")
	} else {
		json.NewEncoder(os.Stdout).Encode(map[string]interface{}{
			"status":  "initialized",
			"message": "crn initialized",
			"path":    crnDir,
		})
	}

	return nil
}
