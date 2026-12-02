---
name: scopesentry-vuln-scan
description: Run authorized ScopeSentry vulnerability scanning with the VulnerabilityScan module (nuclei) and review findings. Use when creating vuln-scan templates, selecting severity/POC lists, or querying vulnerability assets after reconnaissance.
---

# ScopeSentry vulnerability scan workflow

Authorized testing only. Run vulnerability checks on in-scope targets after reconnaissance. Prefer nuclei severities and POC lists the user explicitly wants.

## Module and built-in plugin

From `internal/constants/defaults.go` (confirm with `list_plugins`):

| Module | Plugin | Hash | Role |
| --- | --- | --- | --- |
| `VulnerabilityScan` | nuclei | `ed93b8af6b72fe54a60efdb932cf6fbc` | POC / template vulnerability scan |

Default parameters: `-s high,critical`  
Help: supports nuclei-style flags such as `t`, `s`, `es`, `tags`, `etags`, `rl`, `rld`, `bs`, `c`, `hbs`, `headc`, `jsc`, `pc`, `prc`.

Optional `create_scan_template` field **`vullist`**: nuclei POC template ID list when using nuclei.

POC import and management are available in the Web UI; do not invent template IDs.

## Template example

```json
{
  "name": "vuln-high-critical",
  "modules": {
    "VulnerabilityScan": ["ed93b8af6b72fe54a60efdb932cf6fbc"]
  },
  "parameters": {
    "VulnerabilityScan": {
      "ed93b8af6b72fe54a60efdb932cf6fbc": "-s high,critical"
    }
  }
}
```

Widen severity or add `vullist` only when the user asks. For “new CVE blast radius” style checks, reuse existing project assets rather than scanning the open internet.

## Task patterns

**From subdomain inventory:**

```json
{
  "name": "example-vuln-pass",
  "node": ["<online-node>"],
  "template": "<vulnTemplateObjectId>",
  "targetSource": "subdomain",
  "search": "task==\"example-subdomain-pass\"",
  "project": ["<projectObjectId>"]
}
```

**From web assets / URLs:** `targetSource` `asset` or `UrlScan` with project-scoped `search`/`filter`.

Recommended order for a root domain: subdomain → port/fingerprint → asset mapping → vuln scan (see sibling skills). Skipping recon often wastes nuclei traffic on unresolved hosts.

## Inspect findings

`asset_type`: `vulnerability` (alias `vuln`).

Search fields include `url`, `vulname`, `matched`, `request`, `response`, `level`.  
Filters: `project`, `level` (`critical` / `high` / `medium` / `low` / `info`), `status`, `task`, `tags`.

```json
{
  "asset_type": "vulnerability",
  "search": "level==high",
  "filter": {
    "project": ["<projectObjectId>"],
    "level": ["critical", "high"]
  }
}
```

Project aggregation UI also calls `/api/project_aggregation/project/vul/statistics` and `/api/project_aggregation/project/vul/data`. Use `get_asset_detail` for a single finding. Update handling status via the assets common status API when the user wants triage reflected in the product.

## Safety checklist

- Confirm written authorization and project scope before starting
- Start with `-s high,critical` unless told otherwise
- Do not enable destructive or intrusive POC sets without explicit approval
- Keep results inside the bound project for later review
