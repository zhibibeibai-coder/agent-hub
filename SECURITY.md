# Security Policy

Agent Hub is an early local-first project. Please do not use the current code as
a production security boundary without your own review and hardening.

## Reporting a Vulnerability

If you find a vulnerability, please open a private report through GitHub
Security Advisories when the repository is hosted on GitHub. If advisories are
not enabled yet, contact the maintainers through the repository owner profile.

Please include:

- A short description of the issue.
- Steps to reproduce.
- Affected configuration or command.
- Whether secrets, local files, worker isolation, or remote adapters are
  involved.

## Current Security Boundaries

The project currently has tests and local evidence for:

- Workspace path guards.
- Worker-process queue/result redaction.
- Vault reference parsing and adapter seams.
- MCP runtime secret materialization boundaries.
- Fail-closed behavior for several worker contract paths.

These are local evidence slices, not a guarantee of production-grade isolation,
managed Vault durability, or live revocation across all worker types.

