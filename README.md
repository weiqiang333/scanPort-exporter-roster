# scanroster

Keep the [scanPort-exporter](https://github.com/weiqiang333/scanPort-exporter) node list in sync, automatically.

`scanroster` extracts scan targets (IP, hostname, ports) from Confluence wiki pages, HTTP documents, local Markdown/CSV files or JSON APIs, then updates the `scan_address_port` section of the exporter's `config.yml`. Column names and JSON field paths are fully configurable, so your documents do not need to follow a fixed schema.

[中文文档](README-cn.md)

## Table of Contents

- [scanroster](#scanroster)
- [Table of Contents](#table-of-contents)
- [Features](#features)
- [How It Works](#how-it-works)
- [Quick Start](#quick-start)
- [Configuration](#configuration)
- [CLI Reference](#cli-reference)
- [Documentation](#documentation)
- [Building](#building)
- [CI & Releases](#ci--releases)

## Features

- Four source types: `confluence` , `http` (HTML/Markdown/CSV pages), `file` (local `.md` / `.csv` / `.html`), `api` (any JSON endpoint)
- Configurable field matching: table sources map column names (with aliases, case-insensitive), API sources map JSON field paths (`data.items`, `meta.name`, array indexes)
- Row-level rules (table sources): `row_filter` keeps rows by keyword (OR semantics), `hostname` trims long hostnames to the first/last whitespace-separated word
- Two write strategies: `merge` (update/append by `node_ip`, optional `prune`) and `replace` (source of truth rebuild)
- Preserves unrelated config keys and comments; atomic write via temp-file + rename
- Optional hot reload: calls the exporter's `GET /reload` only when something changed
- `--dry-run` previews the resulting config without touching the file
- Single static binary named `scanroster`, cross-compiles for linux/windows/darwin

## How It Works

```
sources (confluence / http / file / api)
        | Fetch() -> normalized nodes {node_ip, hostname, ports}
        v
merge (strategy: merge | replace, prune)
        | edits the YAML node tree, keeps comments and other keys
        v
config.yml (atomic write) -> optional GET /reload
```

Run it once per sync (`scanroster sync`); schedule it with cron or Task Scheduler as often as you like.

## Quick Start

```sh
# build (Go 1.23+)
go build -o scanroster .

# try the bundled example
cd examples
../scanroster sync -roster scanroster.yml -dry-run   # preview
../scanroster sync -roster scanroster.yml            # write config.yml
```

The example reads `nodes.csv` and merges three nodes into `config.yml`, keeping `timeout_ms`, `process` and all comments untouched.

## Configuration

`scanroster.yml` (see [examples/scanroster.yml](examples/scanroster.yml) for all source types):

```yaml
target:
  config_file: config.yml
  reload_url: http://127.0.0.1:9106/reload   # optional

strategy: merge        # merge | replace
prune: false           # merge only: remove nodes absent from sources
defaults:
  ports: "80,443"      # fallback when a row has no ports

sources:
  - name: wiki-nodes
    type: confluence
    url: https://wiki.example.com
    space: OPS
    title: "Node List"
    token_env: CONFLUENCE_TOKEN
    columns:
      node_ip: ["IP Address", "IP"]   # aliases, case-insensitive
      hostname: "Hostname"
      ports: "Ports"
```

Full reference: [docs/configuration.md](docs/configuration.md) (Chinese).

## CLI Reference

| Command / Flag | Description |
| --- | --- |
| `sync` | Fetch nodes from all sources and update the target config |
| `-roster <path>` | Roster config path (default `scanroster.yml`) |
| `-config <path>` | Override `target.config_file` |
| `-strategy merge\|replace` | Override `strategy` |
| `-prune` | Remove nodes absent from sources (merge strategy) |
| `-dry-run` | Print the resulting config without writing |
| `-reload-url <url>` | Override `target.reload_url` |
| `version` | Print version |
| `help` | Show usage |

Exit codes: `0` success, `1` sync/reload failure, `2` usage error.

## Documentation

All detailed docs live in [docs/](docs/) (Chinese, each with a table of contents):

| Doc | Content |
| --- | --- |
| [Getting Started](docs/getting-started.md) | Install, first sync, scheduling |
| [Configuration](docs/configuration.md) | Full `scanroster.yml` reference |
| [Sources](docs/sources.md) | Per-source setup and extraction rules |
| [Architecture](docs/architecture.md) | Layers, merge semantics, test seams |
| [Development](docs/development.md) | Build, test, TDD workflow |
| [CI & Releases](docs/ci.md) | GitHub Actions, Dependabot, templates |
| [FAQ](docs/faq.md) | Common questions |

## Building

```sh
make build                 # ./scanroster
make test                  # go test ./...
make vet                   # go vet ./...
make dist VERSION=v0.1.0   # cross-compile into dist/
```

Without make: `go build -ldflags "-X scanroster/internal/cli.Version=v0.1.0" -o scanroster .`

If the default Go proxy is unreachable, use `GOPROXY=https://goproxy.cn,direct`.

## CI & Releases

- CI runs vet, tests (plus race detector on Linux) and a build on ubuntu + windows for every push/PR
- Pushing a `v*` tag runs tests, cross-compiles all five platform binaries and publishes a GitHub Release with SHA256SUMS
- Dependabot keeps Go modules and Actions up to date weekly
- Pushes to the main branch deploy this documentation as a GitHub Pages site via Jekyll (`static.yml`)

Details: [docs/ci.md](docs/ci.md).