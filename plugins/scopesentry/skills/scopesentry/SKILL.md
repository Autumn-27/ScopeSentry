---
name: scopesentry
description: Work with ScopeSentry (Autumn-27/ScopeSentry), the distributed cyberspace mapping and security scanning platform. Use when installing or operating ScopeSentry, creating scan templates or tasks, querying assets, connecting MCP, or when the user mentions ScopeSentry, scope-sentry.top, or authorized subdomain/port/vuln scanning.
---

# ScopeSentry

ScopeSentry maps and scans cyber assets: subdomain enumeration, subdomain takeover, port scanning, asset identification, directory scanning, vulnerability scanning, sensitive-information detection, URL extraction, crawlers, and page monitoring. Multiple scan nodes coordinate through MongoDB and Redis.

- Website: [https://www.scope-sentry.top/](https://www.scope-sentry.top/)
- Source: [https://github.com/Autumn-27/ScopeSentry](https://github.com/Autumn-27/ScopeSentry)
- Scanner: [https://github.com/Autumn-27/ScopeSentry-Scan](https://github.com/Autumn-27/ScopeSentry-Scan)
- Plugin market: [https://plugin.scope-sentry.top/en](https://plugin.scope-sentry.top/en)

## Hard rules

- Only scan systems the user owns or is explicitly authorized to assess.
- Do not invent module names, plugin hashes, or API fields. Prefer this repo's README, `internal/mcp`, `internal/constants/defaults.go`, and `docs/swagger.yaml`.
- This skill pack does **not** add a root `.mcp.json`. MCP is served by a **running** ScopeSentry instance at `/mcp` after you create an API key.

## When to use which skill

| Goal | Skill |
| --- | --- |
| Deploy single-host Docker stack / add scan nodes | this skill (Install) |
| Drive the platform via MCP tools | `scopesentry-mcp` |
| Subdomain enumeration (+ takeover) | `scopesentry-subdomain` |
| Port scan + fingerprint | `scopesentry-port-scan` |
| HTTP asset mapping (httpx) | `scopesentry-asset-mapping` |
| Vulnerability scan (nuclei) | `scopesentry-vuln-scan` |

## Install (single host)

From the repository README:

```bash
git clone https://github.com/Autumn-27/ScopeSentry.git
cd ScopeSentry
# Change MongoDB and Redis passwords in .env
docker-compose -f single-host-deployment.yml up -d
```

Containers: `mongodb`, `redis`, `scope-sentry` (server on **8082**), `scopesentry-scan` (one scan node by default).

Initial admin credentials and plugin 2FA secret:

```bash
docker logs scope-sentry
```

Docs: [https://www.scope-sentry.top](https://www.scope-sentry.top) and update notes in `version.json` (`server_msg` / `scan_msg`).

### Optional extra scan nodes

```bash
git clone https://github.com/Autumn-27/ScopeSentry-Scan.git
cd ScopeSentry-Scan/build
# Point .env at the same MongoDB/Redis; unique NodeName
docker-compose -f scan-docker-compose.yml up -d
```

## Core workflow (authorized testing)

1. Create or select a **project** (asset scope). Prefer project ObjectIDs everywhere filters ask for `project`.
2. Ensure at least one **online node** (`list_nodes` via MCP, or Nodes page in the UI).
3. Build or pick a **scan template** that enables only the modules you need (hashes from `list_plugins` / `internal/constants/defaults.go`).
4. Create a **scan task** with `targetSource` matching how targets are supplied (`general`, `project`, `subdomain`, …).
5. For **root domains**, prefer the two-phase pattern in `scopesentry-subdomain` (subdomain first, then ports/assets/vulns from the subdomain inventory).
6. Query results with asset APIs or MCP `list_assets` / `count_assets` / `get_asset_detail`.

Pipeline module order (from `PLUGINSMODULES`): `TargetHandler` → `SubdomainScan` → `SubdomainSecurity` → `AssetMapping` → `PortScanPreparation` → `PortScan` → `PortFingerprint` → `AssetHandle` → `URLScan` → `URLSecurity` → `WebCrawler` → `DirScan` → `VulnerabilityScan` → `PassiveScan`.

## API / MCP quick facts

- Web UI / API default: `http://<host>:8082`
- MCP endpoint: `http://<host>:8082/mcp` with header `X-API-Key: ssk_...` or `Authorization: Bearer ssk_...`
- Create keys in the Web **API Key** page (secret shown once)
- OpenAPI: `docs/swagger.yaml` / `docs/swagger.json`

## Troubleshooting

| Symptom | Check |
| --- | --- |
| Containers unhealthy | `.env` Mongo/Redis passwords; `docker logs scope-sentry` |
| No scan progress | Node online; template ObjectID (not name); task `node` names |
| Empty asset queries | `filter.project` must be ObjectID; do not put `project` in `search` |
| MCP 401/403 | Recreate API key; confirm `/mcp` URL |

Community: [Discord](https://discord.gg/GWVwSBBm48).
