# Offline Go CLI

**Storm CLI v0.1.0-alpha.1 is published as an immutable prerelease.** The first CLI is tracked by [delivery #14](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/14) and [adoption documentation #13](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/13), under [Journey #11](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/11) and [Epic #12](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/12). Use the [release/verification guide](../operations/releases.md) before executing a downloaded package. Source builds and temporary CI artifacts remain distinct from that release.

The primary repository is `storm-harbor-control-plane` and the executable is `storm`. The published CLI alpha consumes recovery contracts `v0.1.0-alpha.1`. Source builds with `storm digest` consume the immutable normalization producer `v0.1.0-alpha.2`.

## Install the verified alpha

The [v0.1.0-alpha.1 release](https://github.com/Storm-Harbor/storm-harbor-control-plane/releases/tag/v0.1.0-alpha.1) contains three qualified native packages:

| Platform | Archive |
| --- | --- |
| Linux amd64 | `storm_v0.1.0-alpha.1_linux_amd64.tar.gz` |
| macOS arm64 | `storm_v0.1.0-alpha.1_darwin_arm64.tar.gz` |
| Windows amd64 | `storm_v0.1.0-alpha.1_windows_amd64.zip` |

Each has a corresponding `.sigstore.jsonl` bundle. `SHA256SUMS` covers all three
archives and all three bundles. Follow [Verify before use](../operations/releases.md#verify-before-use)
with GitHub CLI 2.x >=2.93 to verify release/asset integrity, checksums and exact
source/workflow provenance, then extract the archive to a directory you control.
Release source is `8ccd823b207612c6d0f311a53fac46548aa320ff`; `storm version --output json`
must report that revision and `v0.1.0-alpha.1`. On Windows use `storm.exe`.
Other architectures are not claimed as published release targets; a reviewed
source build follows the next section.

Download the [exercise](https://github.com/Storm-Harbor/storm-harbor-control-plane/blob/v0.1.0-alpha.1/examples/exercise.yaml)
or [restore](https://github.com/Storm-Harbor/storm-harbor-control-plane/blob/v0.1.0-alpha.1/examples/restore.yaml)
fixture from the same immutable tag. Run the validation commands below from a
directory containing those files under `examples/`, or select their local path.
Validation requires no cloud, vault or product login and performs no recovery.

## Build reviewed source

Use Go **1.26.11**, review the owning PR/revision and build from this repository:

```sh
go build -trimpath -o storm ./cmd/storm
./storm version
./storm help
```

On Windows choose `-o storm.exe` and run `./storm.exe`. Default build metadata is `dev`/`unknown`; CI records the exact source revision separately. Candidate workflow artifacts are temporary CI outputs, not signed immutable releases. Only claim a supported platform after native executable acceptance. Cross-compilation alone is insufficient.

## Validate a synthetic declaration

```sh
./storm validate --file examples/exercise.yaml \
  --organization org-example --project project-example

./storm validate --file examples/restore.yaml \
  --organization org-example --project project-example --output json
```

Both examples use the [published YAML contract](yaml.md). All three input flags are required. Choose the expected organization/project independently of the file; copying scope from YAML only proves self-consistency. Even an independently selected **local expectation is not authenticated identity, membership or online authorization**. The CLI makes no cloud, vault, GitHub or AI request and does not write configuration or execute recovery.

Only a regular input file is accepted. Symbolic links as input files, directories, special files and stdin are unsupported. The read limit is **64 KiB**, with the producer's strict depth/type/field rules. The operation has a five-second deadline; interruption cancels the caller's wait. A stalled filesystem operation cannot be forcibly interrupted portably, so the worker may remain blocked until the OS returns or the process exits; this CLI is not a persistent file-processing service.

Flags support `--flag value` and `--flag=value`. Unknown or duplicate flags, positional extras and unsupported commands fail safely. There is no `plan`, `run`, `resume`, `cancel` or secret-management command in this slice.

## Compare declared configuration intent

Build the CLI from reviewed source to use the `digest` command introduced in [delivery #52](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/52). Installation instructions above refer to the published validation-only `v0.1.0-alpha.1` binary.

```sh
./storm digest --file examples/exercise.yaml \
  --organization org-example --project project-example --output json
```

The command uses the same strict file, expected scope and decoding checks as `validate`. It returns `configurationDigest` with `normalizationVersion`, `configurationApiVersion`, `kind`, `algorithm` and `digest`. Store and compare those fields together. Equivalent declarations produce the same digest even when comments, formatting or mapping-key order change. A change to a declared value such as exercise expiry changes the digest. [Published normalization contract](https://github.com/Storm-Harbor/storm-lib-recovery-contracts/blob/v0.1.0-alpha.2/docs/configuration-normalization-v1alpha1.md)

The digest covers declared configuration and scope. Planned execution will also bind the policy, resolved targets and inputs, workflow or controller versions and recovery point under its own approval contract. Treat digests as correlatable metadata and apply the project's disclosure policy.

## Structured results

`--output json` selects `cli.stormharbor.io/v1alpha1`. Success goes to stdout, and errors go to stderr with a nonzero exit code. Successful `validate` reports contain `command`, `status`, `boundary`, `configurationApiVersion` and `inputSHA256`. The result omits supplied names, scope IDs, secret aliases, paths and document contents.

`inputSHA256` hashes **exact input bytes**. Formatting or comments change it. It is not canonical semantic normalization, an approved-plan digest, an authentication proof or permission to disclose the input.

Errors expose only a stable code, module, category, localization key and allowlisted safe arguments. Recovery-contract violations retain the producer's `contracts.*` keys. CLI boundary errors use `cli.*` keys. Human-readable presentation is English in this first technical CLI; no locale selector is implemented. A `SCOPE_MISMATCH` category describes a local comparison, not an authoritative access-control decision. Parser excerpts, raw OS errors and supplied flag/file values are not echoed.

| Exit | Meaning |
| --- | --- |
| `0` | Valid against local expectation, version or help |
| `2` | Invalid configuration/scope or oversized document |
| `3` | Unreadable or unsupported input file |
| `64` | Unsupported command or invalid arguments |
| `70` | Safely handled unexpected internal failure |
| `74` | Output could not be written |
| `124` | Validation deadline expired |
| `130` | Operation interrupted/cancelled |

## Qualification and next steps

`make check-go` checks formatting, vet, one combined race/statement-coverage run, actual executable scenarios, build and module integrity. The coverage threshold is 97% of native statements; independent branch/line measurements are not claimed. CI runs native executable acceptance on Linux, macOS and Windows, and qualifies only the actual OS/architecture observed in those jobs. Artifacts include build metadata and the source revision; immutable release checksums, signed provenance and installation are separate publication gates.

The published alpha passed native executable acceptance, signing, immutable release verification and public-asset checks. Its Linux package also passed independent downloaded-package execution with network disabled. Release of a binary containing `storm digest` follows the same qualification process. The GitHub App, opt-in agent adapters, external bindings, orchestration, dashboards and live exercises follow their delivery stages in the [master plan](../SPECS-CONTROL-PLANE.md).
