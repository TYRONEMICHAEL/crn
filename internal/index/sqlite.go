package index

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/tyroneavnit/crn/internal/store"
	"github.com/tyroneavnit/crn/internal/types"

	_ "github.com/ncruces/go-sqlite3/driver"
	_ "github.com/ncruces/go-sqlite3/embed"
)

const IndexFile = "index.sqlite"

type DB struct {
	*sql.DB
	repoRoot string
}

func GetIndexPath(repoRoot string) string {
	return filepath.Join(store.GetCrnDir(repoRoot), IndexFile)
}

func Open(repoRoot string) (*DB, error) {
	if repoRoot == "" {
		var err error
		repoRoot, err = os.Getwd()
		if err != nil {
			return nil, err
		}
	}

	if err := store.EnsureCrnDir(repoRoot); err != nil {
		return nil, err
	}

	indexPath := GetIndexPath(repoRoot)
	db, err := sql.Open("sqlite3", indexPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	idx := &DB{DB: db, repoRoot: repoRoot}

	if err := idx.createSchema(); err != nil {
		db.Close()
		return nil, err
	}

	if idx.needsRebuild() {
		if err := idx.rebuild(); err != nil {
			db.Close()
			return nil, err
		}
	}

	return idx, nil
}

func (db *DB) createSchema() error {
	schema := []string{
		`CREATE TABLE IF NOT EXISTS jobs (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL UNIQUE,
			command TEXT NOT NULL,
			schedule TEXT NOT NULL,
			enabled INTEGER NOT NULL DEFAULT 1,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL,
			description TEXT,
			status TEXT NOT NULL,
			raw_json TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS job_tags (
			job_name TEXT NOT NULL,
			tag TEXT NOT NULL,
			PRIMARY KEY (job_name, tag)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_tags_tag ON job_tags(tag)`,
		`CREATE VIRTUAL TABLE IF NOT EXISTS jobs_fts USING fts5(
			name,
			command,
			description,
			schedule
		)`,
		`CREATE TABLE IF NOT EXISTS metadata (
			key TEXT PRIMARY KEY,
			value TEXT NOT NULL
		)`,
	}

	for _, stmt := range schema {
		if _, err := db.Exec(stmt); err != nil {
			return fmt.Errorf("failed to execute schema: %w", err)
		}
	}

	return nil
}

func (db *DB) insertJob(j *types.Job) error {
	rawJSON, err := json.Marshal(j)
	if err != nil {
		return err
	}

	// Delete existing FTS entry if any
	db.Exec("DELETE FROM jobs_fts WHERE name = ?", j.Name)

	enabled := 0
	if j.Enabled {
		enabled = 1
	}

	var description interface{}
	if j.Description != "" {
		description = j.Description
	}

	_, err = db.Exec(`
		INSERT OR REPLACE INTO jobs (
			id, name, command, schedule, enabled, created_at,
			updated_at, description, status, raw_json
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		j.ID, j.Name, j.Command, j.Schedule, enabled, j.CreatedAt,
		j.UpdatedAt, description, j.Status, string(rawJSON),
	)
	if err != nil {
		return err
	}

	// Insert FTS entry
	_, err = db.Exec(`INSERT INTO jobs_fts(name, command, description, schedule) VALUES (?, ?, ?, ?)`,
		j.Name, j.Command, j.Description, j.Schedule)
	if err != nil {
		return err
	}

	// Delete and re-insert tags
	db.Exec("DELETE FROM job_tags WHERE job_name = ?", j.Name)
	for _, tag := range j.Tags {
		_, err = db.Exec(`INSERT OR IGNORE INTO job_tags (job_name, tag) VALUES (?, ?)`,
			j.Name, tag)
		if err != nil {
			return err
		}
	}

	return nil
}

func (db *DB) needsRebuild() bool {
	jobsPath := store.GetJobsPath(db.repoRoot)

	info, err := os.Stat(jobsPath)
	if os.IsNotExist(err) {
		return false
	}

	var storedMtime string
	err = db.QueryRow("SELECT value FROM metadata WHERE key = ?", "jsonl_mtime").Scan(&storedMtime)
	if err != nil {
		return true
	}

	currentMtime := fmt.Sprintf("%d", info.ModTime().UnixNano())
	return currentMtime != storedMtime
}

func (db *DB) rebuild() error {
	tables := []string{"job_tags", "jobs", "jobs_fts"}
	for _, table := range tables {
		if _, err := db.Exec("DELETE FROM " + table); err != nil {
			return err
		}
	}

	state, err := store.GetLatestState(db.repoRoot)
	if err != nil {
		return err
	}

	for _, j := range state {
		if err := db.insertJob(j); err != nil {
			return err
		}
	}

	return db.updateMtime()
}

func (db *DB) updateMtime() error {
	jobsPath := store.GetJobsPath(db.repoRoot)
	if info, err := os.Stat(jobsPath); err == nil {
		mtime := fmt.Sprintf("%d", info.ModTime().UnixNano())
		_, err = db.Exec("INSERT OR REPLACE INTO metadata (key, value) VALUES (?, ?)",
			"jsonl_mtime", mtime)
		return err
	}
	return nil
}

func (db *DB) IndexJob(j *types.Job) error {
	if err := db.insertJob(j); err != nil {
		return err
	}
	return db.updateMtime()
}
