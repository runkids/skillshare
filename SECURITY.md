---
type: Reference
title: Security
description: How to report a skillshare vulnerability privately through GitHub, what details to include, and which release is supported.
generated: { by: claude-code/claude-opus-5-5, at: "2026-12-04T07:33:28Z" }
---

# Security

Report vulnerabilities privately through [GitHub's Report a vulnerability](https://github.com/runkids/skillshare/security/advisories/new). Don't post exploit details in a public issue.

Include the skillshare version (`skillshare version`), your OS, what you found, steps to reproduce it, and the impact. A small proof of concept helps. Remove tokens, secrets and personal data from logs and configs.

Only the latest release is supported.

For how skillshare scans skills before installing them, see the [audit engine](https://skillshare.runkids.cc/docs/understand/audit-engine). For token and network rules of `skillshare mcp serve`, see [Serve skills over MCP](https://skillshare.runkids.cc/docs/reference/commands/mcp#serve-skills-over-mcp).
