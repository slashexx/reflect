```
██████╗ ███████╗███████╗██╗     ███████╗ ██████╗████████╗
██╔══██╗██╔════╝██╔════╝██║     ██╔════╝██╔════╝╚══██╔══╝
██████╔╝█████╗  █████╗  ██║     █████╗  ██║        ██║
██╔══██╗██╔══╝  ██╔══╝  ██║     ██╔══╝  ██║        ██║
██║  ██║███████╗██║     ███████╗███████╗╚██████╗   ██║
╚═╝  ╚═╝╚══════╝╚═╝     ╚══════╝╚══════╝ ╚═════╝   ╚═╝
```

**Record. Replay. Reflect.**

Automated integration testing framework for HTTP services. Record live traffic, generate test files, and replay them against any environment.

---

## How It Works

```
                  record                    generate                 replay
┌─────────┐      ┌───────────┐     ┌──────────────┐     ┌──────────────────┐
│  Client  │ ──▶  │  Reflect  │ ──▶ │  .test.rf    │ ──▶ │  Target Service  │
│ requests │      │   Proxy   │     │  test files  │     │  (fresh deploy)  │
└─────────┘      └───────────┘     └──────────────┘     └──────────────────┘
                       │                                         │
                 captures req/res                          asserts status,
                 to session.yaml                          headers, and body
```

1. **Record** — Start a reverse proxy that captures every HTTP request/response pair
2. **Generate** — Convert recorded sessions into `.test.rf` test files with assertions
3. **Replay** — Execute test files against a target service and verify responses match

## Install

**One-line install** (macOS, Linux, WSL — detects your OS and architecture automatically):

```bash
curl -fsSL https://raw.githubusercontent.com/slashexx/reflect/main/install.sh | bash
```

<details>
<summary>Other install methods</summary>

**Go install** (requires Go 1.25+):

```bash
go install github.com/slashexx/reflect/cmd/reflect@latest
```

**From source**:

```bash
git clone https://github.com/slashexx/reflect.git
cd reflect
go build -o reflect ./cmd/reflect
sudo mv reflect /usr/local/bin/
```

**Docker**:

```bash
docker run --rm ghcr.io/slashexx/reflect version
```

**Windows (PowerShell)**:

```powershell
irm https://raw.githubusercontent.com/slashexx/reflect/main/install.ps1 | iex
```

</details>

## Quick Start

### Record Traffic

```bash
# Start your service on :8080, then:
reflect record -t http://localhost:8080

# Proxy starts on :9090 — send requests through it
curl http://localhost:9090/api/users

# Press Ctrl+C to stop recording
```

### Generate Tests

```bash
reflect generate -i .reflect/sessions/<session-name> -o tests/
```

### Replay Tests

```bash
reflect replay -t tests/ --target http://localhost:8080
```

## CLI Reference

| Command | Description | Key Flags |
|---------|-------------|-----------|
| `reflect record` | Record HTTP traffic via reverse proxy | `-t` target URL, `-p` proxy port (9090), `-s` session name |
| `reflect generate` | Generate `.test.rf` files from recordings | `-i` input session dir, `-o` output dir (./tests), `--dedup` |
| `reflect replay` | Execute test files against a target | `-t` tests path, `--target` service URL, `--json` for CI |
| `reflect list` | List recorded sessions | `-d` directory |
| `reflect version` | Show version info | |

## Configuration

Create a `reflect.yaml` in your project root:

```yaml
target: http://localhost:8080
proxy_port: 9090
output_dir: .
```

## Test File Format (`.test.rf`)

Reflect generates a custom DSL for test definitions:

```rf
suite "API Tests" {
  target "http://localhost:8080"

  test "GET /api/users" {
    request {
      GET /api/users
      header Content-Type: application/json
    }

    expect {
      status 200
      header Content-Type: application/json
      body {
        [{"id": 1, "name": "Alice"}]
      }
    }
  }
}
```

## Sample App (End-to-End Demo)

The `sample-app/` directory contains a complete Todo REST API backed by PostgreSQL, demonstrating the full Reflect workflow.

```bash
cd sample-app
make demo
```

This runs the entire cycle automatically:
1. Starts the app + PostgreSQL (Docker)
2. Records traffic through the Reflect proxy
3. Generates `.test.rf` test files
4. Tears everything down
5. Spins up a fresh instance (new database)
6. Replays tests against the fresh instance
7. Cleans up

See [`sample-app/`](sample-app/) for details.

## CI/CD Integration

Use `--json` output for machine-readable results:

```bash
reflect replay -t tests/ --target http://localhost:8080 --json
```

Exit code is `1` if any test fails — compatible with all CI systems.

## License

MIT
