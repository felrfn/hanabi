# Architecture

This page summarizes the planned technical architecture. Implementation details will be added as the codebase is scaffolded.

## Stack

| Layer | Technology |
| --- | --- |
| Backend | Go, chi |
| Database | SQLite with WAL, foreign keys enabled, and a separate read and write pool |
| API | REST JSON under `/api/v1` with polling for background jobs |
| Frontend | React, TypeScript, Vite, TanStack Query |
| UI | Bootstrap, react-bootstrap, SCSS, Font Awesome |
| Localization | `react-intl` with JSON locale files |
| Deployment | Single container `hanabi`, with a native single binary planned later |

## Runtime

- One Go binary provides the web server, REST API, and in-process scheduler.
- Background tasks are persisted in SQLite. There is no separate worker process or database server.
- SQLite is a local file. Only one application instance may use it at a time.
- SQLite database files are not placed on network filesystems.
- The Docker container stores data in `hanabi-data` and configuration, including the credential master key, in `hanabi-config`.

## Storage and security

- Media files are stored as real files under the configured `media_root`. The database stores relative paths.
- Platform credential passwords are stored as AES-GCM ciphertext. The master key is kept in a separate file outside the database and media volume.
- The credential key is not included in database backups. Losing it makes stored credential passwords unrecoverable.
- Session cookies and platform session cookies are not stored as platform credentials.

## Backups and updates

- Database backup is a consistent SQLite snapshot. Media and the credential master key are backed up separately. See [Backup and restore](operations/backup-restore.md).
- Update checks read stable releases from GitHub Releases. The application only shows a notification and changelog. It does not download or install updates automatically.

## Localization

- The default interface and source locale is `en-US`. Locale files live in `ui/src/locales/<locale>.json` and are discovered by Vite without a central code registry.
- Locale files contain their own metadata, messages, and text direction. Missing keys fall back to English.
- Human documentation is under `docs/<locale>/` with English source in `docs/en-US/`.
- UI and documentation translations use the same BCP 47 locale codes, such as `en-US`, `id-ID`, and `zh-CN`.

For contribution steps, see [UI translations](contributing/translations.md) and [Documentation contributions](contributing/documentation.md).

## Extensions

Hanabi is planned to support trusted runtime extensions without rebuilding the core application. Extensions can add navigation entries, full pages, UI slots, tasks, hooks, settings, and themes through a versioned interface. Backend extensions run as external processes or HTTP services. The extension runtime is planned after the core publishing workflow is stable.
