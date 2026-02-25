# Contributing to Reflect

Thanks for your interest in contributing! This guide covers everything you need to get Reflect running locally.

## Prerequisites

| Tool | Version | Check |
|------|---------|-------|
| **Go** | 1.25+ | `go version` |
| **Git** | any | `git --version` |
| **Docker** + **Docker Compose** | Docker 24+, Compose v2 | `docker compose version` |
| **curl** | any (for sample-app demo) | `curl --version` |

## Quick Install (Users)

If you just want to use Reflect (not develop it), the one-liner handles everything:

```bash
curl -fsSL https://raw.githubusercontent.com/slashexx/reflect/main/install.sh | bash
```

Windows (PowerShell):

```powershell
irm https://raw.githubusercontent.com/slashexx/reflect/main/install.ps1 | iex
```

## Clone and Build (Contributors)

```bash
git clone https://github.com/slashexx/reflect.git
cd reflect
go mod download
go build -o reflect ./cmd/reflect
```

Verify the build:

```bash
./reflect version
./reflect --help
```

### Build with Version Info

```bash
go build \
  -ldflags="-X main.version=$(git describe --tags --always) -X main.commit=$(git rev-parse --short HEAD) -X main.date=$(date -u +%Y-%m-%dT%H:%M:%SZ)" \
  -o reflect ./cmd/reflect
```

### Install to PATH

```bash
go install ./cmd/reflect
```

This places the binary in `$GOPATH/bin` (or `$HOME/go/bin`).

## Project Structure

```
reflect/
├── cmd/reflect/              # CLI entrypoint
│   └── main.go
├── internal/
│   ├── cli/                  # Cobra command definitions
│   │   ├── root.go           # Root command, flags
│   │   ├── record.go         # reflect record
│   │   ├── generate.go       # reflect generate
│   │   ├── replay.go         # reflect replay
│   │   ├── list.go           # reflect list
│   │   ├── version.go        # reflect version
│   │   └── banner.go         # Animated ASCII banner
│   ├── capture/              # Recording engine
│   │   ├── proxy.go          # HTTP reverse proxy with recording transport
│   │   └── session.go        # Session lifecycle + disk persistence
│   ├── generate/             # Test file generation
│   │   ├── generator.go      # Session → .test.rf conversion
│   │   └── dedup.go          # Request deduplication
│   ├── replay/               # Test execution
│   │   ├── engine.go         # Runs test suites against a target
│   │   ├── asserter.go       # Status, header, body assertions
│   │   └── reporter.go       # JSON/text result formatting
│   ├── parser/               # .test.rf file parser
│   │   └── parser.go         # State-machine parser for .rf syntax
│   ├── config/               # Config loading
│   │   └── config.go         # reflect.yaml reader
│   ├── ui/                   # Terminal UI (BubbleTea)
│   │   ├── recorder.go       # Recording progress TUI
│   │   ├── replayer.go       # Replay results TUI
│   │   └── styles.go         # Colors, gradients, badges
│   └── testutil/             # Test helpers
│       └── server.go         # In-memory HTTP server for tests
├── pkg/models/               # Shared data models
│   ├── recording.go          # Session, Interaction, HTTPRequest, HTTPResponse
│   ├── testcase.go           # TestSuite, TestCase, Expectation
│   └── results.go            # TestResult, ReplayReport
├── sample-app/               # End-to-end demo (Todo API + PostgreSQL)
├── integration_test.go       # Full pipeline test
├── reflect.yaml.example      # Config template
├── Dockerfile                # Container image for reflect
└── go.mod
```

## Running Tests

### Unit / Integration Tests

```bash
go test ./...
```

The integration test (`integration_test.go`) exercises the full record → generate → replay pipeline using an in-memory HTTP server — no external dependencies required.

### Run a Specific Test

```bash
go test -run TestFullPipeline -v
```

## Running the Sample App Demo

The `sample-app/` directory has a complete Todo REST API with PostgreSQL that demonstrates Reflect end-to-end.

### Prerequisites

- Docker and Docker Compose running
- `reflect` binary on your PATH (or set `REFLECT` env var)

### Full Demo (One Command)

```bash
cd sample-app
make demo
```

This runs: start app → record traffic → generate tests → teardown → fresh start → replay tests → teardown.

### Step by Step

```bash
cd sample-app

# 1. Start the Todo API + PostgreSQL
make up

# 2. Record traffic through Reflect proxy
make record

# 3. Generate .test.rf files
make generate

# 4. Tear down, start fresh, replay
make down
make up-fresh
make replay

# 5. Clean up
make down
make clean
```

### Using a Custom Reflect Binary

If `reflect` isn't on your PATH:

```bash
make demo REFLECT=../reflect
```

## Development Workflow

### Make a Change

1. Create a feature branch:
   ```bash
   git checkout -b feat/my-feature
   ```

2. Make your changes.

3. Run tests:
   ```bash
   go test ./...
   go vet ./...
   ```

4. Build and verify:
   ```bash
   go build -o reflect ./cmd/reflect
   ./reflect --help
   ```

5. Commit using [conventional commits](https://www.conventionalcommits.org/):
   ```bash
   git commit -m "feat: add support for header regex assertions"
   ```

### Key Conventions

- **Go version**: 1.25+ (uses stdlib `net/http` mux)
- **No frameworks**: stdlib `net/http` for proxy/server, Cobra for CLI, BubbleTea for TUI
- **Dependencies point inward**: `pkg/models` has zero external deps, `internal/` packages depend on `pkg/models`
- **Conventional commits**: `feat:`, `fix:`, `refactor:`, `docs:`, `test:`, `chore:`
- **Every commit compiles and passes tests**

### Adding a New CLI Command

1. Create `internal/cli/mycommand.go`
2. Define the `cobra.Command` with flags
3. Register it in `internal/cli/root.go` via `rootCmd.AddCommand()`
4. Add supporting logic in the appropriate `internal/` package

### Session Data Flow

```
Record:   Client → Proxy (captures) → Session → .reflect/sessions/<name>/session.yaml
Generate: session.yaml → Generator (group, dedup, convert) → .test.rf files
Replay:   .test.rf → Parser → Engine (HTTP + assert) → TestResult → TUI/JSON
```

## Docker

Build the Reflect container image:

```bash
docker build -t reflect .
```

Run:

```bash
docker run --rm reflect version
```

## Troubleshooting

**`go mod download` fails**
Make sure you're running Go 1.25+. Check with `go version`.

**Port 9090 already in use**
The proxy defaults to port 9090. Either stop the conflicting process or use `-p <port>` when recording.

**Sample app `make demo` fails on record step**
Ensure Docker is running and the `reflect` binary is on your PATH. You can point to a local build with `make demo REFLECT=../reflect`.

**Tests fail with "connection refused"**
The integration test uses ports 18080/18081/19090. Make sure nothing else is bound to those ports.
