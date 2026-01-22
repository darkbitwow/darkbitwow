# Contributing to chainwatch

## Development setup

1. Clone the repo and run tests:

   ```bash
   go test ./...
   go vet ./...
   golangci-lint run ./...
   go build ./cmd/chainwatch
   ```

2. Use `configs/example.yaml` for local runs. Do not commit secrets; use empty `discord.webhook_url` or env-based config for local testing.

## Commits

- Use [Conventional Commits](https://www.conventionalcommits.org/): `feat:`, `fix:`, `docs:`, `chore:`, `refactor:`, `test:`, `build:`, `ci:`.
- Keep changes small and focused.

## Pull requests

- Ensure all tests and linters pass.
- New providers or API changes should include tests (e.g. `httptest` for HTTP, unit tests for logic).

## Adding a new chain type

See the "Adding a new provider" section in [README.md](README.md).
