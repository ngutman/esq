# Changelog

## v0.1.1 - 2026-12-24

### Fixed

- Redact secrets in `esq profile show` output (#1).
- Report responses that exceed the size limit instead of silently truncating them (#1).
- Reject invalid targets and time windows before running a query (#1).

## v0.1.0

- initial public release scaffold
- generic OpenSearch / Elasticsearch query CLI
- profile-based config, targets, discovery, and JSON/plain output modes
