# Public references

Public reference codes provide short, hard-to-guess identifiers for Content and Distribution records. They can be copied into captions, comments, or external services without exposing internal IDs.

A code is not an authentication token. It only resolves public information from published records.

## Code format

```text
7m4kq-9x2pf
```

- Ten characters from Crockford Base32, grouped five and five.
- Lowercase canonical form.
- 50 bits of randomness from a cryptographically secure generator.
- Codes are immutable after creation.
- Lookup accepts uppercase input, spaces, and input without hyphens.

## Lookup API

```text
GET /api/public/v1/refs/{code}
```

No login is required. The endpoint returns `404` for unknown codes, drafts, queued items, cancelled items, and Content without a published Distribution.

Example response:

```json
{
  "code": "7m4kq-9x2pf",
  "type": "distribution",
  "title": "Product launch",
  "links": [
    {
      "name": "Product page",
      "url": "https://example.com/product"
    }
  ],
  "updated_at": "2026-12-27T10:00:00Z"
}
```

- A Distribution reference resolves only an item with status `published`.
- A Content reference resolves when at least one Distribution is published.
- Content references aggregate links from published Distribution comments and deduplicate repeated URLs.
- Responses never include credentials, internal notes, account credentials, queues, or planned dates.
- Public lookup uses a short cache and per-IP rate limiting.

External services, including bots, call this endpoint directly. They are not part of the core application.
