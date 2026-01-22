# Security

## Reporting vulnerabilities

Please report security issues to **goru.connector@outlook.com**. Do not open public issues for sensitive vulnerabilities.

## Practices

- Config validation rejects invalid or dangerous values; do not log secrets.
- Discord webhook URLs are masked in logs (never printed in full).
- pprof is disabled by default; when enabled it binds only to `server.pprof_bind` (e.g. localhost).
