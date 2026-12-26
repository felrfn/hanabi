# Development

## Requirements

- Go 1.26 or newer with CGO enabled
- Node.js 22 or newer
- pnpm 10
- Docker for container development and smoke tests

## Install

```text
make pre-ui
make hooks
```

## Run locally

Build the frontend and binary:

```text
make build
./bin/hanabi serve \
  --data-dir "$HOME/.local/share/hanabi-dev" \
  --config-dir "$HOME/.config/hanabi-dev"
```

For frontend development with API proxying:

```text
go run ./cmd/hanabi serve \
  --data-dir "$HOME/.local/share/hanabi-dev" \
  --config-dir "$HOME/.config/hanabi-dev"
pnpm --dir ui dev
```

The development container seeds an initial admin when the database is empty:

- Username: `dev` unless `HANABI_DEV_ADMIN_USERNAME` overrides it.
- Password: `hanabi-dev-password` unless `HANABI_DEV_ADMIN_PASSWORD` overrides it.
- Workspace: `Hanabi Dev`.

The seeded admin is only created when `HANABI_DEV_SEED=true`. Production images do not seed an admin and require `/setup`.

For local runs without the development container, `/setup` remains the way to create the first admin. The setup token is printed in the server log unless `HANABI_SETUP_TOKEN` is set.

## Development container

Development uses container `hanabi-dev` and separate volumes. It never uses the production `hanabi` container or its volumes.

```text
make dev
```

The default development setup token is `hanabi-dev-setup-token` unless `HANABI_DEV_SETUP_TOKEN` overrides it.

## Validation

```text
make validate
make test
```

`make validate` runs frontend lint and locale checks, TypeScript checks, Go vet, and Go tests. `make test` runs Go and frontend tests.

## Useful commands

```text
hanabi backup --output <file>
hanabi restore --input <file>
hanabi migrate
hanabi admin reset-password --username <name>
```

`hanabi restore` refuses to run while `hanabi serve` is active. `hanabi admin reset-password` prompts for the new password without a command-line password flag. If `--username` is omitted, the first admin is selected. Stop `hanabi serve` before resetting the password because the database is locked while the server is running.

## Configuration

Configuration is loaded from YAML, environment variables prefixed with `HANABI_`, and CLI flags. See `.env.example` and `config.example.yaml` in the repository root for available keys.
