# esq

Generic CLI for querying ELK-compatible stacks:

- OpenSearch
- Elasticsearch
- compatible `_search` / `_count` / `_mapping` / `_field_caps` / `_cat` APIs

`esq` is a generic CLI intended to be reusable across different teams, clusters, and workflows.

## Current status

Working Go CLI scaffold with live OpenSearch support for the shared API surface.

Implemented commands:

- `doctor`
- `profile list|show|path|test`
- `search`
- `sample`
- `count`
- `raw`
- `indices list`
- `fields list`
- `mappings get`
- `target list|show`
- `schema`
- `version`

## Documentation

- [`docs/README.md`](./docs/README.md)
- [`docs/getting-started.md`](./docs/getting-started.md)
- [`docs/configuration.md`](./docs/configuration.md)
- [`docs/usage.md`](./docs/usage.md)
- [`docs/config.example.yaml`](./docs/config.example.yaml)
- [`docs/releasing.md`](./docs/releasing.md)

## Install

### Homebrew

```bash
brew install ngutman/tap/esq
```

### Build locally

```bash
cd ~/projects/esq
make build
./bin/esq --help
```

### Install with Go

```bash
go install github.com/ngutman/esq/cmd/esq@latest
esq --help
```

## Output modes

- default: human-readable terminal output
- `--json`: structured JSON
- `--plain`: stable parseable text
- `--results-only`: unwrap primary JSON result when possible
- `--select a,b,c`: project selected JSON fields

## Config

The default config path is platform-specific:

- macOS: `~/Library/Application Support/esq/config.yaml`
- Linux: `${XDG_CONFIG_HOME:-~/.config}/esq/config.yaml`
- Windows: `%AppData%\\esq\\config.yaml`

Override with:

```bash
export ESQ_CONFIG=/path/to/config.yaml
```

Example config: `docs/config.example.yaml`

## Auth

Currently supported:

- basic auth
- bearer token
- API key
- custom header auth

Resolution order today is mostly:

1. profile config
2. referenced env vars from profile config
3. direct env vars:
   - `ESQ_ENDPOINT`
   - `ESQ_USERNAME`
   - `ESQ_PASSWORD`
   - `ESQ_TOKEN`
   - `ESQ_API_KEY`
4. compatibility env fallbacks:
   - `OPENSEARCH_ENDPOINT`
   - `OPENSEARCH_USERNAME`
   - `OPENSEARCH_PASSWORD`
   - `ELASTICSEARCH_ENDPOINT`
   - `ELASTICSEARCH_USERNAME`
   - `ELASTICSEARCH_PASSWORD`

## Quick examples

### 1. Direct env usage

```bash
export ESQ_ENDPOINT=https://your-opensearch.example.com
export ESQ_USERNAME=admin
export ESQ_PASSWORD=...

./bin/esq doctor
./bin/esq sample --index 'logs-*' --last 1h --size 3
./bin/esq count --index 'logs-*' --last 24h 'level:ERROR'
./bin/esq raw GET /_cluster/health
```

### 2. Profile usage

```bash
./bin/esq profile path
./bin/esq profile list
./bin/esq profile test prod
./bin/esq sample --profile prod --target app-logs --last 1h
```

### 3. Discovery

```bash
./bin/esq indices list --index 'logs-*'
./bin/esq fields list --index 'logs-*'
./bin/esq mappings get --index 'logs-*' --json
```

### 4. Agent-friendly schema

```bash
./bin/esq schema
./bin/esq schema search
```

## Compatibility model

`esq` is designed to support both OpenSearch and Elasticsearch on the shared REST surface.

Good v1 targets:

- `_search`
- `_count`
- `_mapping`
- `_field_caps`
- `_cat/indices`
- root info / cluster health

Engine-specific features like OpenSearch PPL, Elasticsearch SQL, or AWS SigV4 should be layered in later.

