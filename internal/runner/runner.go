package runner

import (
	"fmt"
	"os/exec"
	"time"

	"github.com/tyroneavnit/crn/internal/id"
	"github.com/tyroneavnit/crn/internal/index"
	"github.com/tyroneavnit/crn/internal/launchctl"
	"github.com/tyroneavnit/crn/internal/plist"
	"github.com/tyroneavnit/crn/internal/schedule"
	"github.com/tyroneavnit/crn/internal/store"
	"github.com/tyroneavnit/crn/internal/types"
)

type Runner struct {
	repoRoot string
}

func New(repoRoot string) *Runner {
	return &Runner{repoRoot: repoRoot}
}

func (r *Runner) Add(input types.JobInput) (*types.Job, error) {
	// Check for duplicate name
	existing, err := store.GetJobByName(input.Name, r.repoRoot)
	if err != nil {
		return nil, fmt.Errorf("failed to check existing job: %w", err)
	}
	if existing != nil {
		return nil, fmt.Errorf("job %q already exists (ID: %s). Remove it first or use a different name", input.Name, existing.ID)
	}

	// Parse schedule
	sched, err := schedule.Parse(input.Schedule)
	if err != nil {
		return nil, fmt.Errorf("invalid schedule: %w", err)
	}

	// Generate ID
	jobID := id.Generate(input.Name)

	// Create job
	job := types.NewJob(jobID, input)

	// Step 1: Write to JSONL
	if err := store.AppendJob(job, r.repoRoot); err != nil {
		return nil, fmt.Errorf("failed to save job: %w", err)
	}

	// Step 2: Generate and write plist
	plistPath, err := plist.Write(input.Name, input.Command, sched)
	if err != nil {
		// Rollback: we can't un-append JSONL easily, but the job won't be loaded
		return nil, fmt.Errorf("failed to write plist: %w", err)
	}

	// Step 3: Bootstrap into launchd
	if err := launchctl.Bootstrap(plistPath); err != nil {
		// Rollback: remove plist
		plist.Remove(input.Name)
		return nil, fmt.Errorf("failed to load job: %w", err)
	}

	// Step 4: Update index
	db, err := index.Open(r.repoRoot)
	if err != nil {
		return nil, fmt.Errorf("failed to open index: %w", err)
	}
	defer db.Close()

	if err := db.IndexJob(job); err != nil {
		return nil, fmt.Errorf("failed to index job: %w", err)
	}

	return job, nil
}

func (r *Runner) Remove(name string) error {
	job, err := store.GetJobByName(name, r.repoRoot)
	if err != nil {
		return fmt.Errorf("failed to find job: %w", err)
	}
	if job == nil {
		return fmt.Errorf("job %q not found", name)
	}

	// Step 1: Bootout from launchd
	label := plist.Label(name)
	if err := launchctl.Bootout(label); err != nil {
		return fmt.Errorf("failed to unload job: %w", err)
	}

	// Step 2: Remove plist
	if err := plist.Remove(name); err != nil {
		return fmt.Errorf("failed to remove plist: %w", err)
	}

	// Step 3: Mark removed in JSONL
	job.Status = types.StatusRemoved
	job.Enabled = false
	job.UpdatedAt = time.Now().UTC().Format(time.RFC3339Nano)
	if err := store.AppendJob(job, r.repoRoot); err != nil {
		return fmt.Errorf("failed to update job: %w", err)
	}

	// Step 4: Update index
	db, err := index.Open(r.repoRoot)
	if err != nil {
		return fmt.Errorf("failed to open index: %w", err)
	}
	defer db.Close()

	if err := db.IndexJob(job); err != nil {
		return fmt.Errorf("failed to index job: %w", err)
	}

	return nil
}

func (r *Runner) Enable(name string) error {
	job, err := store.GetJobByName(name, r.repoRoot)
	if err != nil {
		return fmt.Errorf("failed to find job: %w", err)
	}
	if job == nil {
		return fmt.Errorf("job %q not found", name)
	}

	if job.Enabled {
		return fmt.Errorf("job %q is already enabled", name)
	}

	// Re-parse schedule and write plist
	sched, err := schedule.Parse(job.Schedule)
	if err != nil {
		return fmt.Errorf("invalid schedule: %w", err)
	}

	plistPath, err := plist.Write(name, job.Command, sched)
	if err != nil {
		return fmt.Errorf("failed to write plist: %w", err)
	}

	if err := launchctl.Bootstrap(plistPath); err != nil {
		return fmt.Errorf("failed to load job: %w", err)
	}

	// Update state
	job.Enabled = true
	job.UpdatedAt = time.Now().UTC().Format(time.RFC3339Nano)
	if err := store.AppendJob(job, r.repoRoot); err != nil {
		return fmt.Errorf("failed to update job: %w", err)
	}

	db, err := index.Open(r.repoRoot)
	if err != nil {
		return fmt.Errorf("failed to open index: %w", err)
	}
	defer db.Close()

	return db.IndexJob(job)
}

func (r *Runner) Disable(name string) error {
	job, err := store.GetJobByName(name, r.repoRoot)
	if err != nil {
		return fmt.Errorf("failed to find job: %w", err)
	}
	if job == nil {
		return fmt.Errorf("job %q not found", name)
	}

	if !job.Enabled {
		return fmt.Errorf("job %q is already disabled", name)
	}

	label := plist.Label(name)
	if err := launchctl.Bootout(label); err != nil {
		return fmt.Errorf("failed to unload job: %w", err)
	}

	job.Enabled = false
	job.UpdatedAt = time.Now().UTC().Format(time.RFC3339Nano)
	if err := store.AppendJob(job, r.repoRoot); err != nil {
		return fmt.Errorf("failed to update job: %w", err)
	}

	db, err := index.Open(r.repoRoot)
	if err != nil {
		return fmt.Errorf("failed to open index: %w", err)
	}
	defer db.Close()

	return db.IndexJob(job)
}

func (r *Runner) Run(name string) error {
	job, err := store.GetJobByName(name, r.repoRoot)
	if err != nil {
		return fmt.Errorf("failed to find job: %w", err)
	}
	if job == nil {
		return fmt.Errorf("job %q not found", name)
	}

	cmd := exec.Command("/bin/bash", "-c", job.Command)
	output, err := cmd.CombinedOutput()
	if len(output) > 0 {
		fmt.Print(string(output))
	}
	if err != nil {
		return fmt.Errorf("job failed: %w", err)
	}

	return nil
}
