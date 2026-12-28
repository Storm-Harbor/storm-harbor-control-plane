# Roadmap

The [platform contract](architecture/platform-contract.md) defines the accepted direction. Go 1.26.x is the runtime baseline; technical documentation stays in English. No production recovery engine, cloud adapter, extension registry or Kubernetes Operator exists yet.

The [complete control-plane plan and checklists](SPECS-CONTROL-PLANE.md) breaks this roadmap into implementation/adoption stages with prerequisites and acceptance gates.

| Milestone | Verifiable outcome | Current state |
| --- | --- | --- |
| M0: public foundations | website, English docs, schema/mock checks, clear status and community policies | website and English docs published; safe simulations available |
| M1: Go declarative core | versioned provider-neutral resources, schema validation, Go SDK/CLI and configuration migration | offline library and CLI alpha released; migration/engine still planned |
| M2: private onboarding and inventory | organization/project isolation, configurable identity, authorized private sources and dependency graph | planned |
| M3: adapters and human-directed AI | capability/version registry; independent cloud adapters; Maya-default, customer-selectable AI/RAG/CLI for analysis, journeys, tests and recovery assistance | planned; AI is a central workstream, activation is opt-in and decisions remain human |
| M4: extensions and Kubernetes | custom kinds/Go controllers, admission/versioning, native CRDs and Operator | planned |
| M5: isolated recovery | disposable targets, verified restore, cleanup under partial failure and independent evidence | planned |
| M6: authorized real recovery | immutable approvals, ephemeral access, deterministic execution, kill switch and runbooks | planned, private commercial implementation only |
| M7: validated multicloud mappings | supported source/target combinations across AWS, Azure, DigitalOcean, OCI and GCP | planned |

## First integrated rehearsal

[Journey #83](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/83) brings the first human decision forward, before M5 infrastructure. The [checkout tabletop](getting-started/checkout-rehearsal.md) combines a preventive [cyber resilience review](SPECS-CYBER-RESILIENCE.md) with a continuity exercise. A local simulator checks input age. The owner reviews both verdicts and decides how to respond. Keep the session and any retest separate from measured restore drills.

Use the debrief to refine versioned evidence and verdict contracts, then implement deterministic evaluation in Go. Harbor Lens can consume the reviewed results once qualified. M5 will support continuity and DR, cyber resilience or [both in one exercise](SPECS-INTEGRATED-RECOVERY.md). A mandatory security failure blocks a positive recommendation even when business targets pass.

## Delivery boundaries

The [edition boundaries](architecture/editions-and-governance.md) apply across milestones. Free execution ends with isolated exercises. Common policies can be reviewed and verified locally. Managed corporate oversight, live incident assistance and operational recovery are private commercial capabilities.

Cloud independence and multicloud topology belong in M1 contracts. M7 proves concrete cross-cloud combinations; earlier adapters must not require a GCP-shaped core. Managed-service portability is explicit and tested rather than inferred from provider names.

## Follow current construction

[Getting Started](getting-started/index.md) is the adoption entry point. [Journey #3](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/3) and [Epic #4](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/4) track the first slice: accepted App/runners/vault/target architecture, adoption documentation and the [Go producer #1](https://github.com/Storm-Harbor/storm-lib-recovery-contracts/issues/1). GitHub owns live issue/PR status. This slice does not install the App, execute workflows against cloud resources or perform real recovery.

The initial producer and offline CLI have passed manual merge, master validation and immutable publication. The next core stages are the customer-owned private recovery repository, GitHub App authentication/onboarding, runner/vault integration and a GCP adapter with safe sandbox acceptance. In parallel, the [human-directed AI workstream](architecture/ai-providers.md) starts with opt-in repository analysis and human-reviewed manifest/journey proposals, using Maya by default or a conforming customer choice after identity/data-policy gates. Test, gap and recovery assistance follow their deterministic contract dependencies. A human always decides and approves the exact execution plan, including emergencies. Infrastructure bootstrap and retained restore/cutover remain separately authorized phases. Documentation and examples evolve with each delivered contract.

Each private recovery repository may also publish an optional [dashboard](getting-started/recovery-dashboard.md) with run history, gap-analysis checklists, phase outcomes and dependency/journey diagrams. Stage 08A follows the scoped reporting/evidence contracts and verifies actual website privacy; it does not wait for the full operational console. Authoritative historical evidence remains outside the failure domain.

## Migration work

- Preserve existing Node simulation fixtures until Go equivalents demonstrate behavior and guardrail parity.
- Replace the GCP-specific configuration through a new version with migration fixtures, not an expanded provider enum alone.
- Replace the current Next.js authentication/BFF runtime with a Go boundary that supports configurable identity and preserves secure session behavior.
- Keep public website generation separate from application runtimes and exclude private/authenticated routes from Pages artifacts.
- Introduce cloud integrations independently with an honest discovery/simulation/recovery support matrix.

## Criteria for leaving mock mode

- reviewed threat model and organization/project isolation tests;
- proven cleanup, cancellation and idempotency during partial failure;
- tested quotas, budget and kill switch;
- minimum permissions and secret references documented for each provider/phase;
- control plane, identity and evidence available outside the modeled failure domains;
- verified source-to-target data, network and service compatibility;
- approved incident/rollback runbooks and measured restore objectives;
- at least three consecutive isolated exercises meeting their defined objectives.

## Community and sustainability

Prepare [sponsorship](community/sponsorship.md) using verified payment destinations, and maintain [CNCF readiness](community/cncf-readiness.md) with actual implementation/adoption evidence. These tracks do not imply active payments, CNCF acceptance or production support.

## Harbor Lens

The [Harbor Lens plan](SPECS-HARBOR-LENS.md) records our own separate frontend, synthetic sandbox, future read-only observation, Harbor groups and independently approved operations. [Journey #16](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/16) starts with specification and synthetic UI. Core Go producers remain here; the product website stays in its existing repository.
