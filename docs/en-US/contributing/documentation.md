# Documentation contributions

## Source of truth

- English (US) source: `docs/en-US/`
- Documentation language index: `docs/README.md`
- Language manifest: `docs/locales.json`

English is authoritative. A translation may lag behind the source, but it must not change technical facts. Each translated index should state that English is the source of truth.

## Adding or updating a page

1. Add or edit the page under `docs/en-US/`.
2. Link it from `docs/en-US/README.md` when it is a new top-level guide.
3. Update translations if you can, or leave a note for translators in the pull request.
4. Check that commands and paths match the current repository state.

## Adding a documentation language

A contributor can add a language without changing application code.

For example, to add Simplified Chinese with locale `zh-CN`:

1. Copy the English source directory:

   ```text
   docs/en-US/  ->  docs/zh-CN/
   ```

2. Translate the Markdown files in `docs/zh-CN/`.
3. Keep file names, directory structure, code fences, commands, paths, API names, and product names unchanged.
4. Update links so they stay inside `docs/zh-CN/` where the target has been translated, or point to `docs/en-US/` when it has not.
5. Add an entry to `docs/locales.json`:

   ```json
   {
     "code": "zh-CN",
     "name": "简体中文",
     "path": "zh-CN",
     "role": "translation",
     "sourceLocale": "en-US"
   }
   ```

6. Add the language to the list in `docs/README.md` using its native name.
7. In `docs/zh-CN/README.md`, state that English is the source of truth.

## Locale codes

Use BCP 47 language tags consistent with the interface locale files:

| Language | Locale |
| --- | --- |
| English (US) | `en-US` |
| Indonesian | `id-ID` |
| Simplified Chinese | `zh-CN` |
| Japanese | `ja-JP` |

Use the same code for the directory name, the manifest entry, and the interface locale file when both exist.
