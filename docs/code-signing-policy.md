# Code signing and release integrity

Archbase does not currently have a code-signing certificate or an active signing integration. Linux is the official distribution channel. macOS and Windows are unsigned previews.

The SignPath Foundation application was not approved. Reapplication depends on broader adoption and independent recognition.

## Current releases

- The [release workflow](../.github/workflows/release.yml) checks tests, static analysis, version metadata, packaging and reproducibility before publication.
- Identical source, version and timestamp inputs must produce identical unsigned archives.
- Public SHA-256 manifests describe the final artifacts. Checksums verify integrity, while publisher identity requires signing.

## Future signing

Any future signing requires an approved certificate and explicit review by [Enzo Caetano](https://github.com/EnzoCaetano015). The initial scope would cover Windows AMD64 and ARM64 executables from the protected release workflow.

Trusted timestamps can change signed bytes. Regenerate checksums from the final archives after signing. Previously published previews stay as issued.

[Privacy](privacy.md) · [Report a security issue privately](https://github.com/EnzoCaetano015/Archbase/security/advisories/new)
