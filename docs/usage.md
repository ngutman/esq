# Usage

## Commands

Core commands:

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

## Output modes

### Human-readable output

Default mode is optimized for terminal use.

### JSON

Use `--json` for structured output:

```bash
esq sample --index 'logs-*' --last 1h --json
```

### Plain

Use `--plain` for stable parseable text:

```bash
esq indices list --index 'logs-*' --plain
```

### JSON helpers

- `--results-only` — unwrap primary result arrays when possible
- `--select field1,field2` — project selected JSON fields

Example:

```bash
esq search --index 'logs-*' --last 30m 'error' --json --results-only
esq search --index 'logs-*' --last 30m 'error' --json --select _index,_id
```

## Common examples

### Search with a query string

```bash
esq search --index 'logs-*' --last 30m 'timeout OR error'
```

### Search with a raw body

```bash
esq search --index 'logs-*' --body @query.json --json
```

### Count documents

```bash
esq count --index 'logs-*' --last 24h 'level:ERROR'
```

### Sample documents

```bash
esq sample --index 'logs-*' --last 1h --size 5
```

### Field discovery

```bash
esq fields list --index 'logs-*'
```

### Mapping inspection

```bash
esq mappings get --index 'logs-*' --json
```

### Raw API access

```bash
esq raw GET /_cluster/health
esq raw POST '/logs-*/_search' --body @query.json
```

### Schema for tools and agents

```bash
esq schema
esq schema search
```
