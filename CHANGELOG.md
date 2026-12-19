# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the project uses
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.2.0] - 2026-12-19

### Added

- Opt-in multi-document YAML stream support: `canondocs jcs --multi-doc=ndjson`
  emits one LF-terminated RFC 8785 canonical JSON line per document, and
  `canondocs jcs --multi-doc=array` wraps all documents in one canonical JSON
  array (combinable with `--digest`, `--vector` and `--sort-set`). Default
  single-document refusal (`multi_document_stream`) is unchanged.
- `canondocs info` (and `canondocs version --json`) now reports
  `yamlprims_spec` (`1.9`) and `pins` (`canonprims` and `yamlprims` module
  versions) so any digest can be tied to the exact rules that produced it.
- `README.md` adds a "Digest stability" section covering the pipeline,
  fail-closed refusals, and how spec-level value fixes are communicated.
- `SECURITY.md` documenting supported versions, private vulnerability
  reporting, advisories, and resource limits.

### Changed

- Updates `github.com/3leaps/yamlprims` from v0.3.1 to v0.4.0 (specification
  revision 1.9). **Digest-changing inputs vs. v0.1.x:** under `yamlprims`
  v0.4.0 (YAML 1.2.2 [165]/[171], `spec-v1.9 §7.2`), a literal or folded block
  scalar whose last content line or blank trailing line ends at end of input
  with no final line break no longer gains a synthetic trailing line feed:
  - `k: |\n  x` (no trailing LF): v0.1.x produced `{"k":"x\n"}`; v0.2.0
    produces `{"k":"x"}`.
  - `k: |\n  x\n   ` (no trailing LF): v0.1.x produced `{"k":"x\n \n"}`;
    v0.2.0 produces `{"k":"x\n "}`.
  - `k: |+\n   ` (no trailing LF): v0.1.x produced `{"k":"\n"}`; v0.2.0
    produces `{"k":""}`.
  Block scalars terminated by a line break and strip-chomped block scalars are
  unchanged. All 75 conformance vectors in `testdata/yaml-jcs-rfc8785-v0` are
  unchanged.
- Replaces the local recursive YAML-to-JSON walker in `internal/yamljcs` with
  `yamlprims`' iterative `yaml.EncodeIJSONWith`, enforcing node and output-byte
  ceilings against alias amplification through a single I-JSON projection
  implementation.
- Release tooling: `make release-push-tag` (`scripts/release-verify-remote-tag.sh`)
  now prints `export CANONDOCS_EXPECTED_TAG_OBJECT=...` and
  `export CANONDOCS_EXPECTED_COMMIT=...` lines for `make release-record-anchor`.

## [0.1.2] - 2026-12-19

### Security

- Updates `github.com/3leaps/yamlprims` from v0.2.1 to v0.3.1, resolving
  [GHSA-5v8m-gxw9-c82j](https://github.com/3leaps/yamlprims/security/advisories/GHSA-5v8m-gxw9-c82j)
  (non-termination when loading a block scalar indented 14 or more columns that
  ends inside indentation).

### Changed

- `github.com/3leaps/canonprims` is now v0.2.0 (was v0.1.5). Canonical output,
  digests, vectors, refusals and exit codes are unchanged across the
  conformance suite.

### Fixed

- Release tooling: the CI-artifact download no longer asks GitHub to filter
  release runs by status, which could omit a run that had just completed; the
  run's success is still checked before selection.

## [0.1.1] - 2026-11-13

### Changed

- `github.com/3leaps/yamlprims` is now v0.2.1 (was v0.1.1). The YAML loader
  canondocs uses behaves the same; canonical output is unchanged.
- Release tooling: the CI-artifact download requires the recorded ceremony
  anchor (absolute path outside the repository, no symlink, exact tag, object
  and commit bytes); without a named run it selects the single successful
  push-triggered release run for the tag at the tagged commit and refuses
  ambiguous, incomplete or malformed run listings; it reads only
  `CANONDOCS_RELEASE_RUN_ID` and `CANONDOCS_RELEASE_RUN_ATTEMPT` and refuses
  when an unprefixed `RELEASE_RUN_ID` or `RELEASE_RUN_ATTEMPT` is set.
- Release checklist: the Homebrew formula shape the tap accepts; the
  tag-protection check documents its three tag patterns.

## [0.1.0] - 2026-11-12

### Added

- `canondocs jcs`: RFC 8785 canonical bytes, `--digest` and `--vector` for
  JSON, YAML and NDJSON input; `--check` for JSON input; `--ndjson-array` /
  `--head` prefix cuts; `--sort-set` canonical sets; `--allow-merge-keys`;
  input limits.
- YAML to I-JSON projection with six fail-closed rules and conformance
  vectors in `testdata/yaml-jcs-rfc8785-v0`.
- `canondocs info`, `canondocs version [--json]` and `canondocs doctor`.
- Release tooling: read-only, digest-pinned CI and tag workflows; signed
  checksum manifests; tagged-commit public-key staging; published-release and
  Homebrew/Scoop/Go-proxy registry verification; each with a test suite.

[Unreleased]: https://github.com/3leaps/canondocs/compare/v0.2.0...HEAD
[0.2.0]: https://github.com/3leaps/canondocs/releases/tag/v0.2.0
[0.1.2]: https://github.com/3leaps/canondocs/releases/tag/v0.1.2
[0.1.1]: https://github.com/3leaps/canondocs/releases/tag/v0.1.1
[0.1.0]: https://github.com/3leaps/canondocs/releases/tag/v0.1.0
