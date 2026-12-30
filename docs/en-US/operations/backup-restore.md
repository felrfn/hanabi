# Backup and restore

Hanabi stores application data in three separate parts:

- The SQLite database: content, accounts, queues, comments, links, records, and settings.
- The media directory at `media_root`.
- The credential master key file.

A database backup contains only the database. It does not contain media, the master key, process configuration, or logs. Media and the master key must be backed up and restored separately.

## Database backup

A backup is a self-contained SQLite file with a `.db` extension. The file name uses the form `hanabi-backup-YYYYMMDD-HHMMSS.db`.

There are two ways to create a backup:

- In Settings under **Data**, choose **Download database backup**. The browser downloads a consistent snapshot.
- Run `hanabi backup --output <file>` on the host or inside the container.

The snapshot is created with the SQLite online backup API or `VACUUM INTO`. Do not copy the live database file while WAL mode is active without a checkpoint.

Backups are sensitive. They contain the admin password hash and encrypted platform credentials. Store them with restricted permissions outside cloud sync folders.

## Database restore

A database import replaces the entire database. It does not merge imported data with current data.

### From Settings

1. Open Settings under **Data** and choose **Import database**.
2. Select a `.db` backup file.
3. Confirm the action with the admin password.
4. Hanabi enters maintenance mode, stops background work, validates the file, and replaces the database.
5. After the import succeeds, sign in with the admin account from the imported database.

The import process checks SQLite integrity and the Hanabi schema. Older schemas are migrated on a temporary copy before replacement. Backups from a newer schema are rejected. A safety snapshot is created before replacement so a failed import can be rolled back.

### From the command line

Stop the running application first, then run:

```text
hanabi restore --input <file>
```

The CLI restore command refuses to run while `hanabi serve` is active.

### Manual operator restore

If the application cannot start, stop the container or process, replace the SQLite database file, remove the old `-wal` and `-shm` files, and start the application again. Copy media and the master key separately if needed.

## Media and credential key

- Copy the active `media_root` directory to back up media. Restore it to the configured media root.
- Back up the credential master key file separately from database and media backups.
- Restoring a database without the matching master key leaves credentials locked and unrecoverable.
- Restoring a database without matching media leaves records pointing to missing files.

Keep media, the database, and the master key outside folders synchronized by OneDrive, Dropbox, Google Drive, or iCloud Drive.

To erase all managed data instead of restoring it, see [Reset and uninstall](reset-uninstall.md).
