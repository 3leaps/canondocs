# Release Notes

The latest three releases, newest first. The complete history is in
[CHANGELOG.md](CHANGELOG.md); the notes for each release are in
[docs/releases/](docs/releases/).

---

## [0.2.0] - 2026-12-19

Minor release: updates `github.com/3leaps/yamlprims` to v0.4.0 (spec revision
1.9), replaces the local YAML-to-JSON walker with `yamlprims`' iterative
`EncodeIJSONWith`, adds opt-in `--multi-doc=ndjson|array` for multi-document
YAML bundles, reports `yamlprims_spec` and both library pins in
`canondocs info`, and adds a Digest stability section to `README.md` plus
`SECURITY.md`.

**Digest change vs. v0.1.x:** YAML files whose last line is a clip- or
keep-chomped block scalar with no final line break no longer gain a synthetic
trailing LF (for example `k: |\n  x` without trailing LF now canonicalizes to
`{"k":"x"}` instead of `{"k":"x\n"}`). Block scalars ending with a newline are
unchanged.

Details: [docs/releases/v0.2.0.md](docs/releases/v0.2.0.md).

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
