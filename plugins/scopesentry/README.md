# ScopeSentry agent plugin

Skills for coding agents that install and operate [ScopeSentry](https://www.scope-sentry.top/) — distributed cyberspace mapping, subdomain enumeration, port scanning, asset identification, and vulnerability scanning. Host listings install the same skills under `skills/`.

Primary marketplace entry: [`.agents/plugins/marketplace.json`](../../.agents/plugins/marketplace.json). Claude Code and Codex manifests are included for those agents; they are not required for hosts that already read the agents marketplace.

```sh
# Add this repository as a marketplace, then install scopesentry@scopesentry
```

Claude Code example:

```sh
claude plugin marketplace add Autumn-27/ScopeSentry
claude plugin install scopesentry@scopesentry
```

Codex example:

```sh
codex plugin marketplace add Autumn-27/ScopeSentry
codex plugin add scopesentry@scopesentry
```

This plugin ships no standalone MCP package (no root `.mcp.json`). A deployed ScopeSentry server exposes MCP at `/mcp` for clients that connect with an API key; see the `scopesentry-mcp` skill.
