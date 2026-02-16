package main

import (
	"encoding/json"
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/spf13/cobra"
	"github.com/tyroneavnit/crn/internal/launchctl"
	"github.com/tyroneavnit/crn/internal/plist"
	"github.com/tyroneavnit/crn/internal/store"
)

var lsCmd = &cobra.Command{
	Use:   "ls",
	Short: "List all jobs",
	RunE:  runLs,
}

var lsAll bool

func init() {
	lsCmd.Flags().BoolVar(&lsAll, "all", false, "Include removed jobs")
	rootCmd.AddCommand(lsCmd)
}

func runLs(cmd *cobra.Command, args []string) error {
	repoRoot, _ := os.Getwd()

	if err := store.RequireInit(repoRoot); err != nil {
		return err
	}

	var jobs []*jobListEntry

	if lsAll {
		state, err := store.GetLatestState(repoRoot)
		if err != nil {
			return err
		}
		for _, j := range state {
			entry := &jobListEntry{
				ID:       j.ID,
				Name:     j.Name,
				Schedule: j.Schedule,
				Enabled:  j.Enabled,
				Status:   string(j.Status),
			}
			if j.Enabled {
				label := plist.Label(j.Name)
				entry.Loaded = launchctl.IsLoaded(label)
			}
			jobs = append(jobs, entry)
		}
	} else {
		active, err := store.GetActiveJobs(repoRoot)
		if err != nil {
			return err
		}
		for _, j := range active {
			entry := &jobListEntry{
				ID:       j.ID,
				Name:     j.Name,
				Schedule: j.Schedule,
				Enabled:  j.Enabled,
				Status:   string(j.Status),
			}
			if j.Enabled {
				label := plist.Label(j.Name)
				entry.Loaded = launchctl.IsLoaded(label)
			}
			jobs = append(jobs, entry)
		}
	}

	if humanOutput {
		if len(jobs) == 0 {
			fmt.Println("No jobs found.")
			return nil
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "NAME\tSCHEDULE\tENABLED\tLOADED\tSTATUS")
		for _, j := range jobs {
			loaded := "-"
			if j.Enabled {
				if j.Loaded {
					loaded = "yes"
				} else {
					loaded = "no"
				}
			}
			enabled := "yes"
			if !j.Enabled {
				enabled = "no"
			}
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n", j.Name, j.Schedule, enabled, loaded, j.Status)
		}
		w.Flush()
	} else {
		json.NewEncoder(os.Stdout).Encode(jobs)
	}

	return nil
}

type jobListEntry struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Schedule string `json:"schedule"`
	Enabled  bool   `json:"enabled"`
	Loaded   bool   `json:"loaded"`
	Status   string `json:"status"`
}
