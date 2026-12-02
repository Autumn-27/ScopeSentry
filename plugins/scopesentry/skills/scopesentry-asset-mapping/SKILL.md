---
name: scopesentry-asset-mapping
description: Run authorized ScopeSentry HTTP asset mapping with the AssetMapping module (httpx) and related asset-handle steps. Use when fingerprinting web services, collecting titles/status/tech, or mapping HTTP assets after ports or subdomains are known.
---

# ScopeSentry asset mapping workflow

Authorized testing only. Map HTTP services (titles, status codes, technologies, optional screenshots) for in-scope assets.

## Modules and built-in plugins

From `internal/constants/defaults.go` (confirm hashes with `list_plugins`):

| Module | Plugin | Hash | Role |
| --- | --- | --- | --- |
| `AssetMapping` | httpx | `3a0d994a12305cb15a5cb7104d819623` | HTTP probing / asset mapping |
| `AssetHandle` | (system fingerprint helper) | `80718cc3fcb4827d942e6300184707e2` | Post-mapping asset handling / web fingerprint |

httpx default parameter string: `-cdncheck true -screenshot false -tlsprobe false`  
Default full template often enables screenshots: `-cdncheck true -screenshot true` (requires Chromium in the scan node when screenshots are on).

Help text fields: `-cdncheck`, `-screenshot`, `-tlsprobe`.

## Template example

```json
{
  "name": "asset-mapping",
  "modules": {
    "AssetMapping": ["3a0d994a12305cb15a5cb7104d819623"],
    "AssetHandle": ["80718cc3fcb4827d942e6300184707e2"]
  },
  "parameters": {
    "AssetMapping": {
      "3a0d994a12305cb15a5cb7104d819623": "-cdncheck true -screenshot false -tlsprobe false"
    }
  }
}
```

Keep screenshots off unless the user needs them and nodes have Chromium.

## Task patterns

**After subdomain pass:**

```json
{
  "name": "example-asset-map",
  "node": ["<online-node>"],
  "template": "<assetMapTemplateObjectId>",
  "targetSource": "subdomain",
  "search": "task==\"example-subdomain-pass\"",
  "project": ["<projectObjectId>"]
}
```

**From existing web assets:** `targetSource: asset` with a `search`/`filter` scoped to the project.

Combined port + map templates are fine for small scopes; for large root-domain jobs still finish subdomain collection first (`scopesentry-subdomain`).

## Inspect results

Primary type: `asset_type` `asset` (aliases: `web`). Useful search fields: `domain`, `ip`, `port`, `service`, `app`, `title`, `statuscode`, `banner`, `body`, `header`.

```json
{
  "asset_type": "asset",
  "search": "task==\"example-asset-map\" && statuscode==200",
  "filter": { "project": ["<projectObjectId>"] }
}
```

UI also exposes card/detail/changelog and stats (`/api/assets/asset`, `/api/assets/statistics/app`, title/icon stats). Custom fingerprints: Fingerprint Management + remote sync from `api.scope-sentry.top` as used in the frontend.

## Related modules

URL discovery and crawlers (`URLScan`, `WebCrawler`, `URLSecurity`, `DirScan`) enrich the same project after mapping; enable them in separate templates when the user asks for crawling or sensitive-info checks.
