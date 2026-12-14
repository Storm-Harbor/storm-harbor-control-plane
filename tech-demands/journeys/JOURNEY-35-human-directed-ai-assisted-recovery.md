# Journey 35 — Human-directed AI-assisted recovery

Owner-approved direction: 2026-12-14. Native lifecycle: [Journey #35](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/35). GitHub owns status, assignments and descendants; this document preserves the product contract.

AI is a central Storm Harbor product pillar. Maya is the default integration; customers can explicitly choose another conforming agent/provider or disable AI. After organization/project opt-in, it assists authorized repository analysis, recovery manifest/journey creation, exercise/test design, gap analysis and recovery. Knowledge, sources, tools, egress and secrets retain their independently enforced private boundaries.

Maya is proprietary and closed source. Its integration uses an authorized versioned API/contract with separate access/license terms. Its code, private libraries, corpora and model assets do not enter Storm Harbor's open-source distribution. Adapter/client distribution rights require review before adoption; no private source or Maya account is required for deterministic recovery.

Human interaction and validation always exist. A human accepts, corrects or rejects proposals and approves the exact test/recovery plan, target and limits. AI cannot approve itself, amend authority or decide an emergency action. Material changes, expiry or revocation require a renewed human decision. Deterministic execution remains available without AI.

Storm Harbor owns its neutral task/proposal port, product scope, human decisions, plans, execution and evidence. Maya's independent owner supplies versioned intelligence capabilities; reuse the existing Storm Harbor context and review the mapping before adopting a published producer. Do not copy private source, corpora or internal identity dependencies into this product.

[Epic #36](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/36) starts with documentation delivery [#37](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/37). See [SPECS](../../docs/SPECS-CONTROL-PLANE.md) and [AI contract](../../docs/architecture/ai-providers.md). Runtime task/decision contracts, per-adapter acceptance, trusted scope and execution are separate owning deliveries; the initial four-hour estimate covers documentation/synchronization only. No model call, source ingestion, service activation or recovery is performed by that delivery.
