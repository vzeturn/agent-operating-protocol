# AOP tool projection conventions (L3)

Normative keywords as in spec/spec-v0.md. These conventions are ordinary tool input and output properties: they work over MCP `tools/call`, OpenAPI operations and typed code-execution APIs without protocol changes.

## Input properties

| Property | Type | Meaning |
|---|---|---|
| `fields` | string[] | Projection. Return only these fields plus the record key. Dotted paths select nested fields (`customer.status`). Absent = the tool's documented default set, which SHOULD be small. `["*"]` = all fields. |
| `since` | string | Opaque cursor or version from a previous answer. Return only records created, changed or deleted after it. |
| `limit` | integer | Maximum records; servers MUST cap it and return `next` when more exist. |
| `handle` | boolean | `true` forces the result to be returned as a handle even when small (for code that only forwards it). |

## Output envelope (structured content)

```json
{
  "items": [{ "id": "r-17", "status": "open" }],
  "deleted": ["r-12"],
  "cursor": "c:000182",
  "next": "p:2",
  "handle": null
}
```

- `cursor` MUST be returned by every `since`-capable tool; passing it back with no change in between MUST return empty `items` and `deleted`.
- A deleted record MUST appear in `deleted` (ids only), never silently disappear.
- Records MUST carry their key even when `fields` does not name it.

## Handles

A result larger than the inline limit (RECOMMENDED 4 KiB) is returned as:

```json
{ "handle": "h:run/7781/stdout", "bytes": 104857, "media_type": "text/plain", "preview": "first 256 bytes...", "expires_at": "2026-12-06T00:00:00Z" }
```

- The value stays in the runtime (a sandbox variable) or a store; reading it is a separate, projectable call (`read_handle({handle, fields | range | grep})`).
- In a code-execution runtime a handle SHOULD be a native value of the sandbox, so code consumes it without it entering model context.
- Over MCP a handle MAY be returned as a `resource_link` content block; the `structuredContent` carries the envelope above.
- Handles MUST be scoped to the principal that created them and MUST expire.

## Status and progress events

```json
{ "task": "t-9", "state": "running", "progress": 0.4, "handle": "h:task/t-9/log", "bytes": 512000 }
```

At most 512 bytes; full output only by handle; an unchanged state is not redelivered (AOP-R-3).

## Denials

```json
{ "rule_id": "L1.secrets.no-print", "code": "DENIED", "message": "Command prints a secret file.", "fix": "Read key names only: jq 'keys' <file>" }
```

Returned as a tool result (MCP: `isError: true`), never as a transport error (AOP-L1-3).

## Generated typed APIs

Runtimes SHOULD generate a typed interface from each tool's input and output schemas and expose it lazily:
1. Prefix: `name: one-line description` (<= 160 bytes per tool, AOP-P-2).
2. On demand: `describe(name)` returns the full input and output types.
3. Code calls tools as functions; results are typed values; `fields`, `since` and handles are ordinary arguments and values.

Sizing rule of thumb: a status read with `fields` SHOULD return <= 256 bytes; a delta poll with no change <= 128 bytes.
