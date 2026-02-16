package store

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/tyroneavnit/crn/internal/types"
)

const (
	CrnDir   = ".crn"
	JobsFile = "jobs.jsonl"
)

func GetCrnDir(repoRoot string) string {
	if repoRoot == "" {
		repoRoot, _ = os.Getwd()
	}
	return filepath.Join(repoRoot, CrnDir)
}

func GetJobsPath(repoRoot string) string {
	return filepath.Join(GetCrnDir(repoRoot), JobsFile)
}

func EnsureCrnDir(repoRoot string) error {
	return os.MkdirAll(GetCrnDir(repoRoot), 0755)
}

func IsInitialized(repoRoot string) bool {
	_, err := os.Stat(GetJobsPath(repoRoot))
	return err == nil
}

func RequireInit(repoRoot string) error {
	if !IsInitialized(repoRoot) {
		return fmt.Errorf("crn not initialized. Run 'crn init' first")
	}
	return nil
}

func AppendJob(job *types.Job, repoRoot string) error {
	if err := EnsureCrnDir(repoRoot); err != nil {
		return fmt.Errorf("failed to create crn directory: %w", err)
	}

	path := GetJobsPath(repoRoot)
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("failed to open jobs file: %w", err)
	}
	defer f.Close()

	data, err := json.Marshal(job)
	if err != nil {
		return fmt.Errorf("failed to marshal job: %w", err)
	}

	if _, err := f.Write(append(data, '\n')); err != nil {
		return fmt.Errorf("failed to write job: %w", err)
	}

	return nil
}

func ReadAllJobs(repoRoot string) ([]*types.Job, error) {
	path := GetJobsPath(repoRoot)

	if _, err := os.Stat(path); os.IsNotExist(err) {
		return []*types.Job{}, nil
	}

	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open jobs file: %w", err)
	}
	defer f.Close()

	var jobs []*types.Job
	scanner := bufio.NewScanner(f)
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		if line == "" {
			continue
		}

		var j types.Job
		if err := json.Unmarshal([]byte(line), &j); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: Failed to parse line %d: %s\n", lineNum, line)
			continue
		}
		jobs = append(jobs, &j)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading jobs file: %w", err)
	}

	return jobs, nil
}

func GetLatestState(repoRoot string) (map[string]*types.Job, error) {
	jobs, err := ReadAllJobs(repoRoot)
	if err != nil {
		return nil, err
	}

	state := make(map[string]*types.Job)
	for _, j := range jobs {
		state[j.Name] = j
	}

	return state, nil
}

func GetJobByName(name string, repoRoot string) (*types.Job, error) {
	state, err := GetLatestState(repoRoot)
	if err != nil {
		return nil, err
	}
	job, ok := state[name]
	if !ok {
		return nil, nil
	}
	if job.Status == types.StatusRemoved {
		return nil, nil
	}
	return job, nil
}

func GetActiveJobs(repoRoot string) ([]*types.Job, error) {
	state, err := GetLatestState(repoRoot)
	if err != nil {
		return nil, err
	}

	var active []*types.Job
	for _, j := range state {
		if j.Status == types.StatusActive {
			active = append(active, j)
		}
	}
	return active, nil
}
