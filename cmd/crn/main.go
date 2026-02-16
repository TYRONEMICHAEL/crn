package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var version = "0.1.0"

var humanOutput bool

var rootCmd = &cobra.Command{
	Use:   "crn",
	Short: "Local job scheduler CLI for AI agents",
	Long: `crn wraps macOS launchd behind a clean CLI designed for AI agents.

Add scheduled jobs with human-friendly schedules, get JSON back,
check logs, manage lifecycle. Built for agents, usable by humans.`,
	Version: version,
}

func init() {
	rootCmd.PersistentFlags().BoolVar(&humanOutput, "human", false, "Use human-readable output instead of JSON")
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
