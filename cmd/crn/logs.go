package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/tyroneavnit/crn/internal/plist"
	"github.com/tyroneavnit/crn/internal/store"
)

var logsCmd = &cobra.Command{
	Use:   "logs <name>",
	Short: "Show job output logs",
	Args:  cobra.ExactArgs(1),
	RunE:  runLogs,
}

var logsTail int

func init() {
	logsCmd.Flags().IntVarP(&logsTail, "tail", "n", 50, "Number of lines to show")
	rootCmd.AddCommand(logsCmd)
}

func runLogs(cmd *cobra.Command, args []string) error {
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

	logPath := plist.LogPath(name)
	f, err := os.Open(logPath)
	if err != nil {
		if os.IsNotExist(err) {
			if humanOutput {
				fmt.Printf("No logs yet for %s\n", name)
			} else {
				json.NewEncoder(os.Stdout).Encode(map[string]interface{}{
					"name":  name,
					"lines": []string{},
					"path":  logPath,
				})
			}
			return nil
		}
		return fmt.Errorf("failed to open log: %w", err)
	}
	defer f.Close()

	// Read all lines then take last N
	var allLines []string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		allLines = append(allLines, scanner.Text())
	}

	start := 0
	if len(allLines) > logsTail {
		start = len(allLines) - logsTail
	}
	lines := allLines[start:]

	if humanOutput {
		if len(lines) == 0 {
			fmt.Printf("No logs yet for %s\n", name)
			return nil
		}
		for _, line := range lines {
			fmt.Println(line)
		}
	} else {
		json.NewEncoder(os.Stdout).Encode(map[string]interface{}{
			"name":  name,
			"lines": lines,
			"path":  logPath,
		})
	}

	return nil
}
