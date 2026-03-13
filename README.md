# sitemon

> [English](README.md) | [Русский](README_RU.md)

A fast, zero-dependency CLI tool for monitoring website availability and response times.

## Features

- **Concurrent checks** — all targets are probed in parallel with goroutines
- **Continuous watch loop** — runs on a configurable interval, reloads config on each tick
- **Historical statistics** — uptime percentage and average response time per target
- **Slack alerts** — sends a notification when a target goes DOWN
- **Config via Viper** — YAML config file, environment variable overrides
- **Scripting-friendly** — `check` exits with code 1 if any target is down
- **Cross-platform** — single static binary, no CGO

## Installation

### From GitHub Releases

Download the binary for your OS from the [Releases](../../releases) page and add it to your `$PATH`.

### From source

```bash
go install github.com/cassiel99/sitemon@latest
```

## Quick start

```bash
# One-off check
sitemon check https://example.com

# Add targets to config
sitemon add https://example.com --name "My site"
sitemon add https://api.example.com/health --status 200 --name "API"

# List configured targets
sitemon list

# Start continuous monitoring (Ctrl+C to stop)
sitemon watch

# Show uptime report
sitemon report

# Remove a target
sitemon remove https://example.com
```

## Configuration

Copy the example config and edit it:

```bash
mkdir -p ~/.sitemon
cp config.example.yaml ~/.sitemon/config.yaml
```

Config is located at `~/.sitemon/config.yaml` by default. Override with `--config <path>`.

```yaml
interval: 30s      # check interval for 'watch'
timeout: 10s       # per-request timeout

targets:
  - url: https://example.com
    name: Example
    expected_status: 200   # 200 is the default

notifications:
  slack_webhook: ""        # paste Slack Incoming Webhook URL here

storage:
  path: ~/.sitemon/history.json
```

### Environment variables

All config keys can be overridden with environment variables prefixed by `SITEMON_` (Viper convention):

```bash
SITEMON_INTERVAL=60s sitemon watch
```

## Commands

| Command | Description |
|---|---|
| `check <url> [url...]` | Check one or more URLs immediately |
| `watch` | Continuously monitor all configured targets |
| `add <url>` | Add a URL to the config |
| `remove <url>` | Remove a URL from the config |
| `list` | Show all configured targets |
| `report` | Show uptime and response time statistics |

## Publishing a new release

Tag a commit and push — GitHub Actions builds binaries for Linux, macOS, and Windows automatically:

```bash
git tag v1.0.0
git push origin v1.0.0
```

## Tech stack

- [Cobra](https://github.com/spf13/cobra) — CLI framework
- [Viper](https://github.com/spf13/viper) — config management
- [color](https://github.com/fatih/color) — terminal colours
- [tablewriter](https://github.com/olekukonko/tablewriter) — table rendering
