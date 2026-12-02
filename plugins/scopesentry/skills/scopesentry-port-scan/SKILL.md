---
name: scopesentry-port-scan
description: Run authorized ScopeSentry port scanning and fingerprinting (PortScanPreparation, PortScan, PortFingerprint). Use when scanning ports on in-scope hosts or subdomains, choosing RustScan parameters, or chaining after subdomain collection.
---

# ScopeSentry port scan workflow

Authorized testing only. Scan ports on hosts you are permitted to test. Prefer running after subdomain collection so each hostname is a separate distributed target.

## Modules and built-in plugins

From `internal/constants/defaults.go` (confirm hashes live with `list_plugins`):

| Module | Plugin | Hash | Role |
| --- | --- | --- | --- |
| `PortScanPreparation` | SkipCdn | `9b91e0f18ac9043ec9fe250a39b4a2d9` | Skip CDN targets before port scan |
| `PortScan` | RustScan | `66b4ddeb983387df2b7ee7726653874d` | Port liveness |
| `PortFingerprint` | fingerprintx | `648a6f49eed57b1737ac702e02985b00` | Service fingerprint |

Default RustScan parameters (system plugin help): `-port {port.top1000} -b 500 -t 5000`.  
Default template overrides often use `-port {port.top1000} -b 600 -t 3000`. Port dictionaries live under Dictionary Management in the UI (`/api/dictionary/port/...`).

## Recommended template

```json
{
  "name": "port-fingerprint",
  "modules": {
    "PortScanPreparation": ["9b91e0f18ac9043ec9fe250a39b4a2d9"],
    "PortScan": ["66b4ddeb983387df2b7ee7726653874d"],
    "PortFingerprint": ["648a6f49eed57b1737ac702e02985b00"]
  }
}
```

Override RustScan via `parameters` on `create_scan_template` when you need a narrower port set (still use real dictionary placeholders the server understands, e.g. `{port.top1000}`).

## Task patterns

**From subdomain inventory (preferred after phase-1 subdomain):**

```json
{
  "name": "example-port-pass",
  "node": ["<online-node>"],
  "template": "<portTemplateObjectId>",
  "targetSource": "subdomain",
  "search": "task==\"example-subdomain-pass\"",
  "project": ["<projectObjectId>"]
}
```

**Direct hosts/IPs:** `targetSource: general` with `target` lines of IPs/hostnames (only in-scope).

Optional: enable `SkipCdn` so CDN frontends are not port-scanned aggressively.

## Inspect results

- Web/port assets: `asset_type` `asset` with `filter.port` / `search` like `port==443`
- Aggregated IP view: `asset_type` `IPAsset`
- Statistics endpoints used by the UI: `/api/assets/statistics/port`, `/api/assets/statistics/service`

Example MCP query:

```json
{
  "asset_type": "asset",
  "search": "task==\"example-port-pass\" && port==443",
  "filter": { "project": ["<projectObjectId>"] }
}
```

## Next steps

Chain `scopesentry-asset-mapping` (httpx) and/or `scopesentry-vuln-scan` (nuclei) on the same subdomain or asset set once ports/services are known.
