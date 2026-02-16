package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/tyroneavnit/crn/internal/runner"
	"github.com/tyroneavnit/crn/internal/store"
	"github.com/tyroneavnit/crn/internal/types"
)

var addCmd = &cobra.Command{
	Use:   "add",
	Short: "Add a new scheduled job",
	Long: `Add a new scheduled job to crn.

Schedule formats:
  5m           Every 5 minutes
  1h           Every hour
  7:00         Daily at 7:00 AM
  14:30        Daily at 2:30 PM
  mon-fri 9:00 Weekdays at 9 AM
  sat 10:00    Saturdays at 10 AM`,
	RunE: runAdd,
}

var (
	addName        string
	addCommand     string
	addSchedule    string
	addTags        string
	addDescription string
)

func init() {
	addCmd.Flags().StringVar(&addName, "name", "", "Unique job name (required)")
	addCmd.Flags().StringVar(&addCommand, "command", "", "Shell command to run (required)")
	addCmd.Flags().StringVar(&addSchedule, "schedule", "", "Schedule: 5m, 1h, 7:00, mon-fri 9:00 (required)")
	addCmd.Flags().StringVar(&addTags, "tags", "", "Comma-separated tags")
	addCmd.Flags().StringVar(&addDescription, "description", "", "What this job does")

	addCmd.MarkFlagRequired("name")
	addCmd.MarkFlagRequired("command")
	addCmd.MarkFlagRequired("schedule")

	rootCmd.AddCommand(addCmd)
}

func runAdd(cmd *cobra.Command, args []string) error {
	repoRoot, _ := os.Getwd()

	if err := store.RequireInit(repoRoot); err != nil {
		return err
	}

	input := types.JobInput{
		Name:        addName,
		Command:     addCommand,
		Schedule:    addSchedule,
		Description: addDescription,
	}

	if addTags != "" {
		input.Tags = splitAndTrim(addTags)
	}

	r := runner.New(repoRoot)
	job, err := r.Add(input)
	if err != nil {
		return err
	}

	if humanOutput {
		fmt.Printf("\033[32m✓ Added job %s\033[0m (%s)\n", job.Name, job.ID)
		fmt.Printf("  Schedule: %s\n", job.Schedule)
		fmt.Printf("  Command:  %s\n", job.Command)
	} else {
		json.NewEncoder(os.Stdout).Encode(map[string]interface{}{
			"id":       job.ID,
			"name":     job.Name,
			"schedule": job.Schedule,
			"enabled":  job.Enabled,
		})
	}

	return nil
}

func splitAndTrim(s string) []string {
	parts := strings.Split(s, ",")
	result := make([]string, 0, len(parts))
	for _, p := range parts {
		trimmed := strings.TrimSpace(p)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}
