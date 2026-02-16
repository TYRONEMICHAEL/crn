package types

import (
	"encoding/json"
	"fmt"
	"time"
)

type JobStatus string

const (
	StatusActive  JobStatus = "active"
	StatusRemoved JobStatus = "removed"
)

type Job struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Command     string    `json:"command"`
	Schedule    string    `json:"schedule"`
	Enabled     bool      `json:"enabled"`
	CreatedAt   string    `json:"created_at"`
	UpdatedAt   string    `json:"updated_at"`
	Tags        []string  `json:"tags,omitempty"`
	Description string    `json:"description,omitempty"`
	Status      JobStatus `json:"status"`
}

type JobInput struct {
	Name        string   `json:"name"`
	Command     string   `json:"command"`
	Schedule    string   `json:"schedule"`
	Tags        []string `json:"tags,omitempty"`
	Description string   `json:"description,omitempty"`
}

func ParseJob(data []byte) (*Job, error) {
	var j Job
	if err := json.Unmarshal(data, &j); err != nil {
		return nil, fmt.Errorf("failed to parse job: %w", err)
	}
	return &j, nil
}

func (j *Job) ToJSON() ([]byte, error) {
	return json.Marshal(j)
}

func NewJob(id string, input JobInput) *Job {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	return &Job{
		ID:          id,
		Name:        input.Name,
		Command:     input.Command,
		Schedule:    input.Schedule,
		Enabled:     true,
		CreatedAt:   now,
		UpdatedAt:   now,
		Tags:        input.Tags,
		Description: input.Description,
		Status:      StatusActive,
	}
}
