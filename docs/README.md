# Hanabi Documentation

The source documentation is written in English (US) under `docs/en-US/`. English is authoritative when a translation differs or is out of date.

## Languages

- [English (US)](en-US/README.md)

The machine-readable list is in [`locales.json`](locales.json).

## Adding a language

Documentation translations are stored in separate locale directories. A contributor can add a language without changing application code.

1. Copy `docs/en-US/` to `docs/<locale>/`, for example `docs/zh-CN/`.
2. Translate the Markdown files in the new directory.
3. Keep file names, directory structure, code blocks, commands, paths, API names, and product names unchanged.
4. Add the language to `docs/locales.json` and to the language list on this page.
5. Use the native language name in the language list.

See [Documentation contributions](en-US/contributing/documentation.md) for conventions and examples.
