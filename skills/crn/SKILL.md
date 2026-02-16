---
name: crn
description: "Local job scheduler for AI agents. Schedule recurring tasks, check what's running, manage job lifecycle."
allowed-tools: "Read,Bash(crn:*)"
version: "0.1.0"
author: "Tyrone Avnit"
license: "MIT"
---

# crn - Local Job Scheduler for AI Agents

Schedule recurring tasks on macOS via `launchd`. One command to add a job, JSON back, full lifecycle management.

## Overview

**crn** wraps macOS `launchd` behind a clean CLI. Add jobs with human-friendly schedules, get JSON output, check logs, manage lifecycle. The job ledger is JSONL — git-tracked, append-only, searchable.

**Core Capabilities**:
- Add scheduled jobs with human-readable schedules
- JSON output by default (for agents), `--human` for tables
- Full lifecycle: add, disable, enable, remove
- Logs accessible via CLI
- Transactional: JSONL + plist + launchd with rollback on failure

## Prerequisites

**Required**:
- **crn CLI**: Version 0.1.0 or later installed and in PATH
- **Initialization**: `crn init` must be run once in the working directory

**Verify Installation**:
```bash
crn --version  # Should return 0.1.0 or later
```

**First-Time Setup**:
```bash
crn init  # Creates .crn/ directory with empty job ledger
```

## Instructions

### Adding Jobs

```bash
crn add \
  --name <unique-name> \
  --command "<shell command>" \
  --schedule "<schedule>" \
  --description "What this job does" \
  --tags "tag1,tag2"
```

**Schedule formats:**

| Format | Meaning |
|--------|---------|
| `30s` | Every 30 seconds |
| `5m` | Every 5 minutes |
| `1h` | Every hour |
| `7:00` | Daily at 7:00 AM |
| `14:30` | Daily at 2:30 PM |
| `mon-fri 9:00` | Weekdays at 9 AM |
| `sat 10:00` | Saturdays at 10 AM |

Day names: `sun`, `mon`, `tue`, `wed`, `thu`, `fri`, `sat`.
Ranges (`mon-fri`), single days (`sat`), and comma-separated (`mon,wed,fri`) work.

**Example — morning briefing:**
```bash
crn add \
  --name morning-briefing \
  --command "tinyclaw send '@gizmo Morning briefing: Read the daily log and send a summary'" \
  --schedule "7:00" \
  --description "Daily morning summary via Telegram"
```

**Example — health check:**
```bash
crn add \
  --name agent-health \
  --command "curl -sf http://localhost:3000/health || echo UNHEALTHY" \
  --schedule "5m" \
  --tags "monitoring"
```

### Checking Jobs

```bash
# List all active jobs
crn ls

# Full details for a job
crn status <name>

# View recent output
crn logs <name>

# View last 100 lines
crn logs <name> -n 100
```

### Managing Jobs

```bash
# Run immediately (bypass schedule)
crn run <name>

# Pause (unload from launchd, keep definition)
crn disable <name>

# Resume
crn enable <name>

# Remove completely (unload + delete plist + mark removed)
crn rm <name>
```

### Naming Convention

Job names should be descriptive and kebab-case:
- `morning-briefing` — not `job1`
- `agent-health` — not `health`
- `weekly-report` — not `report`

Names must be unique. `crn add` rejects duplicates.

## Command Reference

| Command | Purpose | Example |
|---------|---------|---------|
| `crn init` | Initialize crn | `crn init` |
| `crn add` | Add a scheduled job | `crn add --name ping --command "echo alive" --schedule "5m"` |
| `crn ls` | List active jobs | `crn ls` |
| `crn status <name>` | Job details + launchd status | `crn status morning-briefing` |
| `crn logs <name>` | View job output | `crn logs morning-briefing` |
| `crn run <name>` | Execute immediately | `crn run morning-briefing` |
| `crn disable <name>` | Pause a job | `crn disable morning-briefing` |
| `crn enable <name>` | Resume a job | `crn enable morning-briefing` |
| `crn rm <name>` | Remove a job | `crn rm morning-briefing` |

## Storage

```
.crn/
├── jobs.jsonl        # Append-only ledger (git-track this)
└── index.sqlite      # Derived index (gitignore this)
```

Jobs also create:
- `~/Library/LaunchAgents/com.crn.<name>.plist` — launchd plist
- `/tmp/crn-<name>.log` — stdout/stderr output

## Error Handling

| Error | Cause | Solution |
|-------|-------|----------|
| "crn not initialized" | `crn init` not run | Run `crn init` |
| "job already exists" | Duplicate name | Use `crn rm` first or pick a different name |
| "job not found" | Name doesn't exist | Check with `crn ls --all` |
| "launchctl bootstrap failed" | launchd rejected the plist | Check the command is valid |

## How It Works

Every `crn add` does three things atomically:
1. Appends to `.crn/jobs.jsonl` (source of truth)
2. Generates XML plist at `~/Library/LaunchAgents/`
3. Bootstraps into launchd

If any step fails, previous steps are rolled back. The JSONL is append-only — updates append new entries with updated state. A SQLite index auto-rebuilds when stale.

## Philosophy

Agents need autonomy over their own schedules. Morning briefings, health checks, periodic syncs — these shouldn't require a human to edit XML files. `crn` gives agents a single command to schedule anything, and a single command to see what's scheduled.

**If an agent can run a shell command, it can schedule it.**
