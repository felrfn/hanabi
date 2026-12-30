# Reset and uninstall

Hanabi separates resetting application data from removing the installed application.

## Reset data

Reset keeps the binary and process configuration, but removes managed runtime data:

- The SQLite database and its `-wal`, `-shm`, and `-journal` files.
- The contents of `media_root`.
- The credential master key file.
- The session key file.
- Plugin data under the data directory.

The process configuration file is preserved. Backups created outside the managed data, media, and configuration paths are also preserved.

Media root and credential key path selected during setup are stored with the workspace settings. Reset and uninstall use those stored paths before falling back to process configuration when the database is absent.

There are two ways to reset data.

### From Settings

1. Open Settings under **Data** and choose **Reset all data**.
2. Confirm with the admin password and type `RESET`.
3. Hanabi closes the database, deletes the managed data and media, recreates empty directories, and clears the current session.
4. The browser returns to `/setup`.

The running process continues to use its current configuration. Download a database backup first if the data must be retained.

### From the command line

Stop `hanabi serve` first:

```text
hanabi reset --dry-run
hanabi reset
hanabi reset --yes
```

`--dry-run` prints the paths that would be removed. Without `--yes`, the command requires typing `RESET`. Reset refuses to run while the database lock is held by a running server.

## Uninstall

`hanabi uninstall` performs the same removal as reset and also removes the managed configuration file.

```text
hanabi uninstall --dry-run
hanabi uninstall
hanabi uninstall --yes
```

Without `--yes`, type `UNINSTALL`. The command does not remove the running binary, system service, desktop shortcut, container, image, or Docker volume.

### Native binary

After `hanabi uninstall`, remove the binary and any service or shortcut you installed manually. Empty directories may already be removed when they contain only managed files.

### Docker

This repository provides a development container. Production containers are operated separately.

Development uninstall, including the development volumes:

```text
docker compose -f docker/dev/compose.yaml down -v
```

Production container with mounted volumes:

```text
docker rm -f hanabi
docker volume rm hanabi-data hanabi-config
docker rmi hanabi:<tag>
```

Adjust names to match your deployment. Never remove production volumes while you still need the data.

## Path safety

Reset and uninstall only remove configured paths:

- Root filesystem, home directory, and the current working directory or its ancestors are rejected.
- The media root must not be a symlink and must not contain the database, config directory, or credential key.
- SQLite sidecar files next to the database are removed with the database.
- A running server lock blocks CLI reset and uninstall.
- The operation reports errors instead of silently ignoring failed deletions.

To check the current paths without deleting anything, run `hanabi reset --dry-run` with the same flags or environment used by the server.
