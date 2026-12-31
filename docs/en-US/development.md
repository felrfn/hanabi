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

For local runs without the development container, `/setup` remains the way to create the first admin. Setup is available only until the first workspace and admin exist; expose the instance only to trusted networks until setup is complete. The media root and credential key path are editable during setup, with default reset and a server-side folder browser. See [Initial setup](operations/setup.md).

## Development container

Development uses container `hanabi-dev` and separate volumes. It never uses the production `hanabi` container or its volumes.

```text
make dev
```

The development container is available at `http://127.0.0.1:9090`. The Vite dev server runs at `http://127.0.0.1:9091` and proxies `/api` to port `9090`.

The default development setup creates the seeded admin automatically. After resetting development data, restart the container to seed the admin again or complete `/setup` manually.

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
hanabi reset --dry-run
hanabi uninstall --dry-run
hanabi migrate
hanabi admin reset-password --username <name>
```

`hanabi restore`, `hanabi reset`, and `hanabi uninstall` refuse to run while `hanabi serve` is active. Reset removes the database, media, credential key, session key, and plugin data while keeping the config file. Uninstall also removes the managed config file. See [Reset and uninstall](operations/reset-uninstall.md).

`hanabi admin reset-password` prompts for the new password without a command-line password flag. If `--username` is omitted, the first admin is selected. Stop `hanabi serve` before resetting the password because the database is locked while the server is running.

Development container reset and uninstall:

```text
docker compose -f docker/dev/compose.yaml down -v
make dev
```

## Configuration

Configuration is loaded from YAML, environment variables prefixed with `HANABI_`, and CLI flags. See `.env.example` and `config.example.yaml` in the repository root for available keys.
