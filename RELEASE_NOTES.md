# Release Notes

The latest three releases, newest first. The complete history is in
[CHANGELOG.md](CHANGELOG.md); the notes for each release are in
[docs/releases/](docs/releases/).

---

## [0.1.2] - 2026-12-19

Security and maintenance release: updates `github.com/3leaps/yamlprims` to
v0.3.1 (resolving
[GHSA-5v8m-gxw9-c82j](https://github.com/3leaps/yamlprims/security/advisories/GHSA-5v8m-gxw9-c82j))
and `github.com/3leaps/canonprims` to v0.2.0. Command-line behavior and
canonical output are unchanged on valid inputs. Maintainer release tooling
drops the status filter when listing completed release workflow runs.

Details: [docs/releases/v0.1.2.md](docs/releases/v0.1.2.md).

## [0.1.1] - 2026-11-13

Maintenance release: built against `github.com/3leaps/yamlprims` v0.2.1, with
command-line behavior and canonical output unchanged. Maintainer release
tooling binds the CI-artifact download more tightly to the signed tag and its
recorded ceremony anchor.

Details: [docs/releases/v0.1.1.md](docs/releases/v0.1.1.md).

## [0.1.0] - 2026-11-12

First release: a single Go executable that writes RFC 8785 (JCS) canonical
JSON, `sha256:` digests and golden vector records from JSON, YAML 1.2 Core or
NDJSON input, with no separately installed runtime, network calls or state.

- `canondocs jcs` with `--check`, `--digest` and `--vector`; `--ndjson-array
  [--head N]` prefix cuts; `--sort-set` canonical sets; fail-closed YAML
  projection (`--allow-merge-keys` to apply `<<`); input limits.
- `canondocs info`, `canondocs version [--json]` and `canondocs doctor`.
- Signed release tag and checksum manifests; Homebrew tap, Scoop bucket and
  `go install` distribution.

Details: [docs/releases/v0.1.0.md](docs/releases/v0.1.0.md).
