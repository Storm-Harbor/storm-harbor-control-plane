# Journey 11 — Offline recovery configuration validation

Completed: **2026-12-10T14:19:58Z**, after all native descendants and release/acceptance gates completed.

Native owner: [Journey #11](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/11). GitHub owns lifecycle, assignees, project fields, native relationships and exact validation checkpoints. Estimate: 28 focused hours, summed from its direct Epic without duplicate overhead; external runner/review waiting is excluded.

## Outcome and boundaries

An organization maintainer can inspect the CLI version and validate a synthetic recovery declaration in a credential-free local/CI process. The explicit local expected scope is distinct from future authenticated membership and provider authorization. A valid document does not prove recovery readiness.

The primary implementation owner is `storm-harbor-control-plane`; sites and user-facing applications remain separate. The existing immutable recovery-contract module remains the semantic producer. This slice does not install a GitHub App, query cloud/vault/AI, create the private adopter repository, provision infrastructure, produce live evidence or restore a service. The shared semantic-digest producer is now published separately; CLI adoption and executable planning remain future deliveries.

## Hierarchy and acceptance

Direct child: [Epic #12](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/12), [durable record](../epics/DONE-EPIC-12-offline-cli-and-adoption-guide.md). It owns executable delivery #14 (16 hours), documentation #13 (4 hours) and shared normalization producer storm-lib-recovery-contracts#6 (8 hours).

Acceptance includes strict bounded input, scope/parser/lifecycle rejection, safe text/JSON and stable exit codes, cancellation and file/output failure handling, real executable acceptance, combined race/statement coverage ≥97%, format/vet/build/module checks, pinned CI, actual platform acceptance, English documentation, user manual merge and immutable binary publication with integrity/provenance qualification. Native statement coverage is not independent branch/line coverage.

## Completion evidence

Immutable [Storm CLI v0.1.0-alpha.1](https://github.com/Storm-Harbor/storm-harbor-control-plane/releases/tag/v0.1.0-alpha.1), source `8ccd823b207612c6d0f311a53fac46548aa320ff`, passed all three native release jobs and independent archive/binary provenance, package/license, public-download and immutable-release/asset checks. The Linux package additionally passed nine executable scenarios plus help in network-disabled Docker without credentials. Published English adoption/verification guidance remains linked from Getting Started; refreshed release-status/checklist wording is tracked separately.

Immutable [recovery-contracts v0.1.0-alpha.2](https://github.com/Storm-Harbor/storm-lib-recovery-contracts/releases/tag/v0.1.0-alpha.2), source `701798e5e96af77438b5f89329dd458133e0424d`, passed 97.7% combined race/statement coverage, golden-vector/scope/concurrency/non-mutation tests, immutable-release verification, public Go proxy/checksum-database checks and an independent downloaded-module probe. CLI v0.1.0-alpha.1 still uses the earlier producer and reports only raw-input fingerprints. Both releases preserve the offline/non-execution boundary. GitHub records the exact runs and completed native child hierarchy.
