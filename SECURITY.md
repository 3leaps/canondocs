# Security

## Supported versions

`canondocs` is pre-1.0. Security fixes ship as a patch release of the latest
minor release line only; earlier minor lines are not patched. Upgrade to the
latest release to receive fixes.

This policy covers every artifact built from this repository:

- the `canondocs` CLI release binaries (GitHub Releases, Homebrew and Scoop);
- the Go module `github.com/3leaps/canondocs`.

## Reporting a vulnerability

Report suspected vulnerabilities privately to
[security@3leaps.net](mailto:security@3leaps.net), not in a public issue.
Include the affected version, the command and flags used, and a minimal
synthetic reproduction when you have one. Do not send credentials or private
configuration.

We aim to acknowledge a report within five business days and to agree on a fix
and disclosure timeline with you. Please keep the details private until a fixed
release is published.

Examples of what to report privately:

- a crash, panic or abort on any input;
- an input that does not finish in time proportional to its size, or that uses
  memory beyond the configured limits;
- a way around release signature or checksum verification.

## Advisories

When a fix is released, we publish a GitHub security advisory for
`3leaps/canondocs` (and cite any upstream `canonprims` or `yamlprims` advisory
when applicable). The release notes describe the fix without reproduction
inputs.

## Resource limits

`canondocs` enforces finite limits on input bytes (`--max-bytes`), nesting
depth (`--max-depth`), object/mapping entries (`--max-object-members`), string
bytes (`--max-string-bytes`), and `yamlprims` node, alias, document and
I-JSON output budgets. None of these limits is a wall-clock time limit. When
running `canondocs` on untrusted input, also apply a caller deadline.

See [docs/security/README.md](docs/security/README.md) for release signing and
verification.
