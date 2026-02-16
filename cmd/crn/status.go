package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/tyroneavnit/crn/internal/launchctl"
	"github.com/tyroneavnit/crn/internal/plist"
	"github.com/tyroneavnit/crn/internal/store"
)

var statusCmd = &cobra.Command{
	Use:   "status <name>",
	Short: "Show job details and status",
	Args:  cobra.ExactArgs(1),
	RunE:  runStatus,
}

func init() {
	rootCmd.AddCommand(statusCmd)
}

func runStatus(cmd *cobra.Command, args []string) error {
	repoRoot, _ := os.Getwd()
	name := args[0]

	if err := store.RequireInit(repoRoot); err != nil {
		return err
	}

	job, err := store.GetJobByName(name, repoRoot)
	if err != nil {
		return err
	}
	if job == nil {
		return fmt.Errorf("job %q not found", name)
	}

	label := plist.Label(name)
	svcStatus, _ := launchctl.Print(label)

	if humanOutput {
		fmt.Printf("\033[1m%s\033[0m (%s)\n", job.Name, job.ID)
		fmt.Printf("  Command:    %s\n", job.Command)
		fmt.Printf("  Schedule:   %s\n", job.Schedule)
		fmt.Printf("  Enabled:    %v\n", job.Enabled)
		fmt.Printf("  Created:    %s\n", job.CreatedAt)
		fmt.Printf("  Updated:    %s\n", job.UpdatedAt)
		if job.Description != "" {
			fmt.Printf("  Description: %s\n", job.Description)
		}
		if svcStatus != nil {
			fmt.Printf("  Loaded:     %v\n", svcStatus.IsLoaded)
			if svcStatus.IsRunning {
				fmt.Printf("  PID:        %s\n", svcStatus.PID)
			}
			if svcStatus.LastExit != "" {
				fmt.Printf("  Last exit:  %s\n", svcStatus.LastExit)
			}
		}
	} else {
		result := map[string]interface{}{
			"id":         job.ID,
			"name":       job.Name,
			"command":    job.Command,
			"schedule":   job.Schedule,
			"enabled":    job.Enabled,
			"created_at": job.CreatedAt,
			"updated_at": job.UpdatedAt,
		}
		if job.Description != "" {
			result["description"] = job.Description
		}
		if svcStatus != nil {
			result["loaded"] = svcStatus.IsLoaded
			result["running"] = svcStatus.IsRunning
			if svcStatus.LastExit != "" {
				result["last_exit_code"] = svcStatus.LastExit
			}
		}
		json.NewEncoder(os.Stdout).Encode(result)
	}

	return nil
}
