# The YAML + JSON Canonical Digest Pair

Give a YAML or JSON configuration file (policy, manifest, role definition) a
stable SHA-256 digest you can sign and compare, with one command or a few lines
of library code and no C code underneath.

```text
YAML 1.2.2 Core Schema -> RFC 7493 I-JSON (yamlprims) -> RFC 8785 JCS (canonprims) -> SHA-256
```

## Three pieces, two leaves

| Component | Role | Current release | Links |
| --- | --- | --- | --- |
| **[yamlprims](https://github.com/3leaps/yamlprims)** | YAML 1.2.2 Core Schema loader and I-JSON (RFC 7493) projector (`EncodeIJSONWith`) | `v0.4.0` (spec `1.9`) | Rust (`yamlprims`), Go (`github.com/3leaps/yamlprims/yaml`), Python (`yamlprims`), npm (`@3leaps/yamlprims`, WASM-backed at `0.4.0`) |
| **[canonprims](https://github.com/3leaps/canonprims)** | RFC 8785 JSON Canonicalization Scheme (`jcs/rfc8785`) and SHA-256 digests | `v0.2.1` | Rust (`canonprims-core`, `canonprims-json`), Go (`github.com/3leaps/canonprims/canon`), pure Python (`canonprims`), native TypeScript (`@3leaps/canonprims`) |
| **[canondocs](https://github.com/3leaps/canondocs)** | Single-binary CLI composing `yamlprims` + `canonprims` for JSON, YAML, and NDJSON | `v0.2.0` | Homebrew (`3leaps/tap/canondocs`), Scoop (`3leaps/scoop-bucket`), `go install`, signed GitHub release binaries |

`yamlprims` and `canonprims` stay independent leaf primitives with no dependency
on each other: JSON-only callers never pull a YAML parser, and YAML callers who
do not need RFC 8785 never pull a canonicalizer. `canondocs` composes both for
command-line and CI workflows.

## Quick start

### Command line (`canondocs v0.2.0`)

Given `policy.yaml`:

```yaml
version: 1
policy:
  retries: 3
  enabled: true
  name: "default"
```

```sh
canondocs jcs --digest policy.yaml
# sha256:0b134816dc57f19276edc84cb2afc639115b5384e37e3f74ad072179b0d314cc

# Golden vector record (canonical JSON bytes, byte length, digest, scheme):
canondocs jcs --vector policy.yaml

# Multi-document YAML bundle (opt-in; single-document refusal is the default):
canondocs jcs --multi-doc=array --digest bundle.yaml
canondocs jcs --multi-doc=ndjson bundle.yaml

# Record the exact rules and library pins alongside long-lived digests:
canondocs info
```

### Library composition (`yamlprims` + `canonprims`)

See [canonprims `docs/guides/yaml-config-digest.md`](https://github.com/3leaps/canonprims/blob/main/docs/guides/yaml-config-digest.md)
for the complete Go (`github.com/3leaps/yamlprims v0.4.0` +
`github.com/3leaps/canonprims v0.2.1`) recipe and error-mapping table, verified
against all 75 conformance vectors in
[`testdata/yaml-jcs-rfc8785-v0`](../../testdata/yaml-jcs-rfc8785-v0).

Both libraries already expose matching `digest` / I-JSON entry points in Rust,
Python, and TypeScript; additional language recipes are added to the guide as
each pair is cross-checked against the same 75 vectors.

## Fail-closed domain

Neither stage repairs or guesses ambiguous input:

- **Single document by default:** empty or comment-only streams
  (`empty_stream`) are refused in every mode. Multi-document streams
  (`multi_document_stream`) are refused by default unless a multi-document mode
  (`--multi-doc=array` or `--multi-doc=ndjson`) is explicitly selected.
- **String keys, no duplicates:** non-string mapping keys (`non_string_key`) and
  repeated keys (`duplicate_key`) are refused.
- **Safe numbers:** `.nan`, `.inf`, `-.inf`, and overflowing floats
  (`non_finite_number`) and integers outside `-(2^53-1)..2^53-1`
  (`integer_outside_ijson`) are refused so distinct YAML integers never collide.
- **Core Schema only:** non-Core tags (`unsupported_tag`) and `<<` merge keys
  (`merge_key_rejected`, opt-in via `--allow-merge-keys` / `MergeKeysApply`) are
  refused.
- **Bounded budgets:** Unicode noncharacters (`noncharacter`), invalid UTF-8
  (`invalid_utf8`), and input, depth, mapping-member, alias-expansion, and
  I-JSON output-byte limits (`too_deep`, `too_large`) fail closed.

## Digest stability

A digest depends on the YAML 1.2.2 Core Schema loading rules, the I-JSON
projection, and RFC 8785 canonicalization. Any specification-level fix in
`yamlprims` or `canonprims` that changes a loaded value changes the resulting
digest and is called out explicitly in the release notes with before/after
examples. Record `canondocs info` (or the pinned `yamlprims` and `canonprims`
versions) alongside long-lived digests.
