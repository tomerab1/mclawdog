# mclawdog

A log capture and streaming tool for macOS. Run any command, capture its stdout/stderr in real-time, and view logs through a web UI or CLI.

## Architecture

- **Go server** — chi HTTP router, BadgerDB for persistence, SSE for real-time streaming
- **React UI** — served from the Go server, session sidebar with per-session log viewing
- **CLI (`mclg`)** — Cobra-based CLI for starting sessions and managing the daemon
- **Daemon** — launchd integration for macOS background service

```
┌──────────┐     HTTP/SSE       ┌──────────────┐     stdio pipes      ┌─────────┐
│  Web UI  │ ◄────────────────► │  Go Server   │ ◄──────────────────► │ Process │
└──────────┘                    │  (BadgerDB)  │                      └─────────┘
                                └──────────────┘
┌──────────┐     HTTP/SSE            ▲
│  mclg    │ ◄───────────────────────┘
└──────────┘
```

## Quick Start

```bash
# Build everything (UI + server + CLI)
cd api && make build

# Install binaries to /usr/local/bin
make install

# Start the daemon
mclg daemon start

# Run a command and stream its logs
mclg run "npm run start"

# Open the web UI
open http://localhost:8000
```

## CLI Reference

### `mclg run <command...>`

Run a command and stream its logs to the terminal.

```bash
mclg run "npm run start"
mclg run "python app.py" --matcher boundary --pattern "^\d{4}-\d{2}-\d{2}"
```

| Flag        | Default  | Description                                                         |
| ----------- | -------- | ------------------------------------------------------------------- |
| `--matcher` | `simple` | Matcher type: `simple` (line-by-line) or `boundary` (regex-grouped) |
| `--pattern` |          | Regex pattern for the boundary matcher                              |

### `mclg daemon`

Manage the background server via launchd.

```bash
mclg daemon start    # Install plist and start via launchd
mclg daemon stop     # Unload from launchd
mclg daemon status   # Show PID and health status
```

### `mclg sessions`

List and inspect sessions.

```bash
mclg sessions        # List all sessions
mclg sessions <id>   # Show details for a specific session
```

## API Endpoints

All responses are wrapped in `{"status": "success"|"error", "data": ..., "err": ..., "msg": ...}`.

| Method   | Path                                | Description                                 |
| -------- | ----------------------------------- | ------------------------------------------- |
| `GET`    | `/api/v1/healtz`                    | Health check                                |
| `GET`    | `/api/v1/sessions`                  | List all sessions                           |
| `POST`   | `/api/v1/sessions`                  | Create a session                            |
| `GET`    | `/api/v1/sessions/{id}`             | Get session details                         |
| `POST`   | `/api/v1/sessions/{id}/kill`        | Kill a running session                      |
| `DELETE` | `/api/v1/sessions/{id}`             | Delete a session and its logs               |
| `GET`    | `/api/v1/sessions/{id}/logs`        | Get historical logs (`?search=`, `?limit=`) |
| `GET`    | `/api/v1/sessions/{id}/logs/stream` | SSE stream of real-time logs                |

### Create Session

```bash
curl -X POST http://localhost:8000/api/v1/sessions \
  -H "Content-Type: application/json" \
  -d '{
    "command": "npm run start",
    "dir": "/path/to/project",
    "matcher": { "type": "boundary", "pattern": "^\\d{4}-\\d{2}-\\d{2}" }
  }'
```

## Matchers

Matchers control how raw output lines are grouped into log entries.

- **`simple`** — Each line becomes a separate log entry. Default.
- **`boundary`** — Lines are accumulated until the next regex match, then emitted as a single multi-line entry. Useful for timestamp-prefixed logs or stack traces.

## Configuration

All data is stored under `~/.mclawdog/`:

| Path                     | Purpose                   |
| ------------------------ | ------------------------- |
| `~/.mclawdog/data/`      | BadgerDB storage          |
| `~/.mclawdog/logs/`      | Daemon stdout/stderr logs |
| `~/.mclawdog/ui/`        | Built React UI assets     |
| `~/.mclawdog/daemon.pid` | Server PID file           |

The server listens on `localhost:8000` by default.

The launchd plist is installed at `~/Library/LaunchAgents/com.mclawdog.daemon.plist`.

## Development

### Prerequisites

- Go 1.25+
- Node.js 18+
- macOS (launchd integration)

### Project Structure

```
api/
  cmd/server/       # Server entry point
  cmd/cli/          # CLI entry point (mclg)
  internal/
    config/         # Centralized configuration
    server/         # HTTP router, handlers, middlewares
    service/        # SessionService, LogBroker
    storage/        # BadgerDB implementation
    runner/         # Process execution (ExecRunner)
    matcher/        # Log line matchers (simple, boundary)
    daemon/         # launchd plist management, HTTP client
    models/         # Data models
    contracts/      # Request/response DTOs
    app/            # App container, response helpers
ui/
  src/
    components/     # SessionList, SessionInfo, LogViewer, SearchBar
    hooks/          # useLogs, useLogStream (SSE)
```

### Build Targets

```bash
cd api
make build_ui       # Build React UI → ~/.mclawdog/ui/
make build_server   # Compile server → bin/mclawdog-server
make build_cli      # Compile CLI → bin/mclg
make build          # All of the above
make install        # Copy binaries to /usr/local/bin
```

### Running in Dev Mode

```bash
# Terminal 1: Start the Go server
cd api && go run ./cmd/server

# Terminal 2: Start the Vite dev server (with API proxy)
cd ui && npm run dev
```

The Vite dev server proxies `/api` requests to `localhost:8000`.

<img
    width="120"
    height="120"
    alt="image"
    src="https://github.com/user-attachments/assets/37b712f9-2437-4203-a164-2efc2848b7d9"
  />
