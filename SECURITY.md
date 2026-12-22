# Security & Privacy Policy

## Privacy & Security Principles

- **Zero Telemetry**: `gkit` does not collect analytics, usage metrics, or crash reports, and makes no network requests of its own.
- **No Credential Storage**: `gkit` delegates all Git operations to your local system `git` binary, reusing your existing Git configuration, credential helpers, and SSH keys without reading, storing, or transmitting secrets.
- **Safe Destructive Defaults**: Destructive operations (such as `gkit force`, `gkit del -D`, `gkit clean`, or ref-path conflict archiving) require explicit confirmation or provide rollback safeguards.
- **Static Shell Initialization**: `gkit setup` writes static cached shell init scripts so terminals do not spawn external processes on startup.

## Supported Versions

Security fixes are provided for the latest minor/patch release on the `master` branch.

## Reporting a Vulnerability

Please report security issues privately via GitHub Security Advisories (`https://github.com/haoyinag/gkit/security/advisories/new`) or by contacting the repository maintainer rather than opening a public issue.
