# UI translations

Hanabi uses `react-intl`. English (US) is the source and default locale. Indonesian is included as a second locale. Other languages can be added without changing TypeScript or React code.

## Locale files

Each language has one self-contained JSON file in `ui/src/locales/`:

```text
ui/src/locales/
├── en-US.json
└── id-ID.json
```

The file format is:

```json
{
  "locale": "id-ID",
  "name": "Bahasa Indonesia",
  "direction": "ltr",
  "messages": {
    "nav.dashboard": "Dasbor"
  }
}
```

- `locale` is a BCP 47 tag and must match the file name.
- `name` is the language name written in that language.
- `direction` is `ltr` or `rtl`.
- `messages` maps stable message keys to text or ICU MessageFormat patterns.

Files are discovered automatically by Vite with `import.meta.glob`. There is no central registry to edit.

## Add a language

For example, to add Simplified Chinese:

1. Copy `ui/src/locales/en-US.json` to `ui/src/locales/zh-CN.json`.
2. Change the metadata to match the new locale:

   ```json
   {
     "locale": "zh-CN",
     "name": "简体中文",
     "direction": "ltr",
     "messages": {
       "nav.dashboard": "仪表板"
     }
   }
   ```

3. Translate message values. Do not translate message keys.
4. Run `pnpm i18n:check`.
5. Start the frontend, open Settings under **Language**, and switch to the new language.
6. Check navigation, forms, validation errors, dates, numbers, and mobile layout. For right-to-left languages, also check layout direction and icons.

## Translation rules

- Keep message keys unchanged. Keys use feature prefixes such as `settings.language` and are never shown to users.
- Keep placeholders and ICU syntax intact. For example, `{count, plural, one {# item} other {# items}}` must remain valid in the translation.
- Do not build sentences by joining separate message fragments. Use one message with variables or ICU select and plural rules.
- Do not translate product names, platform names, status identifiers, commands, or configuration keys.
- Missing keys fall back to English at runtime, but complete translations are preferred. Partial translations are allowed.
- Use the native language name in the `name` field.
- The interface language changes UI text and the locale used for dates, times, and numbers. The display time zone follows the browser by default and can be changed in Settings under `Time zone`.

## Validation

`pnpm i18n:check` validates:

- Valid JSON and required metadata.
- BCP 47 locale codes and matching file names.
- Keys present in `en-US` and no unknown keys.
- Matching ICU placeholders between the source and translation.

Missing translations are reported as warnings because the runtime falls back to English. Structural errors and placeholder mismatches fail the check.

`pnpm validate` runs the same check in CI.

## Layout and direction

When a locale uses `direction: "rtl"`, the application sets `dir="rtl"` on the `html` element. Styles use CSS logical properties such as `margin-inline-start` instead of fixed left or right margins. Components that do not use logical properties should be fixed when the first RTL language is added.

## Human documentation

Translating the interface is separate from translating documentation. Human documentation lives under `docs/<locale>/`. See [Documentation contributions](documentation.md) for the documentation workflow.
