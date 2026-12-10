# Epic 12 — Offline CLI and adoption guide

Completed: **2026-12-10T14:19:58Z**, after all native descendants and release/acceptance gates completed.

Native owner: [Epic #12](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/12). Parent: [Journey #11](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/11), [durable record](../journeys/DONE-JOURNEY-11-offline-recovery-configuration-validation.md). GitHub owns current lifecycle and linked PR evidence.

## Deliveries and estimate

| Native leaf | Acceptance | Focused hours |
| --- | --- | --- |
| [Core CLI #14](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/14) | Version/help, bounded regular-file validation, local expected scope, safe output/exit behavior, raw input fingerprint, executable tests, module/CI/platform and release gates | 16 |
| [Adoption docs #13](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/13) | Exact candidate usage, current-versus-published boundary, error/exit reference, native records, strict documentation and navigation acceptance | 4 |
| [Shared producer #6](https://github.com/Storm-Harbor/storm-lib-recovery-contracts/issues/6) | Versioned semantic normalization/digests, frozen projection/golden vectors, safe scope boundaries, immutable module publication and independent verification | 8 |

Pure umbrella total: 28 hours; no implementation overhead or external waiting is counted again. The initial CLI/docs leaves belong to the primary control-plane repository following the owner's 2026-11-13 decision. The additional shared producer remains in its existing contract owner. The originally created CLI issue was transferred with its native identity/history and project linkage; the unused auxiliary repository was archived without runtime code.

## Integration and exit

Consume immutable `storm-lib-recovery-contracts v0.1.0-alpha.1`; never use a local `replace`, producer source import or moving branch. Configuration semantics stay in that producer. CLI report/output is a presentation contract and grants no authority. No agent is mandatory; future opt-in Copilot/Codex/Claude Code/private-agent analysis uses scoped proposals and separate gates.

User manual integration/promotion, accepted master checks, actual executable/platform evidence, immutable binary release integrity/provenance and published English adoption guidance completed before native closure. [CLI v0.1.0-alpha.1](https://github.com/Storm-Harbor/storm-harbor-control-plane/releases/tag/v0.1.0-alpha.1) has qualified Linux amd64/macOS arm64/Windows amd64 packages, seven verified public assets and independent Linux execution acceptance. [Producer v0.1.0-alpha.2](https://github.com/Storm-Harbor/storm-lib-recovery-contracts/releases/tag/v0.1.0-alpha.2) has verified immutable publication, Go proxy/checksum origin and an independent downloaded consumer probe. Native GitHub checkpoints retain exact revisions/run evidence; branch/line coverage remains unmeasured. Refreshed release-status wording and durable completion records follow their ordinary documentation merge/promotion gates. No recovery executor or private adopter repository was created.
