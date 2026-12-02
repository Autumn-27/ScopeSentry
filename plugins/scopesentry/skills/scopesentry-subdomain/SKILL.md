---
name: scopesentry-subdomain
description: Run authorized ScopeSentry subdomain enumeration and takeover checks (SubdomainScan / SubdomainSecurity). Use when collecting subdomains for root domains, building subdomain-only templates, or starting the recommended two-phase root-domain workflow.
---

# ScopeSentry subdomain workflow

Authorized testing only. Enumerate subdomains for in-scope roots before heavier modules so work distributes cleanly across nodes.

## Modules and built-in plugins

From `internal/constants/defaults.go` (always re-check with MCP `list_plugins` on a live instance — hashes can change if plugins are updated):

| Module | Plugin | Hash | Role |
| --- | --- | --- | --- |
| `SubdomainScan` | subfinder | `d60ba73c70aac430a0a54e796e7e19b8` | Passiveive / API subdomain discovery |
| `SubdomainScan` | ksubdomain | `e8f55f5e0e9f4af1ca40eb19048b8c82` | Dictionary brute force |
| `SubdomainSecurity` | SubdomainTakeover | `c0c71c101271f38b8be1767f3626d291` | Takeover detection |

Default subfinder parameters: `-t 10 -timeout 20 -max-time 10`.  
Default ksubdomain parameters: `-subfile {dict.subdomain.default} -et 60`.

## Why two phases for root domains

Distributed tasks assign work **per target**. If a root domain runs the full pipeline on one node, every discovered subdomain stays on that node. Prefer:

1. **Phase 1 — subdomain only** on roots (`targetSource: general`)
2. **Phase 2 — later modules** with `targetSource: subdomain` and `search: task=="<phase-1 task name>"`

## Phase 1 — create template and task

Via MCP (or equivalent Web UI):

1. `list_nodes` → online node names
2. `create_scan_template` with modules limited to subdomain work, for example:

```json
{
  "name": "subdomain-only",
  "modules": {
    "SubdomainScan": [
      "d60ba73c70aac430a0a54e796e7e19b8",
      "e8f55f5e0e9f4af1ca40eb19048b8c82"
    ],
    "SubdomainSecurity": ["c0c71c101271f38b8be1767f3626d291"]
  }
}
```

3. `create_scan_task`:

```json
{
  "name": "example-subdomain-pass",
  "node": ["<online-node>"],
  "template": "<templateObjectId>",
  "targetSource": "general",
  "target": "example.com\nother.in-scope.com",
  "project": ["<projectObjectId>"]
}
```

4. Poll with `get_task` until complete.

## Inspect results

```json
{
  "asset_type": "subdomain",
  "search": "task==\"example-subdomain-pass\"",
  "filter": { "project": ["<projectObjectId>"] }
}
```

Takeover hits: `asset_type` `SubdomainTakerResult`. Use `count_assets` for totals. Prefer `==` / `^` prefix matches on indexed fields; put project IDs only in `filter.project`.

## Hand off to later modules

Create a second task (see `scopesentry-port-scan`, `scopesentry-asset-mapping`, `scopesentry-vuln-scan`) with:

- `targetSource`: `subdomain`
- `search`: `task=="example-subdomain-pass"`
- Template **without** repeating `SubdomainScan` unless needed

Web UI equivalent: Subdomains asset page → filter by task → “create task from subdomains”.
