# Getting started

## Install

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

## Connect with environment variables

`esq` works without a config file if you provide endpoint and auth in the environment.

### Basic auth

```bash
export ESQ_ENDPOINT=https://search.example.com
export ESQ_USERNAME=admin
export ESQ_PASSWORD=secret

esq doctor
```

### Compatibility env names

`esq` also accepts common OpenSearch / Elasticsearch env names:

- `OPENSEARCH_ENDPOINT`
- `OPENSEARCH_USERNAME`
- `OPENSEARCH_PASSWORD`
- `ELASTICSEARCH_ENDPOINT`
- `ELASTICSEARCH_USERNAME`
- `ELASTICSEARCH_PASSWORD`

## First queries

### Health check

```bash
esq doctor
esq raw GET /_cluster/health
```

### Sample documents

```bash
esq sample --index 'logs-*' --last 1h --size 3
```

### Count documents

```bash
esq count --index 'logs-*' --last 24h 'level:ERROR'
```

### Search with JSON output

```bash
esq search --index 'logs-*' --last 30m 'timeout OR error' --json
```

## Next step

If you query the same cluster often, create a config profile. See [`configuration.md`](./configuration.md).
