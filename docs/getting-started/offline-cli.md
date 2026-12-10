# Offline Go CLI

**Storm CLI v0.1.0-alpha.1 is published as an immutable prerelease.** The first CLI is tracked by [delivery #14](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/14) and [adoption documentation #13](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/13), under [Journey #11](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/11) and [Epic #12](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/12). Use the [release/verification guide](../operations/releases.md) before executing a downloaded package. Source builds and temporary CI artifacts remain distinct from that release.

The primary repository is `storm-harbor-control-plane`; the executable is `storm`. It consumes immutable `storm-lib-recovery-contracts v0.1.0-alpha.1` without copying its source. Product website and future monitoring application remain separate.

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

## Structured results

`--output json` selects `cli.stormharbor.io/v1alpha1`. Success goes to stdout; errors go to stderr with a nonzero exit code. The success envelope contains `command`, `status`, `boundary`, `configurationApiVersion` and `inputSHA256`. It omits supplied names, scope IDs, secret aliases, paths and document contents.

`inputSHA256` hashes **exact input bytes**. Formatting or comments change it. It is not canonical semantic normalization, an approved-plan digest, an authentication proof or permission to disclose the input.

The shared [configuration-normalization producer](https://github.com/Storm-Harbor/storm-lib-recovery-contracts/releases/tag/v0.1.0-alpha.2) is now published separately. Its [versioned contract](https://github.com/Storm-Harbor/storm-lib-recovery-contracts/blob/v0.1.0-alpha.2/docs/configuration-normalization-v1alpha1.md) gives equivalent strictly decoded YAML the same digest, while binding declared intent/scope and preserving caller data. The result carries normalization/schema/kind/algorithm metadata and does not resolve secret values or return the canonical document. It remains correlatable metadata, not anonymization or approval. **The current CLI still consumes v0.1.0-alpha.1 and exposes only the raw fingerprint**; adoption of the new module/API requires a separate reviewed consumer change. Future approved-plan identity must also bind its independently versioned policy, workflow/controller and resolved-input contracts.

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

The published alpha passed native executable acceptance, signing, immutable release verification and public-asset checks. Its Linux package also passed independent downloaded-package execution with network disabled. The approved private customer recovery repository and credential-free validation workflow can now be prepared as the next adoption stage; they are not created by this release. Semantic-digest CLI adoption, the GitHub App, opt-in agent adapters, external bindings, orchestration, dashboards and live exercises remain separate deliveries in the [master plan](../SPECS-CONTROL-PLANE.md).
