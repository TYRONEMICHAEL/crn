# crn

Local job scheduler for AI agents. Wraps macOS `launchd` behind a clean CLI.

```bash
crn add --name morning --command "echo good morning" --schedule "7:00"
crn add --name health  --command "curl -s localhost:3000/health" --schedule "5m"
crn add --name standup --command "make report" --schedule "mon-fri 9:00"
```

## Why

Agents need scheduled tasks — morning briefings, health checks, periodic syncs, data pulls. On macOS, that means `launchd`. But `launchd` means XML plists, manual `launchctl` commands, and zero discoverability.

`crn` makes it one command. Human-friendly schedules, JSON output for agents, full lifecycle management. The job ledger is JSONL — git-tracked, append-only, searchable.

No accounts. No SaaS. No daemons. Just a binary and your local scheduler.

## Install

```bash
git clone https://github.com/TYRONEMICHAEL/crn.git
cd crn
make install  # Builds and copies to ~/.local/bin/
```

Requires Go 1.22+.

## Quick start

```bash
# Initialize in any directory (creates .crn/)
crn init

# Add a job
crn add --name ping --command "echo alive" --schedule "5m"

# See what's running
crn ls

# Check a job
crn status ping

# Run it now
crn run ping

# View output
crn logs ping

# Pause it
crn disable ping

# Resume it
crn enable ping

# Remove it
crn rm ping
```

## Schedule formats

| Format | Meaning | launchd mapping |
|--------|---------|-----------------|
| `30s` | Every 30 seconds | `StartInterval` |
| `5m` | Every 5 minutes | `StartInterval` |
| `1h` | Every hour | `StartInterval` |
| `7:00` | Daily at 7:00 AM | `StartCalendarInterval` |
| `14:30` | Daily at 2:30 PM | `StartCalendarInterval` |
| `mon-fri 9:00` | Weekdays at 9 AM | Multiple `StartCalendarInterval` |
| `sat 10:00` | Saturdays at 10 AM | `StartCalendarInterval` |

Day names: `sun`, `mon`, `tue`, `wed`, `thu`, `fri`, `sat` (or full names).

Ranges (`mon-fri`), single days (`sat`), and comma-separated (`mon,wed,fri`) all work.

## Output

JSON by default — built for agents to parse:

```bash
$ crn ls
[{"id":"JOB-a1b2","name":"morning","schedule":"7:00","enabled":true,"loaded":true,"status":"active"}]

$ crn status morning
{"id":"JOB-a1b2","name":"morning","command":"echo good morning","schedule":"7:00","enabled":true,"loaded":true,"running":false,"last_exit_code":"0"}
```

Add `--human` for readable output:

```bash
$ crn ls --human
NAME     SCHEDULE  ENABLED  LOADED  STATUS
morning  7:00      yes      yes     active
health   5m        yes      yes     active
```

## Commands

| Command | Purpose |
|---------|---------|
| `crn init` | Create `.crn/` directory with empty job ledger |
| `crn add` | Add a scheduled job (writes JSONL + plist + loads into launchd) |
| `crn ls` | List all active jobs with launchd status |
| `crn status <name>` | Full details — schedule, PID, last exit code |
| `crn logs <name>` | Tail stdout/stderr from job runs |
| `crn run <name>` | Execute immediately (bypass schedule) |
| `crn disable <name>` | Unload from launchd (keeps job definition) |
| `crn enable <name>` | Reload into launchd |
| `crn rm <name>` | Full removal — unload, delete plist, mark removed |

## How it works

Every `crn add` does three things atomically:

1. **Appends to `.crn/jobs.jsonl`** — the source of truth, git-tracked
2. **Generates a plist** at `~/Library/LaunchAgents/com.crn.<name>.plist`
3. **Bootstraps into launchd** via `launchctl bootstrap`

If any step fails, previous steps are rolled back.

The JSONL is append-only. Updates (disable, enable, remove) append new entries with updated state. A SQLite index (`.crn/index.sqlite`, gitignored) provides fast lookups and auto-rebuilds when stale.

## Storage

```
.crn/
├── jobs.jsonl        # Append-only ledger (git-track this)
└── index.sqlite      # Derived index (gitignore this)
```

Add to `.gitignore`:
```
.crn/index.sqlite
```

## For agents

`crn` is designed to be called by AI agents (Claude Code, GPT, Codex, etc.):

- **JSON output by default** — no parsing human-readable tables
- **Idempotent by name** — `crn add` rejects duplicates, agents can check with `crn ls`
- **Full lifecycle** — add, check, disable, enable, remove without touching plists or launchctl
- **Logs accessible** — `crn logs <name>` returns structured output
- **Discoverable** — `crn ls` shows everything that's scheduled

Agents can schedule their own recurring tasks:

```bash
# Morning briefing via TinyClaw
crn add --name morning-briefing \
  --command "tinyclaw send '@gizmo Morning briefing: Read the daily log and send Ty a summary'" \
  --schedule "7:00" \
  --description "Daily morning summary via Telegram"

# Health check every 5 minutes
crn add --name agent-health \
  --command "curl -sf http://localhost:3000/health || echo UNHEALTHY" \
  --schedule "5m" \
  --tags "monitoring"
```

## Architecture

Built in Go, following the same patterns as [Keel](https://github.com/TYRONEMICHAEL/keel):

```
internal/
├── types/      # Job struct, constructors
├── id/         # JOB-xxxx generation (DJB2 hash)
├── store/      # JSONL append/read
├── index/      # SQLite + FTS5 + auto-rebuild
├── schedule/   # Human-friendly → launchd schedule parsing
├── plist/      # XML plist generation + file management
├── launchctl/  # bootstrap/bootout/print wrappers
└── runner/     # Transactional operations with rollback
```

## License

MIT
