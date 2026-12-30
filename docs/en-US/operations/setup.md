# Initial setup

Hanabi shows `/setup` until a workspace and admin account exist. Keep the instance on the local machine or behind a firewall until setup is complete.

## Choose a language

On the first visit without a stored interface language, `/setup` asks for a language before showing the setup form. Languages are listed with their native names, such as `English (US)` and `Bahasa Indonesia`. Selecting one changes the interface immediately and stores the browser preference in `localStorage` under `hanabi.locale`. The form has a **Change language** action to reopen the chooser.

If a language preference is already stored, the chooser is skipped and setup continues in that language. The login page and the rest of the application use the same preference. Language can also be changed later under Settings.

## Locations

Two kinds of paths appear on the setup page.

- **Process paths** are read-only: data directory, configuration directory, and database path. They come from YAML configuration, `HANABI_*` environment variables, or CLI flags such as `--data-dir` and `--config-dir`. Change them before starting the process.
- **Setup paths** are editable: media root and credential master key file. They start from the process defaults and can be any absolute path on the machine or container running Hanabi.

Each editable path has a **Browse** button that opens a folder browser served by Hanabi itself. The browser lists folders from the server filesystem, including containers when Hanabi runs in Docker. It supports typing or pasting an absolute path, navigating to Home or Root, moving to a parent folder, and selecting a folder. For the credential key, select the parent folder and enter the file name. The browser never reads file contents.

Use **Use default** on a field or **Reset paths to defaults** to restore the values from the process configuration after editing a path.

In Docker, a custom path must be inside a mounted volume. Paths elsewhere in the container can disappear when the container is recreated. Hanabi warns when a path looks like a cloud sync folder such as OneDrive, Dropbox, Google Drive, or iCloud Drive.

## Validation

Setup rejects:

- relative paths,
- a media root that is a file, symlink, filesystem root, home directory, or contains the current working directory,
- a media root that contains the database, configuration directory or file, session key, or credential key,
- a credential key already inside the media root or an existing key file.

Media directories are created with mode `0700`; the credential key is created with mode `0600` and is shown once after setup.

## After setup

The setup and folder-browser endpoints stop working once setup completes. The chosen media root and credential key path are stored with the workspace settings, so the server, Settings, and reset/uninstall operations use them after a restart. The folder browser is not authenticated because it is only available during initial setup; do not expose an unconfigured instance to untrusted networks.
