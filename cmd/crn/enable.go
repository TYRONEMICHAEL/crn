package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/tyroneavnit/crn/internal/runner"
	"github.com/tyroneavnit/crn/internal/store"
)

var enableCmd = &cobra.Command{
	Use:   "enable <name>",
	Short: "Enable a disabled job",
	Args:  cobra.ExactArgs(1),
	RunE:  runEnable,
}

var disableCmd = &cobra.Command{
	Use:   "disable <name>",
	Short: "Disable an enabled job",
	Args:  cobra.ExactArgs(1),
	RunE:  runDisable,
}

func init() {
	rootCmd.AddCommand(enableCmd)
	rootCmd.AddCommand(disableCmd)
}

func runEnable(cmd *cobra.Command, args []string) error {
	repoRoot, _ := os.Getwd()
	name := args[0]

	if err := store.RequireInit(repoRoot); err != nil {
		return err
	}

	r := runner.New(repoRoot)
	if err := r.Enable(name); err != nil {
		return err
	}

	if humanOutput {
		fmt.Printf("\033[32m✓ Enabled %s\033[0m\n", name)
	} else {
		json.NewEncoder(os.Stdout).Encode(map[string]interface{}{
			"name":    name,
			"enabled": true,
		})
	}

	return nil
}

func runDisable(cmd *cobra.Command, args []string) error {
	repoRoot, _ := os.Getwd()
	name := args[0]

	if err := store.RequireInit(repoRoot); err != nil {
		return err
	}

	r := runner.New(repoRoot)
	if err := r.Disable(name); err != nil {
		return err
	}

	if humanOutput {
		fmt.Printf("\033[32m✓ Disabled %s\033[0m\n", name)
	} else {
		json.NewEncoder(os.Stdout).Encode(map[string]interface{}{
			"name":    name,
			"enabled": false,
		})
	}

	return nil
}
