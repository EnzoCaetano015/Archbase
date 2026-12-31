# Privacy

Archbase does not collect, transmit, or store personal data, telemetry, analytics, usage metrics, crash reports or advertising identifiers.

| Operation | Network access | Local data |
| --- | --- | --- |
| Embedded catalog and diagnostics | Offline | Project configuration and declared examples |
| Rule export and pattern installation | Offline with the embedded catalog | `.archbase` and selected agent files |
| Verification | Offline | Optional history in `.archbase/.verify/` |
| Public Git registry | Explicitly configured source | Local checkout cache |
| Installer and updates | Official release metadata and downloads | Executable and temporary files |

The CLI makes no background update requests. An installer can update user `PATH`. Self-update uses a sibling lock and staging directory. See [installation](installation.md#updating-an-installed-cli) for recovery.

The [Cursor plugin](cursor-agent.md) provisions a pinned runtime on first use. Your agent and hosting providers have their own data policies. Archbase sends no project contents to its maintainers.

[Privacy questions](https://github.com/EnzoCaetano015/Archbase/issues) · [Private security reports](https://github.com/EnzoCaetano015/Archbase/security/advisories/new)
