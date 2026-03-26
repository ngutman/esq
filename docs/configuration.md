# Configuration

The default config path is platform-specific:

- macOS: `~/Library/Application Support/esq/config.yaml`
- Linux: `${XDG_CONFIG_HOME:-~/.config}/esq/config.yaml`
- Windows: `%AppData%\\esq\\config.yaml`

Override with:

```bash
export ESQ_CONFIG=/path/to/config.yaml
```

## Example

See [`config.example.yaml`](./config.example.yaml).

A profile can define:

- cluster endpoint
- auth strategy
- default index patterns
- default field choices
- named targets / presets

Example:

```yaml
default_profile: prod
profiles:
  prod:
    engine: auto
    endpoint: search.example.com
    auth:
      type: basic
      username_env: ESQ_USERNAME
      password_env: ESQ_PASSWORD
    defaults:
      index_patterns:
        - logs-*
      time_field: "@timestamp"
      message_fields: ["message", "fields.message", "msg"]
      level_fields: ["level", "levelname", "severity"]
      columns: ["@timestamp", "levelname", "message"]
    targets:
      app-logs:
        index_patterns: ["app-logs-*"]
        columns: ["@timestamp", "levelname", "message"]
```

## Auth

Currently supported auth types:

- `basic`
- `bearer`
- `api_key`
- `header`

## Resolution order

### Endpoint

1. `--endpoint`
2. `ESQ_ENDPOINT`
3. `OPENSEARCH_ENDPOINT`
4. `ELASTICSEARCH_ENDPOINT`
5. profile `endpoint`

### Auth values

Profile values can be provided inline or via `*_env` keys.

When not provided in the profile, `esq` falls back to environment variables such as:

- `ESQ_USERNAME` / `ESQ_PASSWORD`
- `OPENSEARCH_USERNAME` / `OPENSEARCH_PASSWORD`
- `ELASTICSEARCH_USERNAME` / `ELASTICSEARCH_PASSWORD`
- `ESQ_TOKEN`
- `ESQ_API_KEY`

## Targets

Targets are named presets inside a profile.

They are useful for:

- common index patterns
- preferred output columns
- reusable query defaults

Example:

```bash
esq sample --profile prod --target app-logs --last 1h
esq target list --profile prod
esq target show app-logs --profile prod
```
