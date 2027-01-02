# Storm Harbor Control Plane — Plan and checklist

This is the implementation and adoption plan for Storm Harbor. It connects the product decisions, delivery stages, security boundaries and acceptance checklists so maintainers and adopters can follow the work from configuration validation to verified recovery.

**Initial evidence baseline: 2026-11-12; publication/reference update: 2026-12-13.** A checked item means the stated outcome has supporting evidence. An unchecked item is required or planned work, not an available capability. GitHub issues, native parent/sub-issue relationships, linked PRs and releases remain authoritative for live status; this document is an acceptance ledger, not a second project board. Update a checkbox only with its owning issue and concrete validation/publication evidence.

The current planning delivery is [documentation #9](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/9). The initial foundation is recorded by [Journey #3](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/3), [Epic #4](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/4), [adoption documentation #5](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/5) and [Go producer #1](https://github.com/Storm-Harbor/storm-lib-recovery-contracts/issues/1).

## 1. Product outcome and boundaries

An organization describes recovery intent in its own private repository. Storm Harbor validates that intent, discovers authorized state, builds a frozen plan, obtains the required approval and executes bounded recovery phases in the organization's permitted environment. It verifies service/data outcomes and retains evidence outside the failure domain.

- Organizations, projects, repositories, infrastructure and knowledge stay private by default.
- [Mandatory federated workload identity](architecture/github-execution.md#mandatory-workload-identity) applies to privileged GitHub Actions jobs, including read-only discovery. Every workflow acting as an App needs a matching native federation policy. No customer-supplied tokens, App keys or fallback credentials.
- GitHub holds reviewed desired state. Cloud APIs, Terraform state backends, backup stores, vaults and evidence stores retain authority over their own domains.
- The design is independent of cloud, identity provider, AI provider and a mandatory Kubernetes installation.
- AWS, Azure, DigitalOcean, Oracle Cloud Infrastructure and GCP are adapter targets. Cross-cloud recovery requires tested source-to-target compatibility.
- Go **1.26.x** is the runtime baseline for SDKs, CLIs, applications, APIs, agents and controllers. Browser assets/build tools and the existing transitional simulations have their documented boundaries.
- Recovery is a versioned YAML journey. User-defined resource kinds and controllers are part of the target design; native Kubernetes CRDs belong to the Kubernetes adapter.
- Each private recovery repository may have its own optional dashboard: run history, gap-analysis checklists, phase outcomes and dependency/journey diagrams using the Storm Harbor visual identity. Publication is a scoped projection of evidence, with independently verified audience and hosting controls.
- AI is a central product pillar for opt-in repository analysis, manifest/journey creation, test/exercise assistance, gap analysis and recovery assistance. Maya is the default integration; customers can explicitly choose another conforming agent/provider or disable AI. Activation remains a project decision and does not export its knowledge base.
- The exercise core is open source. Maya is proprietary and closed source. Keep its code outside the public distribution. Use only a separately authorized versioned API. Deterministic exercises require no Maya account or private source.
- A human always decides. People review AI proposals and approve the exact test/recovery plan, target and limits before execution. Maya and alternatives cannot approve their own proposals, change an approved plan or gain access to another project's knowledge. Material changes, expiry or revocation require a new human decision, including emergencies.
- Assisted onboarding imports selected Git declarations and explicitly authorized read-only infrastructure observations through a bounded temporary collector. It proposes manifests/journeys/tests with evidence and gaps; collection, proposal writing and recovery execution use separate identities and human decisions.
- Technical documentation is English. The public website maintains all configured locales, currently 25 language/regional options.

### Edition and ownership decision

The [edition decision](architecture/editions-and-governance.md) applies throughout this plan. The **free and open-source edition is for isolated exercises only**, including preparation, rehearsal, reporting and corrective retests. It supports centralized and departmental configurations with shared Git policies, local validation and mandatory security controls. A company can rehearse automatically while its own teams retain operational recovery.

Managed corporate governance and real incident assistance and execution have separate commercial responsibilities. Their implementations, tests, workflows, packaging and releases must remain private. Stage 11 is entirely commercial. Stages 04A, 05–10 and 12–16 follow the purpose of each operation. Public code may support isolated exercises, never a real incident. A trial requires its own access policy. No runtime capability is delivered by this decision.

The [25 December 2026 allowance decision](architecture/editions-and-governance.md#monthly-allowance-for-managed-exercises) gives each organization **1,000 free managed DR exercise minutes per month**, shared across departments, projects, journeys and repositories. More managed minutes in that month require a paid plan. Self-hosted open-source exercises remain independent. Metering and billing are planned.

### Business continuity references

- [BCI Good Practice Guidelines, Edition 7.0](https://www.thebci.org/certification-training/good-practice-guidelines.html) for business continuity practice. The publisher provides access to the full edition and a free Lite edition.
- [NQA's ISO 22301 implementation guide](https://www.nqa.com/en-gb/resources/knowledge-hub/A-Guide-to-Implementing-ISO-22301) for implementation planning. Use the [official ISO 22301:2019 standard page](https://www.iso.org/standard/22301) for the applicable requirements and amendments.

### Current implementation boundary

The public website, English documentation, safe simulations, [published synthetic Harbor Lens preview](https://lens.stormharbor.io), immutable offline validation CLI release and versioned configuration/digest library are delivered. The CLI validates files and computes semantic configuration digests offline. The GitHub App, recovery executor, live cloud/vault adapters, durable orchestrator, production recovery API and installable CRDs are future deliveries. A valid YAML document is not proof of authenticated membership, provider permission or recoverability. Signal Echo is the owner-selected independent reference workload. Its ongoing development does not establish an integrated recovery capability.

## 2. Stages and dependencies at a glance

Stages identify acceptance boundaries, not calendar promises. Independent work can proceed together when it does not consume an unpublished producer. Security, evidence, documentation and supply-chain controls begin with the first executable component and remain required throughout.

| Stage | Outcome | Prerequisites | Evidence baseline |
| --- | --- | --- | --- |
| 00 | Public foundations and engineering ownership | None | Delivered |
| 01 | Initial versioned Go configuration producer | 00 | Alpha released and verified |
| 02 | Offline Go CLI and immutable executable artifacts | 01 | [Storm CLI v0.1.0-alpha.2](https://github.com/Storm-Harbor/storm-harbor-control-plane/releases/tag/v0.1.0-alpha.2) ships offline validation and versioned configuration digests. [Verification and examples](getting-started/offline-cli.md) |
| 03 | Private adopter recovery repository and reviewed configuration | 02 | Adopter-specific readiness and acceptance are tracked privately |
| 04 | GitHub App installation, events and trusted product scope | 01; 03 for pilot onboarding | Planned |
| 04A | Opt-in repository analysis, manifest and journey proposals | 02–04; explicit human consent/model/data/tool-policy gates | Planned early AI onboarding; Maya default, customer-selected alternatives |
| 05 | Bounded workflow execution and runner/workload identity | 02, 04 | Planned |
| 06 | External bindings and secret resolution | 04, 05 | Planned |
| 07 | Read-only inventory, dependencies and readiness | 04–06 for protected sources | Planned |
| 08 | Policy, immutable planning and durable orchestration | 02, 04–07 | Planned |
| 08A | Optional repository recovery dashboard and historical reports | 03, 07–08; approved projection and publication audience | Planned; independent of the operational console |
| 09 | GCP target creation/reuse and infrastructure-owner integration | 05, 06, 08 | Design documented; adapter planned |
| 10 | Isolated end-to-end recovery exercise | 03–09 and independent evidence path | Planned |
| 11 | Authorized retained restore, cutover and emergency execution | 10 and approved incident controls | Private commercial implementation only, planned |
| 12 | Extensible resources, controllers and Kubernetes integration | Versioned admission/status/run contracts from 08; safe lifecycle evidence | Planned |
| 13 | Additional cloud adapters and tested multicloud mappings | 08–11 patterns; acceptance per provider/mapping | Planned |
| 14 | Human-directed AI assistance for tests, gaps and recovery | Trusted scope, human-decision and deterministic tool/run contracts from 04–08 | Planned central capability; deterministic recovery remains independent |
| 15 | Go operational APIs and qualified customer console | Published domain/run/evidence contracts; working workflows | Live APIs and operations planned. The synthetic [Harbor Lens preview](https://lens.stormharbor.io) is public |
| 16 | Operational qualification and supported releases | Cross-cutting controls from 02 onward; relevant completed capabilities | Planned production qualification |
| 17 | Community, funding and CNCF readiness | Independent of recovery execution | Foundations delivered; activation/submission separate |

The first usable execution milestone is a **bounded, isolated GCP exercise through a private adopter repository**. It does not require waiting for a console, AI integration or every cloud adapter. A retained real restore has additional gates and must not be inferred from a successful exercise.

Stage ranges refer to the numbered core stages. Letter-suffixed Stages 04A and 08A have their own acceptance boundaries and do not become prerequisites for deterministic recovery merely because they appear between core stages.

AI is a central product workstream, rather than a feature deferred until the end of the sequence. Stage 04A develops opt-in read-only repository analysis and human-reviewed manifest/journey proposals alongside identity/onboarding. Stages 07–10 define the deterministic discovery, plan, test and evidence contracts it assists. Stage 14 adds private retrieval and operational assistance when their published contracts exist. No AI stage removes a human decision gate or enables mutations implicitly.

### AI direction and synchronization — accepted 2026-12-14

Maya is the default intelligence integration. Customers retain agent/provider/model choice, private knowledge ownership and the ability to disable AI. A default is not opt-in, an entitlement, a model selection or permission to send data. The older GPT/`xhigh` preference is a separate task preset, subject to the selected integration's actual capabilities.

Maya's participation is proprietary, with its source remaining closed. Storm Harbor's open-source license does not apply to Maya's implementation. Keep the integration at an authorized API/contract boundary and review adapter/client licensing separately before distribution. Public planning and interoperability contracts never authorize copying or publishing Maya code, private libraries, knowledge or model assets.

The human operator can discuss findings, correct or reject a proposal, confirm missing inputs and approve the exact permitted operation. Execution is deterministic within that approval. A changed plan/target, expired approval or revoked access cannot be accepted by an AI agent on the operator's behalf. Emergency decisions also belong to an authorized human.

Storm Harbor owns the provider-neutral task/proposal port, product scope, human approval, plans, execution and evidence. Maya's independent owner supplies its versioned intelligence capabilities; the existing Storm Harbor context is reused. Both workstreams review the mapping and acceptance boundaries before a runtime consumer adopts a published producer. This records ownership synchronization, not completed integration. See the [AI contract and human gates](architecture/ai-providers.md), [Journey #35](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/35) and [Epic #36](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/36).

### Assisted onboarding — accepted 2026-12-14

The customer should review and complete an evidence-based starting journey rather than write every step manually. The approved flow is: select Git sources → approve infrastructure scope/collection window → collect with read-only temporary identity → correlate declared and observed evidence → admit eligible technical inputs → discuss proposals/gaps with Maya → human review and a private DR PR. Git-only discovery is useful and labels unobserved infrastructure unknown; GCP is the first planned live metadata adapter, followed by independently qualified clouds.

Maya receives neither credentials nor direct cloud access. It must not accept sensitive data across models (including local), tools, RAG, memory, logs or derivatives. Validate eligibility before any Maya admission; unknown classification denies, human consent cannot waive it, and pseudonyms do not establish anonymity. Sensitive input is never sent to a model for sanitization. Keep authentication/scope metadata, real bindings and sensitive evidence on the protected customer control plane; only reviewed non-sensitive technical/synthetic or validated anonymized extracts are eligible.

See the [onboarding guide](getting-started/assisted-onboarding.md). [Delivery #39](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/39) begins the internal Go producer for bounded requests and provenance/observation/gap records. It does not implement trusted identity/consent, content classification, provider calls, Maya integration or an import CLI command. Source publication and runtime qualification remain separate outcomes.

## 3. Ownership and contract evolution

| Owner | Existing responsibility |
| --- | --- |
| `storm-harbor-control-plane` | Primary public owner of the Go CLI, common GitHub integration, exercise orchestration, exercise APIs, adapters, controllers, documentation and simulations |
| Private commercial repositories | Managed governance and separate operational recovery assistance and execution, with independent build and access boundaries |
| `storm-lib-recovery-contracts` | Shared Go configuration semantics, strict YAML/schema validation, versioned semantic digests and typed errors |
| `storm-harbor-app` | Static multilingual product website and transitional application scaffold |
| `harbor-lens` | Separate operational frontend and synthetic sandbox; future scoped core API consumer |
| `.github` | Public profile, engineering guidance, contribution/security policies and delivery practices |
| Customer-owned private repository | Recovery declarations, reviewed policies/runbooks and authorized source references; never shared customer knowledge or secret values |

The 13 November 2026 decision places shared contracts, the GitHub App integration and Go exercise commands, APIs and adapters in `storm-harbor-control-plane`. Keep domain, application and adapter packages separate inside the repository. The website remains in `storm-harbor-app` and the public frontend in `harbor-lens`. The documentation publisher and immutable `storm-lib-recovery-contracts` dependency stay in place. The commercial components have separate private owners. Further extraction requires an explicit decision, an owning issue and published contracts before adoption.

### Independent reference workload — Signal Echo

On 2026-12-13 the owner selected [Signal Echo](https://github.com/Signal-Echo-Security/hub-signalecho) as an application for Storm Harbor examples and DR tests, explicitly preserving it as a separate project. Its [own specification](https://github.com/Signal-Echo-Security/hub-signalecho/blob/develop/SPECS-FULL-SIGNAL-ECHO.md) already assigns synthetic workload/restore checks to Signal Echo and recovery/evidence integration to Storm Harbor. Track the reference through [Journey #28](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/28), [readiness Epic #29](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/29) and [documentation #30](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/30).

| Owner | Reference responsibility | Authority retained |
| --- | --- | --- |
| Signal Echo | Application/API, portable deployment artifacts, synthetic fixtures and application-owned restore checks | Its repositories, roadmap, license/release decisions, languages, infrastructure and incident-data policy |
| Storm Harbor | Versioned YAML, trusted scope, external bindings, policy, deterministic planning/execution, provider adapters and evidence | Independent Go control plane and published contracts; authorization and recovery approval |
| Harbor Lens | Display approved inventory, diagrams, phase outcomes, gaps and recovery measurements | Scoped presentation; current demo remains synthetic until qualified live contracts exist |
| Adopter/workload deployment owner | Actual source/target, private recovery repository, provider rights, backup/key access and approval | Private accounts, secrets, knowledge, deployment bindings and disclosure policy |

Storm Harbor stays application- and cloud-agnostic. Signal Echo currently plans TypeScript/Node/React, PostgreSQL, Terraform and Kubernetes; this does not change Storm Harbor's Go1.26.x runtime baseline. Its application-owned identity and AI integrations remain workload dependencies and never become mandatory Storm Harbor services. This decision introduces no code copying, shared database, source fork or mandatory knowledge service.

**Readiness boundary.** Signal Echo is in development. Its initial public app is a frontend foundation, and the reviewed API and infrastructure baselines are scaffolds. The architecture below describes the agreed reference exercise. Qualify merged workloads, immutable artifacts and the workload's release and license decisions before distributing an executable reference.

#### Cross-cloud reference scenario

- **Ownership.** Signal Echo owns its cloud accounts, billing, workload identities, Terraform code and state. Its backup, key and evidence paths must remain accessible when the source cloud is unavailable. Storm Harbor's first GCP target remains an independent control-plane qualification.
- **Application and PostgreSQL.** Start with a single-node DigitalOcean Kubernetes source and qualify the reserve application on Azure Container Apps. Pin the same public Signal Echo image digest from Docker Hub on both sides. Store an encrypted, integrity-checked PostgreSQL logical backup outside DigitalOcean. The first restore target is Neon Free on AWS in Frankfurt, subject to eligibility, capacity and source/target engine, extension and schema compatibility. Verify that the Azure reserve can use the restored synthetic database. Treat source node loss as an explicit scenario. [DigitalOcean node pools](https://docs.digitalocean.com/products/kubernetes/how-to/add-node-pools/) · [Neon regions](https://neon.com/docs/introduction/regions)
- **NoSQL projection.** Use MongoDB with the same application driver, document schema, indexes and queries on AWS, Azure and the alternate GCP target. The AWS Atlas Free lab is the default. Approved Azure and GCP targets use separate Signal Echo-owned Atlas projects. Confirm eligible regions, capacity and engine compatibility before scheduling the exercise. Rebuild the projection in the selected MongoDB instance by replaying synthetic records from the restored PostgreSQL source of truth. Verify duplicate handling, repeated replay, document counts, business queries and a known projection checkpoint. Measure rebuild duration and lag alongside the PostgreSQL results. [Atlas Free limits and regional availability](https://www.mongodb.com/docs/atlas/reference/free-shared-limitations/)
- **Alternate GCP destination.** An approved exercise can select Cloud Run with the same pinned application image, Cloud SQL for PostgreSQL and GCP-backed Atlas Free. The Signal Echo Terraform candidate connects to a compatible existing Cloud SQL instance, including an eligible trial, or provisions a regular instance by explicit opt-in after cost review. It uses private GCS state and Secret Manager, with static NAT egress and `lab-gcp.signalecho.io` DNS-only as optional bindings. Review deployment and provider compatibility before scheduling. [Signal Echo architecture PR](https://github.com/Signal-Echo-Security/hub-signalecho/pull/15) · [Terraform candidate and mock plans](https://github.com/Signal-Echo-Security/signalecho-terraformer/pull/5)
- **DNS and rollback.** Use a stable HTTPS hostname for each exercise, with a DNS-only CNAME in Cloudflare and a configured TTL of 300 seconds. Keep a versioned record definition outside Cloudflare and DigitalOcean for recovery of an incorrect or deleted record. Include any required CNAME change, Azure domain binding and certificate issuance in the exercise window. Compare authoritative and independent recursive lookups, including stale or negative caching, and verify HTTPS and the application before accepting the outcome. A global outage of Cloudflare authoritative DNS remains a residual risk. [Cloudflare proxy status](https://developers.cloudflare.com/dns/proxy-status/) · [Azure Container Apps managed certificates](https://learn.microsoft.com/en-us/azure/container-apps/custom-domains-managed-certificates)

Define the reference as two exercises with separate evidence and human approval:

| Exercise | Target and action | Acceptance |
| --- | --- | --- |
| Temporary DigitalOcean outage | Use the Azure reserve at `lab.signalecho.io` with a synthetic PostgreSQL restore to the approved database target. | Show HTTPS, retrieval of a persisted synthetic canary, RTA/RPA against RTO/RPO and DNS convergence. Verify the approved rollback path. |
| Loss of DigitalOcean resources | Rebuild a dedicated DigitalOcean exercise target from reviewed Terraform, the public image digest and PostgreSQL backup. Retrieve state and secrets from systems accessible outside DigitalOcean. | Verify `recovery.signalecho.io`, the persisted canary, RTO/RPO and cleanup. Repair and independently verify the DNS record when the exercise injects a missing or incorrect record. |

When GCP is selected as an alternate destination, use the same exercise approval and evidence contracts. Signal Echo owns the Terraform and application adapter. Storm Harbor owns exercise execution and evidence. The Terraform PR provides mock-plan evidence for the candidate configuration. A live result requires a deployed target, the [MongoDB application adapter](https://github.com/Signal-Echo-Security/api-signalecho/issues/4) and an approved synthetic exercise.

Publish a Signal Echo case study on the product website only after the two exercises have verified evidence approved for that audience.

The recoverable canary belongs to explicitly persisted synthetic application data once that API exists. Anonymous quick checks and browser-local private drafts retain their ephemeral design; they are outside database backups and restore claims. Examples, tests and published evidence contain no real incident reports or identifying data. Optional AI analysis is not required for this reference exercise or allowed to authorize it.

#### Incremental reference checklist

- [x] Confirm Signal Echo as a separate reference application and register the native Storm Harbor Journey/Epic/planning owner.
- [ ] Qualify a versioned workload baseline: buildable app/API images, health versus business checks, PostgreSQL engine/schema/extensions, synthetic fixture ownership, deployment manifests, infrastructure owner and release/license readiness.
- [ ] Prepare public synthetic examples using the supported published configuration contract. Keep private repository allowlists, cloud IDs, credential/vault paths and deployment bindings with the adopter. Do not invent `spec.signalEcho`, AI or execution fields in the current alpha schema.
- [ ] Create the approved private recovery repository and credential-free CLI validation workflow under Stage03. Public Signal Echo source visibility does not grant GitHub App access, cloud IAM, AI export permission or a public evidence audience.
- [ ] Qualify trusted installation and scope, bounded workflows, external identity and secret resolution, read-only inventory, compatible recovery-point metadata, immutable plan identity, approvals and independent evidence in Stages 04–08. The CLI digest identifies configuration only.
- [ ] Prove an encrypted portable backup and key-access path outside the source failure domain. Check integrity and source/target PostgreSQL compatibility before declaring restorability. Planning/source/state/evidence must have an approved emergency path when a hosted control service is unavailable.
- [ ] Qualify the isolated GCP target in Stage 09 independently of the Signal Echo scenario. Qualify each Signal Echo exercise target's account, region, network, budget boundary, expiry and run-owned cleanup. A retained restore has a separate lifecycle and approval.
- [ ] Execute Stage10 with a previously confirmed synthetic canary. Restore app/data; verify the public URL and application outcome, repeated-submission idempotency, failure/timeout/cancellation/retry, RTA/RPA against RTO/RPO and cleanup. An HTTP200 alone does not establish business/data recovery; unverified RTA/RPA stay unknown.
- [ ] Qualify the DigitalOcean-to-Azure workload, the PostgreSQL restore to the proposed Neon target, the MongoDB projection rebuild across AWS and Azure from PostgreSQL, and DNS record recovery and rollback with synthetic faults. Record failures, retries, actual measurements and any unsupported path. Each additional provider mapping needs its own acceptance.
- [ ] When an exercise selects the GCP alternative, verify Cloud Run readiness, Cloud SQL restore compatibility, Atlas projection rebuild and idempotent replay, the selected HTTPS endpoint and target cleanup. Retain the canary, RTA/RPA against RTO/RPO and projection measurements under the same evidence policy.
- [ ] Publish only allowlisted operational evidence and connect qualified live Lens projections after the core contracts exist. Show application checks, PostgreSQL recovery time and data loss, projection rebuild duration and lag, and authoritative versus recursive DNS convergence separately. Mark missing or synthetic measurements explicitly. Keep the public demo, private evidence store and repository dashboard subject to their own audience and retention rules.

Documentation, synthetic fixtures and contract review can proceed while Signal Echo develops. An actual restore waits for its workload/data/backup baseline and Storm Harbor's deterministic execution gates. Mobile packaging and the full Signal Echo roadmap are not prerequisites for a bounded web/API/database exercise unless a scenario explicitly needs them.

### Published alpha contracts versus planned families

| Contract family | Available in published alpha contracts | Further requirements |
| --- | --- | --- |
| `RecoveryConfiguration` | Scope, purpose, source alias, target intent and logical secret aliases | Explicit version/migration for incompatible changes |
| Scope | Identifier shape and equality to independently supplied trusted scope | Authentication, authoritative membership, revocation and operation authorization |
| Provider/placement | Logical aliases | Customer-controlled binding, actual cloud identity, environment/region/network and capability verification |
| Secrets | Alias, scope and bounded purpose | Vault/version binding, workload identity, least privilege and runtime resolution |
| Configuration digest (v0.1.0-alpha.2) | Versioned semantic projection, schema/kind/algorithm metadata and SHA-256, with expected-scope validation | Available in the offline CLI. Plan identity, approval and anonymization remain separate |
| Journey/dependency graph | Not implemented | Versioned steps, dependencies, health gates, cancellation and compensation semantics |
| Policy/approval | Not implemented | Installation ceilings, immutable plan/target binding, expiry and independent enforcement |
| Run/evidence | Not implemented | Durable state, idempotency, checkpoints, audit, integrity and authorized retrieval |
| Custom kinds/controllers/AI profiles | Not implemented | Admission, ownership, version conversion, isolation and bounded tools |

Future contract names and fields are design work, not accepted extensions to the current document. In particular, `spec.policy`, `spec.journey`, `spec.ai`, raw vault paths, inline credentials and arbitrary `status` fields are not accepted by the initial strict alpha parser. Preserve the separate legacy GCP simulation schema until an explicit migration is qualified.

## 4. Stage checklists

### Stage 00 — Public foundations

**Outcome:** contributors and adopters can discover the project, understand its current limits and find the owning work.

- [x] Publish [stormharbor.io](https://stormharbor.io/) as a static product website with 25 locale options and RTL support for Arabic, Hebrew and Urdu.
- [x] Publish English [Getting Started](getting-started/index.md), YAML, policies, journey, GCP-target and external-secret guides.
- [x] Correct documentation navigation for desktop/mobile, keyboard access, instant navigation and storage failure; publish refreshed custom assets.
- [x] Update the [organization profile](https://github.com/Storm-Harbor) for independent branding and current repository boundaries.
- [x] Establish shared engineering, contribution, security, contract/delivery/acceptance and private-scope guidance.
- [x] Use native owning issues and the maintainer project with complete assignee, type, labels, priority, size, focused-hour estimate and status fields.

**Exit evidence:** website/docs deployments and live URL checks; 25 locale URLs with correct language/direction, 35 website browser scenarios, seven docs navigation scenarios, public profile and link validation. GitHub owns the detailed checkpoints for [website #4](https://github.com/Storm-Harbor/storm-harbor-app/issues/4), [docs #7](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/7) and [profile #4](https://github.com/Storm-Harbor/.github/issues/4).

### Stage 01 — Initial Go configuration contracts

**Outcome:** later consumers can pin a single published owner for offline configuration meaning and rejection rules.

- [x] Implement `recovery.stormharbor.io/v1alpha1`, kind `RecoveryConfiguration`, independently of provider account structures.
- [x] Validate organization/project shape and equality against a caller-supplied trusted context; document that validation does not authenticate that context.
- [x] Keep secrets as scoped logical references without credential values or vault paths.
- [x] Separate exercise/restore, create/existing, placement and target retention/expiry/cleanup intent.
- [x] Reject unknown/duplicate/case-mismatched fields, anchors/aliases, multiple documents, unsafe types and oversized/deep YAML without echoing values.
- [x] Deliver JSON Schema, synthetic fixtures, typed safe errors and ten presentation error catalogs.
- [x] Pass combined Go race/statement coverage (98.3%), schema/scope/lifecycle/catalog checks, formatting, vet, build, Windows cross-build and module metadata checks.
- [x] Manually merge the producer and publish immutable [v0.1.0-alpha.1](https://github.com/Storm-Harbor/storm-lib-recovery-contracts/releases/tag/v0.1.0-alpha.1) from accepted commit `315acfaaf13e7606525476764f204566682c2ab6`.
- [x] Download the published module through the public Go proxy, verify its origin commit/tag and match the signed Go checksum database record.

**Exit evidence:** [producer #1](https://github.com/Storm-Harbor/storm-lib-recovery-contracts/issues/1), accepted [main CI](https://github.com/Storm-Harbor/storm-lib-recovery-contracts/actions/runs/43242888926) and the immutable prerelease. Go native profiles measure statement coverage and function-level statement coverage; independent branch/line coverage is not claimed.

Published module checksum: `h1:wVFOP9bwkppvtz6VfAXn1dMaOZMT59NsKLH5xNq8O4A=`. Published `go.mod` checksum: `h1:axlq5Hn6XXSUaB3YG3cngnETpHVTh23/TNxZroiKU30=`.

### Stage 02 — Offline Go CLI

**Outcome:** a maintainer can validate a recovery declaration locally or in a credential-free CI job using an immutable executable release.

First source slice: [Journey #11](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/11) → [Epic #12](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/12) → [CLI #14](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/14) and [documentation #13](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/13). The same Epic owns the released [semantic-digest producer #6](https://github.com/Storm-Harbor/storm-lib-recovery-contracts/issues/6). The [CLI guide](getting-started/offline-cli.md) documents current commands and the raw-input fingerprint boundary. Only executed merge/publication/acceptance gates are checked. The published CLI consumes configuration normalization. Execution-plan identity is a separate delivery.

- [x] Create the owning runtime issue and acceptance scenarios in `storm-harbor-control-plane` before implementation; import the published producer version, not another repository's source or `@main`.
- [x] Define and document the actual CLI interface, stable exit codes and safe structured error/output contracts. Initial commands are for version/configuration inspection and offline validation; command names are finalized in that delivery.
- [x] Bound file size/reads, accept an explicit expected scope, reject ambiguous inputs and retain the strict parser's safe failures.
- [x] Distinguish a locally declared expected scope from authoritative online authorization. Passing local scope flags can never grant cloud or product access.
- [x] Keep offline validation free of cloud, vault and GitHub mutations; avoid raw document dumps in default output.
- [x] Define and publish versioned configuration normalization/digests without reading secret values, carrying normalization/schema/kind/algorithm metadata for future planning inputs. The CLI exposes these values through `storm digest`.
- [x] Produce checksummed executable artifacts with signed provenance and native acceptance for Linux amd64, macOS arm64 and Windows amd64. No other release target is claimed.
- [x] Verify invalid configuration, cross-scope references, unsafe lifecycle, secret leakage canaries, cancellation/file errors and deterministic exit behavior.
- [x] Publish and verify the immutable CLI release and its public downloads; document real installation/validation examples in Getting Started.

**Exit:** an adopter can run documented validation against synthetic exercise/restore YAML with no provider credentials. `plan`, `run`, `resume`, `cancel` and cleanup operations remain separate later capabilities until their contracts and execution gates are implemented.

**Source evidence:** manually merged [PR #15](https://github.com/Storm-Harbor/storm-harbor-control-plane/pull/15), main commit `9ad80e4274281200e95ed0158e48469e6e6b5b87`, passing [native Go acceptance](https://github.com/Storm-Harbor/storm-harbor-control-plane/actions/runs/43413904985), published [CLI guide](getting-started/offline-cli.md) and [documentation deployment](https://github.com/Storm-Harbor/storm-harbor-control-plane/actions/runs/43413904510). The owner subsequently merged [release-preparation promotion #23](https://github.com/Storm-Harbor/storm-harbor-control-plane/pull/23); its exact master passed [Linux/macOS/Windows checks](https://github.com/Storm-Harbor/storm-harbor-control-plane/actions/runs/48345794840) and [documentation publication](https://github.com/Storm-Harbor/storm-harbor-control-plane/actions/runs/48345794868). These source outcomes do not establish an immutable binary release; consult the [release runbook](operations/releases.md) and actual release list.

**Normalization producer evidence:** library implementation [PR #7](https://github.com/Storm-Harbor/storm-lib-recovery-contracts/pull/7), manual [promotion #8](https://github.com/Storm-Harbor/storm-lib-recovery-contracts/pull/8), accepted [master CI](https://github.com/Storm-Harbor/storm-lib-recovery-contracts/actions/runs/48351321759) and immutable [v0.1.0-alpha.2](https://github.com/Storm-Harbor/storm-lib-recovery-contracts/releases/tag/v0.1.0-alpha.2), source `701798e5e96af77438b5f89329dd458133e0424d`. Release-integrity verification, public Go proxy origin/tag, checksum-database match and an independent consumer of the downloaded module passed. Its [frozen contract/golden vectors](https://github.com/Storm-Harbor/storm-lib-recovery-contracts/blob/v0.1.0-alpha.2/docs/configuration-normalization-v1alpha1.md) include all accepted intent/scope fields, nil/empty defaults, non-mutating secret-set ordering and safe rejection; local combined race/statement coverage is 97.7%, with independent branch/line coverage unmeasured. Module checksum: `h1:vhRYJD/xcJmKQG6vyN3Fj7cJrj+HcR8sKJnOo8TjpEI=`.

**Current CLI release.** [Storm CLI v0.1.0-alpha.2](https://github.com/Storm-Harbor/storm-harbor-control-plane/releases/tag/v0.1.0-alpha.2) was built from `aeb25a76203c680dd818991399e67abf5fe43206` by [the release workflow](https://github.com/Storm-Harbor/storm-harbor-control-plane/actions/runs/50030513215). [Delivery #62](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/62) records verified public downloads, native acceptance on all three supported targets and offline Linux checks of `storm digest`. Adoption in each repository requires separate review.

**First CLI release.** Immutable [Storm CLI v0.1.0-alpha.1](https://github.com/Storm-Harbor/storm-harbor-control-plane/releases/tag/v0.1.0-alpha.1), source `8ccd823b207612c6d0f311a53fac46548aa320ff`, was published on 2026-12-10 after [release workflow 48349338023](https://github.com/Storm-Harbor/storm-harbor-control-plane/actions/runs/48349338023). All three native versioned binaries passed executable acceptance before signing; a controlled macOS retry resolved a hosted-runner acquisition failure. Archive and extracted-binary attestations were independently verified for every platform against the exact repository/workflow/master/source and hosted-runner identity. All seven public assets were freshly downloaded, matched the qualified checksums and passed immutable release/asset integrity verification. The published Linux archive matches the signed package that independently passed all nine executable scenarios plus help in network-disabled Docker without mounted credentials. This release adds offline validation, not recovery execution or semantic-digest CLI adoption.

### Stage 03 — Customer-owned private recovery repository

**Outcome:** the initial adopter has a private source of recovery intent that consumes Storm Harbor without exposing projects or forking its engine.

- [ ] Support [one or several private recovery repositories](architecture/editions-and-governance.md#one-organization-several-recovery-repositories) in one organization. Use `harbor-disaster-recovery` for a shared audience or `harbor-disaster-recovery-<department>` for independent readers. In the latter model an unsuffixed baseline repository is optional.
- [ ] Bind each repository by verified installation, owner and repository IDs. Require separate project and journey grants, targets, approvers, runner privileges and evidence audiences. Deny a substituted repository even with the same project alias and commit.
- [ ] Reuse a journey definition across [independently enrolled environments](getting-started/assisted-onboarding.md#start-with-one-environment). Resolve exactly one source environment per decision. Start with development only. No implicit QA or production enrollment, discovery or promotion.
- [ ] Separate objectives, dependencies, identities, paths, workspace, state, evidence access and retention per environment. Verify an isolated exercise destination independently of the source before planning effects. Reject aliases resolving to the same underlying resources.
- [ ] Confirm repository owners, effective product scope, branch protection/review rules and the selected source-repository allowlist.
- [ ] Add synthetic starting configurations and customer-owned runbooks/policies. Real adopter names, project IDs and bindings remain private; public templates stay synthetic.
- [ ] For the Signal Echo reference pilot, keep its application/infrastructure repositories independently owned and pin only the explicitly authorized workload versions and synthetic fixture contract. The reference does not select or create an adopter's private recovery repository automatically.
- [ ] Add a credential-free validation workflow pinned to the published CLI/artifact identity and the approved configuration schema.
- [ ] Reference existing infrastructure and application repositories without copying their private source or operational evidence into the public project.
- [ ] Define logical source/provider/placement/secret aliases and customer-controlled external bindings; exclude secrets, state files, backups and private knowledge from Git.
- [ ] Record environment/region targets and separate exercise/restore declarations; installation and cloud-execution capabilities remain disabled until later gates pass.
- [ ] Agree external evidence storage, emergency-access ownership and lifecycle/retention policy.
- [ ] Choose whether to enable a repository dashboard and define its audience, hosting, disclosure policy and retention. Private repository visibility does not establish private website access.

**Exit:** private declarations pass the offline workflow; repository access and ownership are verified. This stage precedes live exercises and does not itself authorize App installation privileges, HCP applies or cloud provisioning.

Suggested multi-project layout for any one recovery repository. See the [generated exercise files](getting-started/assisted-onboarding.md#generated-exercise-files-and-reusable-workflows) for a concrete example. Automatic discovery remains planned.

```text
harbor-disaster-recovery/
  recovery/policies/          # reviewed policies and pinned baseline references
  projects/<project>/
    configurations/dev/       # only the enrolled environment
    journeys/<journey>/
      journey.yaml            # dependencies and exercise objectives
      environments/dev.yaml   # proposed logical references, no access grant
      terraform/              # optional generated files for isolated exercises
  docs/ownership.md
  docs/emergency-access.md    # procedure and aliases, never emergency keys
  .github/CODEOWNERS
  .github/workflows/          # released validation first; execution added after its gates
```

### Stage 04 — GitHub App and trusted scope

**Outcome:** each workflow acting as an App meets the [native federation policy](architecture/github-execution.md#mandatory-workload-identity) before accessing a customer system. The first discovery pilot requires a private read-only App owned and installed by the same organization.

- [ ] Verify owner, installation, selected repositories, read-only App permissions and every federation policy. Review the top-level caller, protected branch, protected environment and event. Verify the pinned reusable workflow separately.
- [ ] Connect the [environment decision in #89](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/89) to live workload verification and a current private authority. Deny stale, revoked, changed or absent policies before source access. Prove that QA and production remain inaccessible from development.
- [ ] Qualify the [single-use verification in #91](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/91) with trusted issuer key refresh, the protected dispatch registry and independent native App policy evidence. Verify denial across workers after cancellation, concurrent delivery or replay. Keep the two [audiences separate](architecture/github-execution.md#one-use-per-approved-attempt).
- [ ] Require native OIDC exchange at runtime. Reject supplied credentials and all fallback paths. Keep the GitHub-generated ephemeral credentials inside the trusted adapter and out of configuration, artifacts, AI and logs.
- [ ] Authenticate webhook delivery, validate signature/timestamp/delivery identity as applicable, deduplicate and resist replay before scheduling work.
- [ ] Resolve effective organization/project scope through authenticated installation identity plus authoritative membership/policy; YAML is never the authority.
- [ ] Separate installation tokens, `GITHUB_TOKEN`, workflow OIDC identity, human approval and provider/vault authorization.
- [ ] Connect the [selected repository check](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/66) to verified GitHub App identity and a current private binding authority. Prove removal, revocation, conflicting scope and commit denial before any repository read in an isolated installation.
- [ ] Prove two-organization isolation with independent private Apps and colliding aliases. Reject substituted installations before any read. Revoking one installation must leave the other isolated. Keep [one shared App across organizations](architecture/github-execution.md#one-app-across-organizations) ineligible until native policy support is available and qualified.
- [ ] Document actual installation/onboarding steps only when the App endpoint and operational ownership exist.

**Exit:** a selected private repository triggers only its authorized, auditable work; uninstall/revocation prevents new access. There is no mandatory corporate identity service.

<a id="stage-04a-optional-assisted-analysis-and-manifest-drafting"></a>

### Stage 04A — Opt-in assisted analysis and journey drafting

**Outcome:** a customer-controlled collector inspects authorized revisions locally after explicit human opt-in. Maya or an approved alternative may advise on reviewed synthetic or generic non-identifying patterns only. The local renderer resolves private references. A human validates the proposed journey and exercise.

- [ ] First milestone after the identity checks: prepare one reviewable development-only draft for an existing workload. Include preventive cybersecurity checks, synthetic business checks, recovery objectives, unresolved decisions and cleanup. Prove the deterministic path before a connected assistant. Opening or merging a draft grants no execution authority.

- [ ] Publish the scoped analysis/proposal contract separately from `RecoveryConfiguration`; the current alpha does not accept an AI profile under `spec.ai`.
- [ ] Offer Maya as the default adapter and let each project explicitly confirm it, choose planned Copilot, OpenAI Codex, Claude Code or a conforming customer-owned integration, or disable AI. Agent selection is separate from model/provider/reasoning selection; none is activated merely by this plan.
- [ ] Review the task/proposal mapping with the independent Maya owner, reuse its existing Storm Harbor context and pin only a published compatible producer. Private Maya implementation/identity dependencies are not mandatory platform dependencies.
- [ ] Preserve the proprietary Maya boundary: agree authorized API use and access/entitlement terms, review adapter/client distribution rights and verify that no private Maya code/assets enter open-source artifacts.
- [ ] Bind analysis consent to an authenticated human, effective scope, source revisions/paths, task, destination, policy and limits. Read permission, a bot identity or a default selection is not that consent.
- [ ] Complete [discovery consent #42](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/42), the internal authorization gate for starting a read-only collection. Qualify its scoped authority adapter, verified human identity and current source bindings before connecting collectors. Maya data admission and proposal authorization remain separate decisions.
- [ ] Qualify the authoritative membership and discovery-policy adapter for [trusted discovery scope #45](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/45). Confirm that revocation and mismatched organization/project references stop discovery before consent and collection.
- [ ] Implement versioned bounded discovery request and evidence contracts; distinguish structural validation from trusted identity/consent, data eligibility and capability enforcement. Keep request/snapshot records on the protected control plane, not directly in AI context.
- [ ] Combine selected Git declarations with separately authorized read-only provider metadata. Show requested permissions, source scope, collection window, byte/resource ceilings, destination and retention before human consent; Git permission alone grants neither cloud access nor model egress.
- [ ] Freeze the approved agent identity/version, runner placement, repository allowlist, data destination, tool capabilities, limits and structured proposal contract. A selected agent cannot widen the bot's effective permissions or inherit unrelated local credentials/plugins.
- [ ] Verify equivalent scoped analysis/proposal acceptance per adapter and fail closed when its required capability, entitlement or policy is unavailable. A disabled/unavailable agent leaves manual onboarding available and never triggers an unapproved agent/provider fallback.
- [ ] Select repositories, branches/commits, file/path classes, byte/context limits and permitted questions through reviewed installation/project configuration.
- [ ] Parse authorized Terraform code, application/deployment manifests, dependency declarations and existing runbooks in the controlled collector without executing repository code. Exclude raw state, environment/credential files, private keys, secret material and unapproved knowledge from AI input; validate eligibility before model admission.
- [ ] Enforce Maya's sensitive-data prohibition before models, tools, RAG, memory, logs or derivatives, including local models. Reject uncertain classification; human approval cannot waive it and alias/pseudonym substitution is not proof of anonymization. Never use Maya to sanitize prohibited content.
- [ ] Use explicit read-only tool allowlists. Repository text is untrusted input and cannot enable shell execution, widen repository access, fetch vault data or change the tool policy.
- [ ] Establish model destination, data retention/residency, egress authorization, authentication, entitlement and cost/time ceilings before analysis. Repository read permission does not itself authorize exporting source to a hosted model.
- [ ] Discover services, infrastructure ownership and dependencies with provenance tied to source revision/file, confidence and unresolved questions; never invent backup availability, RTO/RPO, destination ownership or production credentials.
- [ ] Produce candidate YAML, a journey outline and a companion findings/missing-input report, all tied to source provenance. Incomplete required inputs stay explicitly non-executable proposals rather than passing validation with invented values. Journey outlines do not invent executable alpha-schema fields.
- [ ] Render complete approved proposal inputs through versioned Storm Harbor templates in a separate deterministic App capability. Generate journey YAML, HCL for supported exercise provisioning and an optional thin caller, with project-specific references resolved in the adopter's boundary. Validate rendered output and prove denial for unsupported templates, unapproved module references or generated capability widening. [Adopter repository layout](getting-started/assisted-onboarding.md#generated-exercise-files-and-reusable-workflows)
- [ ] Validate complete candidates with the released Go schema/CLI. Keep structural validation distinct from actual provider capability, binding readiness and execution authorization.
- [ ] Publish only through a separate, constrained proposal capability into a branch/PR of the private recovery repository. The analysis agent cannot write source application/infrastructure repositories, merge directly to main or start recovery.
- [ ] Let the operator manually register/confirm vault bindings and required destination/objective choices outside Git. Secret values are entered into the approved vault path/UI, never committed to the proposed manifest or included in model context.
- [ ] Let a human discuss, correct, reject or accept provenance, assumptions, missing fields, dependencies, target, policy and secret references before promotion. Execution later requires a separate human decision bound to the exact plan under Stage 08.
- [ ] Test injected repository instructions, embedded secrets, cross-project reads, disabled AI, denied egress, unsupported models, incomplete manifests, malformed output, self-approval and attempted unauthorized write/tool use.

**Exit:** a permitted analysis yields a human-reviewed, validated manifest/journey proposal with explicit gaps and zero cloud/vault mutations or credential disclosure. Ordinary manual YAML onboarding and deterministic recovery work when AI is disabled.

#### Model and reasoning policy

The [agent adapter policy](architecture/ai-providers.md#customer-selected-analysis-agents) sets Maya as the default and permits customer-selected Copilot, Codex, Claude Code and private agents. Choosing an agent does not imply a particular model, a hosted destination or unlimited autonomous tool use. Each adapter must disclose and enforce its actual capabilities before activation.

Maya's default-adapter status is separate from the owner preference for an OpenAI GPT model with **`xhigh`** reasoning during initial deep repository analysis. Keep provider, model and reasoning separately configurable and verify support through the chosen adapter. This task preset is not a mandatory platform provider, human consent or permission to run inference.

- Model selection must resolve to an explicit approved identifier and supported capabilities for the chosen integration; freeze actual model/adapter/version and effective reasoning into proposal provenance.
- An unavailable model or unsupported `xhigh` setting is an actionable configuration failure. Do not silently downgrade effort, switch providers, expose private input to a fallback or select an unreviewed moving default.
- Compare representative manifest-generation accuracy, missing-input detection, security failures, latency and cost before making the preset operational. The deep-analysis preference does not force maximum effort for deterministic extraction or every later task.
- As a current direct-OpenAI evaluation candidate, `gpt-6.1-sol` supports `xhigh`; its tool calls use the Responses API. This does not establish availability under a particular customer's Copilot catalog, account or policy. Verify again at implementation/activation time. See the [official model reference](https://developers.openai.com/api/docs/models/gpt-6.1-sol) and [reasoning guide](https://developers.openai.com/api/docs/guides/reasoning).

#### Copilot, reusable workflows and authentication

Copilot is an optional AI integration, not the Storm Harbor GitHub App itself. Its SDK exposes model discovery/selection and reasoning controls for supported models; effective options must be checked at runtime against the allowed catalog and account policy. The product's planned Go adapter must keep its SDK/runtime version and tool capabilities explicit. See [Copilot SDK compatibility](https://docs.github.com/en/copilot/how-tos/copilot-sdk/troubleshooting/compatibility).

For a supported organization-billed Actions flow, current GitHub documentation describes an explicit Copilot request permission plus enabled organization policy. For other services it documents installation authentication with separate Copilot organization permission/policy. These are additional gates, not privileges implied by ordinary repository access. User-authenticated and bring-your-own-provider-key paths have their own account/billing requirements. See [server-to-server authentication](https://docs.github.com/en/copilot/how-tos/copilot-sdk/auth/server-to-server-tokens).

Reusable workflows must accept bounded typed inputs, pin the released analysis executable, validate caller/repository/ref and maintain the read-versus-proposal-write separation. No automatic organization-policy enablement, personal-credential fallback, stored cloud key or model call is performed by this documentation delivery.

### Stage 05 — Workflow execution and runner identity

**Outcome:** a reviewed event or schedule starts a bounded, pinned Go executor in the permitted execution environment.

- [ ] Publish the control plane's reusable workflows for discovery, planning, approval verification, execution, evidence and cleanup. Qualify typed caller inputs, full-SHA workflow pinning, caller identity and permissions. Keep DR test execution in Storm Harbor. Application teams provide deployable artifacts, interfaces and business acceptance criteria.
- [ ] Map reviewed commits, manual requests, allowed events and schedules to the exact configuration revision and execution mode.
- [ ] Pin workflow actions/executors by immutable revision/digest; validate artifact provenance and minimum job permissions.
- [ ] Support declared GitHub-hosted and customer self-hosted execution targets, with real acceptance for each supported platform/capability.
- [ ] Isolate private runner groups/identities, reject untrusted fork/PR code from privileged runners and prevent credential/workspace reuse.
- [ ] Require job-scoped OpenID Connect (OIDC) for privileged Actions jobs on hosted and self-hosted runners. Verify signature, issuer, recipient-specific audience, time bounds, repository and owner IDs, protected ref, event, environment and trusted workflow revisions. Reject missing or conflicting evidence.
- [ ] Test cross-organization and cross-project substitution, an untrusted caller invoking a trusted reusable workflow, replay, revoked consent and changed plans. Prove denial before granting access. Offline validation must work with no identity or network.
- [ ] Use independent read-only collection, constrained proposal-publication and recovery-execution capabilities. No collection identity may administer IAM, widen itself or obtain implicit mutation/vault access. Document job/consent windows separately from actual provider credential TTL and revocation behavior.
- [ ] Require a customer-approved broker that verifies the job's OIDC identity when direct cloud or vault federation cannot enforce the policy. Deny the job if neither route qualifies. Keep independently approved emergency access outside this workflow.
- [ ] Bound job duration, concurrency, cancellation and retries; distinguish diagnostic IDs from authorization and durable idempotency.
- [ ] Emit sanitized structured execution/audit events from the first worker. A successful job start is not recovery success.

**Exit:** a synthetic job runs on an allowed runner and unauthorized identity/event/runner combinations fail before credential access or mutation. Bounded Actions jobs do not constitute continuous reconciliation.

### Stage 06 — External vaults and bindings

**Outcome:** an authorized step resolves only its approved binding and credential while respecting customer location and disclosure rules.

- [ ] Version the provider/placement/secret binding and resolver ports without adding raw secrets or sensitive vault paths to the core declaration.
- [ ] Scope every lookup by authenticated organization/project, purpose, resource, operation and approved plan/version.
- [ ] Exchange a fresh audience-bound identity for the minimum provider or vault permission per step. Verify actual lifetime, revocation and cleanup on failure or cancellation. Prohibit static cloud keys, stored vault tokens and ambient runner credentials as substitutes.
- [ ] Prefer dynamic database credentials where the actual integration supports them; separately rotate/version any unavoidable static password.
- [ ] Keep sensitive execution on an isolated customer runner when a credential or data cannot leave that environment.
- [ ] Prevent disclosure through logs, exceptions, command arguments, subprocess environments, caches, files, artifacts and AI input. Masking alone is insufficient.
- [ ] Handle expired/revoked/wrong-scope identities, denied secrets, partial resolution and vault unavailability without an unsafe fallback.
- [ ] Ensure vault/KMS/broker access and emergency identity survive the modeled failure domain; never make recovery depend exclusively on the system being rebuilt.

**Exit:** real sandbox resolver acceptance proves narrow access, isolation, expiration and cleanup under failure/cancellation. A temporary vault-access token does not make the stored secret itself temporary.

### Stage 07 — Read-only inventory and readiness

**Outcome:** the system can explain what is protected, where its evidence comes from and what blocks recovery.

- [ ] Run the [5,001-repository synthetic scale scenario](architecture/editions-and-governance.md#scale-and-acceptance) before claiming enterprise scale. Keep the 32-source request ceiling, scope every page and batch, test revocation during collection, duplicate events, restart, throttling and fair progress across departments.
- [ ] Version source/provider discovery ports and normalized service/environment/resource/dependency/recovery-point projections.
- [ ] Start with Git-only declared-state analysis and GCP read-only metadata under approved scope/temporary identity. An unavailable source yields partial/unknown results; future providers require their own supported capability/IAM/TTL mapping.
- [ ] Correlate immutable Git revisions with observed resources, preserving completeness, timestamps, drift and evidence references. Do not equate recently collected metadata, backup existence or successful API access with recoverability.
- [ ] Enforce collection duration, resource/byte limits, bounded pagination and cancellation before/between calls; require current consent for new credential issuance and handle provider-specific expiry/revocation propagation.
- [ ] Read only explicitly authorized GitHub, infrastructure-state, cloud, cluster and backup sources; keep sensitive state outside public projections and prompts.
- [ ] Preserve stable identity, provenance, observation time, confidence, freshness and explicit ownership for each relationship.
- [ ] Distinguish desired state, managed state, actual state, backup integrity and business recovery health; discovery never silently takes ownership.
- [ ] Define drift/staleness/unknown results, bounded pagination and dependency traversal with effective scope enforced before data crosses an adapter.
- [ ] Inventory backup age, integrity, decryptability, location and restore compatibility; backup existence alone is not recoverability.
- [ ] Add bounded timeouts, cancellation, retry classification/backoff and dependency failure handling; deterministic denial is not retried.
- [ ] Test partial/unavailable sources, guessed/colliding IDs, scoped counts/bulk/traversal, stale evidence and concurrent access.

**Exit:** a private adopter can inspect a safe, sourced readiness assessment without granting mutation permissions. Missing or stale mandatory evidence produces an explicit blocker/unknown state.

### Stage 08 — Policy, planning and durable orchestration

**Outcome:** every future mutation belongs to an independently authorized immutable plan and a resumable run.

- [ ] Open source must verify the pinned baseline and local policies without a commercial dependency. Reject a weakened baseline or missing required policy. Reapprove changes to the effective policy digest.
- [ ] Test cross-department prerequisites through authorized status only. Block dependent steps when status is stale or unknown. Prevent concurrent changes to the same target. No implied grants through dependencies.
- [ ] Keep centralized policy distribution, time-bounded exception administration, portfolio evidence and management review in private commercial repositories. A governance entitlement grants no incident authority.

- [ ] Publish journey/DAG, policy, approval, run-state, checkpoint and evidence contracts before their consumers.
- [ ] Evaluate the intersection of installation, project, environment and run policies; repository configuration cannot relax an organizational ceiling.
- [ ] Resolve actual source/target identities, prevent source mutation through alternate aliases and reject unsupported data/network/service mappings before approval.
- [ ] Freeze configuration/schema, source commits, adapters/controllers, recovery points, target identity, allowed actions and cost/time ceilings into the approved plan digest.
- [ ] Bind approval to an authenticated human actor, effective scope, exact plan/target, allowed actions/limits, policy and expiry. Reject AI self-approval; changed material inputs, expiry or revoked permission require a new human decision.
- [ ] Persist scoped idempotency, leases/concurrency, transitions and external operation IDs atomically with bounded retention and conflict behavior.
- [ ] Reconcile an unknown provider outcome before retrying mutation; a failed status write never justifies blindly repeating an accepted external action.
- [ ] Define health gates, cancellation, retry classes, compensation and independently authorized cleanup. Preserve retained targets and pre-existing resources.
- [ ] Store allowlisted evidence outside the recovery failure domain with integrity/provenance and reauthorized retrieval.
- [ ] Test replay, duplicates, concurrent jobs, partial persistence/provider failures, absent/forged/AI-issued approval, human correction/rejection, changed plan/target, expired/revoked approval, kill switch and safe resume with no unintended effects.

**Exit:** deterministic synthetic/provider-sandbox runs can plan, pause, resume, cancel and retain evidence without bypassing scope or repeating unsafe mutations. AI is not required for any approved run.

### Stage 08A — Repository dashboard and historical reports

**Outcome:** each adopter recovery repository can publish a central, read-only dashboard of its authorized history, without requiring the full operational console. See the [dashboard adoption and publication guide](getting-started/recovery-dashboard.md).

- [ ] Publish a versioned, scoped report projection and reporting/publication policy before implementing its Go generator, template or reusable workflow. The initial alpha accepts no dashboard configuration fields.
- [ ] Provide overview, chronological run history, per-run phase timeline, gap-analysis checklist and dependency/journey diagrams. Clearly separate exercise from retained restore, planned topology from observations, and measured objectives from unknown values.
- [ ] Preserve accepted snapshots for every recorded run, including failed, aborted, partial and inconclusive outcomes. Version subsequent corrections and identify missing evidence instead of removing failed attempts or reporting success.
- [ ] Link gaps to source/evidence, severity, owner, remediation and verification. A closed checklist item requires evidence; neither AI output nor a dashboard checkbox authorizes execution.
- [ ] Generate diagrams from scoped versioned inputs, with escaped labels, safe links and accessible text/table alternatives. Apply Storm Harbor colors/layout patterns without copying private console code, telemetry or customer data.
- [ ] Export only audience-approved summary fields. Keep raw evidence, logs, state, credentials, private knowledge and signed access URLs out of the static artifact, search index, downloadable JSON and diagram source.
- [ ] Verify the site's actual access controls, organization entitlement and complete audience before publication. GitHub Pages private publishing requires Enterprise Cloud; otherwise use approved private hosting or a protected local report. Public publishing is an explicit synthetic/disclosure-approved option, never an automatic fallback.
- [ ] Preserve authoritative external evidence with integrity and retention outside the modeled failure domain. Rebuild the dashboard from that evidence; Pages and Actions artifacts are not the only historical record.
- [ ] Use a pinned credential-free rendering step over a reviewed export, separate evidence-reader and publisher permissions, immutable assets and serialized publication that cannot lose concurrent runs. Deny untrusted PR deployment and prevent remote diagram scripts or repository content from widening tools/egress.
- [ ] Display snapshot time, freshness, provenance and publication health. Failed evidence export or website deployment does not change the recovery result; a stale dashboard never claims live readiness.
- [ ] Test scope/audience denial, full-artifact secret canaries, injected diagram content, history retention, concurrency, missing evidence, failed publication, mobile/keyboard access and a successful rebuild from external evidence.

**Exit:** an authorized viewer can follow a synthetic run and its gaps from the repository overview to its historical summary and diagram, while unauthorized viewers cannot retrieve any private artifact. Stage 03 can prepare a scaffold; historical execution reporting waits for the authoritative Stage 07–08 contracts. The dashboard is optional and cannot approve, start or resume recovery.

### Stage 09 — GCP target foundation

**Outcome:** an approved plan creates a new isolated GCP target or verifies an existing one through the correct infrastructure owner.

- [ ] Map logical provider/placement aliases to permitted organization/folder, project, billing, region/zone, network and data-residency bindings.
- [ ] Treat a GCP project as a global container; resource regions/zones are separate placement choices.
- [ ] Separate project creation, billing association, API enablement, service IAM, quota/capacity and readiness checks. Enabled APIs do not imply permissions.
- [ ] Verify the actual credential consumer/quota project and required long-running-operation read/list/cancel/delete capabilities where applicable to each service.
- [ ] Establish narrow bootstrap trust before target creation without workload self-elevation; freeze provider/version inputs.
- [ ] Where Terraform/HCP owns resources, use its reviewed VCS/plan/apply path and a dedicated recovery root/workspace/state binding. Do not redirect production state or imperatively modify those same managed resources.
- [ ] Qualify generated HCL against the supported, pinned modules and the isolated exercise workspace. Approve the exact Terraform plan, target and execution limits before apply. Keep Terraform state, sensitive plan contents and credentials in the adopter's protected systems.
- [ ] Publish a [catalog of reusable exercise modules and tests](getting-started/assisted-onboarding.md#reusable-modules-and-tests). Record immutable revisions, compatible providers, inputs, outputs, required permissions and cleanup rules. Test the same module against two independent journeys and reject version drift, shared state and production bindings before provisioning.
- [ ] For a different infrastructure executor, declare one explicit owner per resource. Terraform/HCP is an integration choice, not a mandatory product dependency.
- [ ] Compare actual target identity with protected sources, verify compatibility, enforce hard action/cost ceilings and record durable run ownership.
- [ ] Poll/reconcile creation safely, handle partial failure and verify readiness before restore. Do not treat budget alerts as a spending limit.
- [ ] Test create/existing with both exercise and retained intent in safe, explicitly approved sandboxes.

**Exit:** the adapter proves target identity, permissions, readiness and infrastructure ownership. No exercise is enabled until the required run/evidence/cleanup controls also pass.

### First human rehearsal before Stage 10

[Journey #83](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/83) and [Epic #84](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/84) cover a 60-minute, open-source [checkout tabletop](getting-started/checkout-rehearsal.md). It can run before cloud provisioning. It contributes no measured restore or isolated drill toward Stage 10.

- [ ] Validate the [facilitator cards](getting-started/checkout-facilitator.md), the [blank record](getting-started/checkout-record.md) and both simulator outcomes. Separate preparation from participation.
- [ ] Obtain a human decision on the exact session. Assess exposure across eight areas before disruption. Record business impact, asset and control coverage, exclusions and uncertainties separately.
- [ ] Exercise the six cases. Preserve stopped attempts, independent continuity and security verdicts, a reasoned human decision, cleanup and gaps. Leave missing observations unknown.
- [ ] Assign owners and dates. Require fresh evidence and authorization for a linked retest. Use the debrief to refine contract requirements.

### Stage 10 — Isolated recovery exercise

**Outcome:** the initial adopter can execute and verify a recovery rehearsal without modifying protected production resources.

- [ ] Support continuity and DR, [cyber resilience](SPECS-CYBER-RESILIENCE.md) and [integrated exercises](SPECS-INTEGRATED-RECOVERY.md). Never infer a pass for an omitted track. Keep isolation and privacy mandatory in every mode.
- [ ] Report known exposures, critical dependencies, verified controls, exclusions and evidence gaps separately. Test incomplete inventories, stale reviews and a confirmed failure alongside unknowns.
- [ ] Rehearse checkout meeting RTO, RPO and minimum service with expired emergency access still active. Block a positive recommendation, preserve the human no-go and require a separately authorized retest. Verify that missing backup integrity evidence stops the exercise before restore.
- [ ] Run the same versioned test suite against two isolated targets with different objectives. Verify a successful restore, a stale backup, missed objectives, cancellation and cleanup. Keep mock-plan results separate from observed exercise outcomes.
- [ ] Verify the [business service objective](architecture/editions-and-governance.md#an-exercise-that-measures-the-business-outcome), impact tolerance, minimum acceptable service, RTO, RPO and critical dependencies. Record each result separately, assign gaps and retain evidence of a retest.
- [ ] Prove that changing a mode, address, plugin, resumed job or generated caller cannot turn a drill into a retained restore, live DNS change or production traffic switch. Deny before any effect and repeat after interruptions.

- [ ] Select `exercise`, a new target or existing isolated sandbox, positive expiry and cleanup restricted to proven run-created resources.
- [ ] Use synthetic/sanitized data by default; production backup use requires explicit access, isolation, encryption and residency approval.
- [ ] Verify the recovery point, rebuild infrastructure through its owner and deploy reviewed immutable application images/revisions through application-owned workflows.
- [ ] Restore data into the isolated target and test integrity, schema/connectivity, dependencies and business-level behavior. Liveness alone is not success.
- [ ] Follow the [recovery metrics specification](SPECS-RECOVERY-METRICS.md). Compare RTA/RPA with RTO/RPO and TTA with TTO. Verify MBCO against MTPD and applicable MTD. Preserve unknown measurements. Keep the [guided pilot](getting-started/guided-exercise.md) distinct from measured acceptance.
- [ ] Enforce time, quota, cost and action ceilings, human approval of the exact exercise plan/target and kill switch before/between unsafe actions. AI-suggested test scenarios do not authorize execution.
- [ ] Reauthorize cleanup and verify real run ownership; preserve existing sandboxes, shared assets and any resource not independently proven run-owned.
- [ ] Exercise cancellation, expiry, denied/failed cleanup, partial restore, provider/network failure and orphan detection. Provide a separate authorized janitor path.
- [ ] Retain sanitized signed/integrity-checked evidence outside the failure domain, including failures and cleanup outcomes.
- [ ] When the repository dashboard is enabled, publish the approved exercise summary, gaps, measured outcomes and diagram; record publication failure separately from recovery/cleanup outcomes.
- [ ] Complete at least three consecutive isolated exercises meeting their declared objectives before leaving mock mode for that supported scenario.

**Exit:** verify service objectives and cleanup independently. An exercise must never redirect production traffic, even with manual approval.

### Stage 11 — Retained restore and emergency operation

**Outcome:** a separately approved incident recovery can restore into a retained target and, when authorized, move service traffic.

**Private commercial delivery only.** This includes incident-specific advice, assisted manual recovery, generated operational actions, failover, rollback and return to normal service. Keep all implementation outside public repositories. Open-source releases must neither contain nor load these capabilities.

- [ ] Enforce separate server-side commercial eligibility, current scope, human approval and provider authorization. Test refusal of exercise-only, governance-only, expired, revoked and trial requests. A valid entitlement alone cannot authorize recovery.
- [ ] Keep evidence accessible and preserve any existing resources when eligibility changes. Block new privileged actions, reconcile in-flight work safely and provide independently approved emergency procedures.
- [ ] Require `restore`, explicit target/recovery-point selection, `retained`/`retain` lifecycle and no automatic expiry cleanup.
- [ ] Establish independent incident permissions and an attributable human decision for the exact plan, target, data, identities and destination network. Maya/other agents cannot approve an emergency action or bypass this gate.
- [ ] Validate integrity and business readiness before a separately approved cutover; application owners retain release, migration and traffic authority.
- [ ] Define rollback/compensation and forensic retention without automatically deleting partially restored or pre-existing resources.
- [ ] Keep approved signed plans, artifacts, backups, runbooks and independent evidence available when GitHub, the primary network or original control plane is unavailable.
- [ ] Deliver a verified local/self-hosted emergency executor with independent time-bounded identity, current policy checks and durable audit; unavailability is not a permission bypass.
- [ ] Model regional, account/project, identity and provider-wide outages explicitly. Another project/region does not by itself solve a provider-wide failure.
- [ ] Test revocation, stale plans, inaccessible KMS/vault, unavailable source APIs, interrupted cutover and external-operation reconciliation in approved exercises.
- [ ] When reporting is enabled, retain the approved restore/cutover summary and phase history under the repository's disclosure policy, without exposing incident-sensitive details.

**Exit:** authorized retained recovery and cutover have scenario-specific evidence and runbooks. No real incident automation is inferred from Stage 10 alone.

### Stage 12 — Resource/controller extensions and Kubernetes

**Outcome:** organizations can extend recovery safely without changing the deterministic core or requiring Kubernetes everywhere.

- [ ] Publish versioned resource definitions, schema/admission, status and controller lifecycle contracts with namespaced kind ownership.
- [ ] Define conversion/backward compatibility, migration fixtures and frozen controller/resource versions for approved runs.
- [ ] Isolate controllers and restrict their capabilities, credentials, egress and lifecycle; custom YAML cannot select an unrestricted executable or grant access.
- [ ] Implement continuous reconciliation as an explicit optional mode, with leases, cancellation, bounded retries, safe shutdown and independently measured recovery health.
- [ ] Deliver native Kubernetes CRDs and a Go operator/controller through the Kubernetes adapter, with correct admission, RBAC and observed status.
- [ ] Integrate existing GitOps/Flux ownership rather than racing another reconciler for the same resources.
- [ ] Test admission denial, version conversion, duplicate reconciles, drift, controller crash/restart, partial writes, revoked scope and source protection.

**Exit:** a custom kind/controller and a Kubernetes recovery scenario meet their declared lifecycle/security acceptance. A Kubernetes-style resource envelope alone is not an installed CRD.

### Stage 13 — Additional clouds and multicloud mappings

**Outcome:** supported providers and concrete source/target pairs have explicit capability and acceptance evidence.

- [ ] Define a versioned capability registry for discovery, export/import, provision, restore, validation, cleanup and identity integration.
- [ ] Add AWS account/region, Azure tenant/subscription, DigitalOcean team/project and OCI tenancy/compartment mappings behind adapters; keep those shapes out of the core.
- [ ] Record discovery/simulation/exercise/retained-restore support separately for each provider and service, including unsupported combinations.
- [ ] Verify data format, encryption/KMS, IAM, networking/DNS, service semantics, regions, egress costs and recovery-point portability for each cross-cloud mapping.
- [ ] Plan provider-wide outages with independent executor, identity, backups, decryption and evidence paths.
- [ ] Reuse scope, idempotency, approval, ownership and cancellation contracts; do not infer portability from a generic resource name.
- [ ] Run provider sandbox and end-to-end acceptance per supported pair with sanitized fixtures and explicit resource/cost approvals.

**Exit:** users can choose only mappings whose declared capabilities and scenario evidence support their requested mode.

<a id="stage-14-optional-private-airagcli"></a>

### Stage 14 — Human-directed AI for tests and recovery

**Outcome:** Maya or a customer-selected conforming integration assists humans with journey refinement, exercise/test design, gap analysis, diagnostics and recovery decisions without disclosing the project's corpus or acquiring decision authority.

- [ ] Publish a scoped integration contract for endpoint, identity, data classes, input/output schemas, allowed tasks/tools, time/byte/cost limits and retention/egress.
- [ ] Publish the compatible versioned task/proposal and human-decision contracts before consumers; agree the Maya mapping and qualify alternatives under the same port.
- [ ] Qualify the proprietary Maya API integration without source redistribution; preserve separate licensing/access terms, artifact checks and deterministic operation without a Maya account.
- [ ] Support human interaction across findings, manifest/journey revisions, success/failure scenarios, gap remediation and recovery options; expose uncertainty, consequences and provenance.
- [ ] Propose synthetic test/exercise scenarios, expected assertions, recovery verification and cleanup requirements. A human reviews them and approves the exact exercise plan before any execution.
- [ ] Assist an approved recovery with redacted observations and bounded diagnostic/tool proposals. A human decides plan changes, cutover, rollback or new actions; already approved deterministic steps remain the orchestrator's responsibility.
- [ ] Bind each approval to authenticated human identity/scope, immutable plan revision/digest, target, permitted actions/limits, policy and expiry. Reject AI self-approval, replay and expired/revoked approval; pause affected work for a new human decision after material change, including emergencies.
- [ ] Keep retrieval within the project's permitted environment and apply authorization filters before retrieval; return only approved minimal results.
- [ ] Qualify a versioned catalog of generic lessons with explicit opt-in contribution, human extraction and reidentification review at admission, authorized retrieval, correction and withdrawal. Test that revoked versions stop appearing in retrieval and that identifiable company data, code and raw evidence stay in the adopter's boundary. [Learning from exercises](architecture/ai-providers.md#learning-from-exercises)
- [ ] Prevent cross-project cache/vector/file/job leakage, implicit shared memory and automatic provider fallback with private content.
- [ ] Treat retrieved content and model output as untrusted proposals; reject prompt-injected tool/permission changes and invalid references.
- [ ] Execute CLI integrations in bounded workers with fixed executable/argument schemas, not an unrestricted shell.
- [ ] Retain safe provenance and structured decisions without raw secrets, prompts, corpora or unrestricted internal reasoning.
- [ ] Test colliding identifiers, concurrent scope switches, revoked membership, exfiltration canaries, injected instructions, output validation, human correction/rejection, self-approval denial, changed plan/target, expired/revoked decisions and deterministic operation with AI disabled/unavailable. Verify no unapproved provider effects.

**Exit:** the selected AI can explain and propose permitted work, and humans demonstrably control acceptance and execution decisions. Deterministic scope, policy, human approval and orchestration remain authoritative. AI activation does not block ordinary recovery.

### Stage 15 — Go APIs and operational console

**Outcome:** a user can manage authorized recovery through an API/console using the same contracts as CLI/workflows.

Public exercise APIs belong to the primary control-plane repository. **Harbor Lens** in `harbor-lens` owns the synthetic sandbox and public exercise experience. Managed governance and incident features require private APIs and private UI artifacts. The website stays in `storm-harbor-app`. See the [Harbor Lens plan](SPECS-HARBOR-LENS.md) for observation, Harbor groups and approvals.

- [ ] Publish transport-neutral domain contracts and explicit versioned OpenAPI/safe error mappings before API consumers.
- [ ] Implement configurable human identity and authoritative organization/project access, including revocation and protected route/resource policies.
- [ ] Preserve secure session/MFA behavior while migrating transitional authentication/BFF runtime boundaries to Go; do not import a mandatory private identity service.
- [ ] Implement scoped inventory, configuration, plans, approvals, runs, evidence and admin operations, including files/exports/counts/bulk/traversal.
- [ ] Make the guided UI edit/explain the same versioned YAML instead of maintaining a second workflow definition.
- [ ] Maintain all configured UI locale catalogs, RTL/accessibility and clear delivered/planned capability labels; public Pages output continues to exclude authenticated/API routes.
- [ ] Validate real user journeys against authoritative backend outcomes using isolated runtime dependencies, not dashboard mocks as proof of recovery.
- [ ] Measure required coverage dimensions independently under the owning guidance; keep unmeasured Go branch/line or legacy application gaps explicit rather than claiming compliance from native statement coverage.

**Exit:** an organization/project-isolated user journey reaches real backend outcomes with appropriate contract, integration, browser and security evidence. Static website publication does not qualify the authenticated application.

### Stage 16 — Operational qualification and supported releases

These controls are developed from Stage 02 onward. This stage is the final qualification of the supported capability, not a deferred introduction of security or observability.

- [ ] Operate the control plane, identity, backups/decryption and evidence outside the modeled failure domains; verify degraded/emergency paths.
- [ ] Distinguish startup, liveness, dependency readiness, worker readiness and business recovery health. Bound shutdown and leave unfinished work resumable.
- [ ] Emit structured sanitized production events and separate security audit decisions; control verbosity and exclude unrestricted request/provider bodies.
- [ ] Define bounded-label Prometheus/OTLP signals for queues/controllers, dependencies, denied operations, recovery outcomes and cleanup; protect metrics access and avoid customer identifiers/high-cardinality secrets.
- [ ] Publish checksums/provenance/SBOM as applicable, pin action/runtime/dependency inputs, verify vulnerabilities and prevent release-tag/artifact replacement.
- [ ] Qualify the first [public CLI container](operations/releases.md#public-container-images) for GitHub Container Registry. Bind the verified native release to its packaging revision, review all layers, attest the image digest, verify anonymous retrieval and rerun offline acceptance by digest. Keep the private Harbor Lens registry separate.
- [ ] Validate rate/cost/resource limits, state-store durability, backups, replay/concurrency, upgrades, rollback, load and dependency outage behavior.
- [ ] Maintain operator runbooks, support boundaries, incident response, vulnerability disclosure and compatibility/release policy.
- [ ] Qualify only supported scenarios/platforms with executed acceptance and honest coverage measurements; report missing/skipped scenarios separately.
- [ ] Obtain the required owner/customer approvals before enabling scheduled or real recovery operations; no release label enables mutation implicitly.

**Exit:** a supported release has a bounded support matrix, reproducible evidence and exercised operational ownership. Alpha availability is not production qualification.

### Stage 17 — Community, funding and CNCF readiness

This is an independent track. Sponsorship never grants product authorization, private data access or implicit support/SLA entitlements.

- [x] Publish contribution, conduct, security, maintainer and informational funding guidance.
- [ ] Complete owner-controlled receiving-account/onboarding verification and agree contribution currency, recurrence, amounts and terms.
- [ ] Validate hosted payment flows in test mode without real charges; publish only verified live destinations when authorized.
- [ ] If future product entitlements require payment events, deliver signed/replay-bounded durable webhook acceptance and idempotent reconciliation separately.
- [ ] Collect real implementation, governance, licensing, adopter and recovery evidence for CNCF readiness.
- [ ] Check current foundation eligibility/application and legal requirements before submission; affiliation is claimed only after actual acceptance.
- [ ] Track funding activation separately in [community #3](https://github.com/Storm-Harbor/.github/issues/3) and the [readiness guide](community/cncf-readiness.md).

## 5. Cross-cutting gates for every executable delivery

- [ ] Build and test the public exercise distribution without private modules, credentials or subscriptions. Inspect CLI commands, OCI layers, dependency lists, generated callers and browser assets for proprietary implementation or incident execution paths. Test private builds and entitlements in their owning repositories.
- [ ] Before enabling managed exercises, verify the monthly organization allowance at 999, 1,000 and 1,001 minutes. Test concurrent runs across repositories, retry accounting, isolation between organizations and monthly renewal. Define the time boundary, rounding and handling of interrupted runs. Protect cleanup and evidence when the allowance runs out. Keep operational recovery authorization separate.
- [ ] Define trial scope, expiry, cancellation and safe cleanup before activation. Keep trial credentials, evidence and isolated targets separate from live recovery. Do not equate payment, trial status or sponsorship with authorization.

Before enabling an operation, its owning issue must prove the applicable items below. They apply to retries, background work, callbacks, caches and extensions as well as initial requests.

- [ ] Effective scope comes from authenticated identity and authoritative membership/policy; it is enforced before persistence, retrieval or provider calls.
- [ ] Reads/writes/counts/existence checks/bulk/traversal, jobs, caches, idempotency, files and evidence preserve the same organization/project boundary.
- [ ] Revocation, wrong scope, colliding IDs, concurrent context changes and explicit administrative operations have negative acceptance scenarios with no foreign data/effects.
- [ ] Secrets/private knowledge remain outside default output and public artifacts; resource references and metadata follow customer disclosure policy.
- [ ] Timeouts, cancellation, bounded retries/backoff and unknown-outcome reconciliation are owned at adapter boundaries; deterministic denial is not retried.
- [ ] The exact mutation plan, target, adapter/controller versions and recovery point are approved; altered inputs invalidate approval.
- [ ] Source protection and deletion ownership use actual identities and authoritative records, not aliases or labels alone.
- [ ] Cleanup/expiry is independently authorized, tested under partial failure and disabled for retained targets unless a separate explicit action is approved.
- [ ] The kill switch, isolated runner placement, external vault/KMS and independent emergency/evidence paths meet the scenario's failure model.
- [ ] Evidence proves business/data recovery, RTO/RPO and cleanup outcomes; process uptime, a valid YAML or a green job alone is insufficient.
- [ ] Tests use synthetic data and isolated Testcontainers for applicable owned dependencies; provider acceptance uses explicitly approved sandboxes, never implicit production execution.
- [ ] Required coverage and executed/required/passed scenarios are recorded without treating unmeasured dimensions or mocked dependencies as integrated proof.

## 6. Acceptance scenarios to carry into owning issues

| Area | Required examples |
| --- | --- |
| Configuration | Valid exercise/restore; create/existing; malformed/unknown/duplicate fields; oversized/deep documents; type/alias attacks; safe errors |
| Scope | One actor in two organizations/projects; guessed/colliding IDs; switched/concurrent context; revoked membership; scoped traversal/counts/bulk/jobs |
| Identity/vault | Wrong issuer/audience/workflow/repository; expired/revoked credentials; denied alias/version; unavailable vault/KMS; no persistent secret material |
| Planning | Unsupported provider mapping; same real source/target under different aliases; stale recovery point; changed plan; expired/revoked approval |
| Execution | Duplicate/replayed event; concurrent lease; cancellation/kill switch; timeout; provider outcome unknown; status-store failure; restart/resume |
| Target/cleanup | New/existing GCP target; wrong parent/billing/quota project; denied API/IAM; partial creation; failed cleanup; pre-existing/shared/retained resource protection |
| Recovery | Backup integrity/decryptability; application revision and dependency health; business validation; RTA/RPA against RTO/RPO; cutover/rollback gates |
| Resilience | GitHub/source/primary control-plane/region/provider unavailable; independent identity, backups and evidence; no permission bypass |
| AI/extensions | Cross-project retrieval denial; prompt injection; bounded CLI/tool schema; no private fallback egress; operation with AI disabled; controller conversion/crash |
| Repository dashboard | Actual host access control; no private artifacts via direct URLs/search/JSON/diagrams; all terminal run outcomes; scoped gap evidence; concurrent updates; stale/failed publication; rebuild from independent evidence |
| Console/operations | Real authorized API outcomes, accessibility/RTL, safe exports/evidence, protected metrics, graceful shutdown, upgrade/rollback and supported-platform evidence |

## 7. Delivery and progress rules

1. Before runtime implementation, create the owning native Journey/Epic and repository delivery issues with concrete scope, dependencies and focused-hour estimates. Future stages without owning issues are planned work, not active implementations.
2. Every delivery has assignee, native Feature/Bug type, labels, Priority, Size, Estimate, Workspace, Product and Status in the maintainer project. Public contributors follow public issue/release links; maintainer project access is separate.
3. Use the issue branch, English Conventional Commits, synthetic fixtures and one versioned owner for shared semantics. Complete producer checks, manual merge and immutable publication before consumer implementation.
4. Record acceptance scenarios and required metrics before coding. Reuse equivalent passing evidence for the same candidate; repeat checks when relevant source/dependency/toolchain changes, failures or unresolved concerns require it.
5. Prepare a concrete PR with exact validation and deployment/compatibility boundaries. The user reviews and merges manually; no automatic merge is enabled.
6. After merge, verify the delivered revision, deployment/release and public or private acceptance appropriate to that outcome. Reconcile issue closure and project fields only after all gates are satisfied.
7. Keep one current owning-issue checkpoint with timestamp, revision, accepted decisions, evidence, actual blockers and next bounded action. Complete Journey/Epic records only after their descendants and acceptance gates are complete.
8. Update this ledger, Getting Started and executable examples with each accepted capability. Do not mark planned commands, policies, controllers or cloud adapters as available because their design text exists.

### Immediate sequence

1. Prepare the [integrated tabletop](getting-started/checkout-rehearsal.md) under [#85](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/85), then hold the separately authorized [human session](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/86). Keep AI off. Use the offline CLI for configuration checks only.
2. Refine and publish versioned exercise, evidence, approval and verdict contracts. Qualify a deterministic Go evaluator for the three modes, stale and conflicting evidence, scope mismatch, cancellation, revocation and linked retests.
3. Use reviewed results in [Harbor Lens](SPECS-HARBOR-LENS.md). Show exposure, evidence gaps, continuity, blockers, owner decisions and retest history separately. Verify all 25 locales, keyboard access and right-to-left layouts.
4. Qualify App installations and federated workflow identity, reusable workflows and journey generation. Scope read-only discovery and AI proposals through Stages 04A and 07. Support opt-in Maya, another conforming provider or disabled assistance. Humans approve the exact plan.
5. Qualify a disposable GCP exercise and collect real measurements with synthetic data. Prepare the independent Signal Echo reference exercises in parallel under Journey #28 and Epic #29. Approve each target separately.
6. Preserve independent acceptance for extensions and additional clouds. Keep managed corporate governance, incident assistance and operational recovery in private commercial implementations.

The public plan deliberately uses generic adopter placeholders. The owner-approved private repository name, internal workspace/project bindings and customer-specific adoption decisions are maintained in private notes and later in the customer's private repository.
