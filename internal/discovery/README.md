# Bounded discovery contracts

Owning delivery: [#39](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/39), under Journey #35 / Epic #36. This is the first internal Go producer for the owner-approved Git + read-only infrastructure onboarding direction. It is not a released collector or a Maya adapter.

## Available source behavior

The internal contract version is `discovery.stormharbor.io/v1alpha1`. `Request.Validate(expectedScope)` validates bounded read-only intent against an independently supplied local expected scope. `Snapshot.Validate(request, expectedScope, now)` validates correlated source/evidence references, collection timestamps/freshness, reported bounds and explicit incomplete-source gaps. The package reuses `recovery.Scope` from the pinned `storm-lib-recovery-contracts v0.1.0-alpha.2` module.

These transport-neutral Go records remain internal. The CLI does not import this package. The [PostgreSQL adapter](postgres/README.md) implements project membership. Declaring a `git`, `cloud` or `kubernetes` source kind does not implement its connector.

| Record | Semantics |
| --- | --- |
| Request | Logical ID, expected organization/project, read-only mode, consent/policy references, selected source bindings/revisions and limits |
| Source | Logical scoped alias/binding; a Git source requires a lowercase full 40-character commit revision; provider/namespace/path bindings resolve privately in a future adapter |
| Source result | Complete, partial or unavailable collection with the selected Git revision and inspection time; complete does not mean healthy |
| Observation | A unique evidence reference plus asset/source aliases, coarse kind and declared/observed/inferred/unknown basis; conflicting observations can coexist for the same asset |
| Dependency | Existing endpoint assets and bounded evidence references; a non-unknown claim requires non-unknown evidence for both endpoints. Inventory cycles remain representable; this is not an executable journey DAG |
| Gap | Stable typed code and scoped source/evidence references, including partial/unavailable collection, drift, unconfirmed dependencies, missing objectives and unverified recovery points |

Partial/unavailable source results require a matching gap. Unavailable sources can contribute only unknown observations. Missing/denied/partial collection is never converted into absence or successful recovery. Multiple declarations/observations are retained rather than merged into an asserted truth. Structural validation does not attest that any source report is authentic or correct.

## Initial conservative ceilings

- 1–32 selected sources, with distinct aliases and no duplicate kind/binding/revision tuple.
- 1–1,800 seconds of collection duration and 1–86,400 seconds of allowed collection age.
- 1–10,000 observation records, at most twice that number of dependency records, and a bounded gap count.
- 1 byte–4 MiB declared aggregate collection budget; non-negative reported bytes within that budget.
- Up to 32 evidence references per dependency/gap. Logical aliases have at most 63 lowercase ASCII letters/digits/hyphens, beginning with a letter.

The collector must enforce actual bytes/resources/time before and between reads. Checking reported counters is not an input/network enforcement gate. Source inspection times must fall within the bounded collection window ending at snapshot capture; snapshot capture cannot be in the future or older than the requested maximum age at assessment. This does not prove provider consistency, source/resource freshness or backup age. A stale assessment is rejected without deleting historical evidence.

## Trust and data boundaries

### Effective scope before consent

Delivery [#45](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/45) adds the internal `CollectionAuthorization` entry point. The inbound adapter supplies the verified human's canonical actor reference and a selected organization/project pair. The entry point validates the discovery request against that pair and checks current membership and discovery policy before the consent lookup. The authority must return the exact actor, organization and project, including active membership and explicit discovery permission.

Each attempt reads a current decision. A removed permission, revoked membership, foreign response, cancellation or unavailable authority stops the attempt before consent. The membership port requires an authoritative implementation that observes expiration and revocation. These source-level checks use synthetic fixtures. Identity verification, the production membership store and enforcement between collection reads require their own wiring and acceptance.

### Selected GitHub repository and revision

For GitHub sources use `NewGitHubAuthorization(collection, access).Check(ctx, principal, request, target)` from [#66](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/66). The composition root supplies trusted membership, consent and repository authorities. Generic collection checks alone cannot authorize a GitHub read.

1. An authenticated inbound adapter supplies the verified principal and target separately from the request. Map a configured host to a stable local key. Use positive App, installation, owner and repository IDs. Display names, repository URLs and branch labels cannot identify the target.
2. Select exactly one Git source by alias and full nonzero commit. Verify membership and the complete approved request before consulting the repository authority.
3. Resolve the immutable private binding by principal, consent, policy and source. The lookup excludes the target IDs so the authority must derive them independently. A moved or reused alias requires new approval. Confirm the current installed App, explicit repository selection, contents read access and permission for that commit. The authority must reject suspended, removed, expired and revoked access, honor cancellation and enforce a bounded timeout.
4. Compare the returned scope, source and all repository identifiers. Recheck both time windows after lookup. Each must still cover the entire collection duration. A denied or missing grant returns `COLLECTION_DENIED`. Unavailable access returns `GITHUB_ACCESS_UNAVAILABLE` without carrying upstream details.

The decision covers one source at collection start. Recheck on retries. The live adapter must authenticate delivery, stop replay, enforce approved paths and reauthorize at each bounded read. No installation, repository fetch, token issuance or AI transfer occurs here.

### Development and federation policy

[#89](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/89) requires three independent inputs for the same binding.

1. The trusted inbound adapter supplies `GitHubWorkload` only after verifying native GitHub App workload federation, issuer, audience, freshness, replay controls, protected caller, environment and pinned reusable workflow. This Go type carries only resolved references and decision metadata. Never bind it to a transport payload. Setting the method string cannot authenticate a job.
2. The consent authority returns the immutable `CollectionConsent.GitHubPolicy` that the human reviewed. The request binds the source revisions. The policy binds the journey intent, environment, paths, federation policy, DR repository and workflow revisions. Use immutable project-local keys for issuer-verified identities and protected policy records. Do not re-resolve historical consent from mutable defaults.
3. The access authority independently returns `GitHubAccess.CurrentPolicy` for the scoped source. Confirm the private App is owned by that organization, installed there, restricted to read-only access and covered by an active matching policy. Confirm development classification and explicit enrollment from current protected records. An environment name cannot establish either fact.

The three bindings must agree exactly. Only a manual dispatch from a distinct DR repository under the same installation qualifies. The workload must be current both before and after the access lookup. Consent and access must still cover the collection duration. Reject any other authentication method, including a supplied token. The check consumes no credential and implements no OIDC verifier. Keep all records inside the protected control plane and out of AI, logs, Git and evidence exports.

### Single-use inbound adapter

Use `githubactions.Verifier.Check` from [#91](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/91) before the domain decision. It obtains a signed assertion through the trusted job source. Never decode a dispatch, issuer key set or policy from user input. An authoritative dispatcher must resolve the verified human, exact issuer subject, actor ID, caller and workflow pins, environment protection, policy, selected source and request into an immutable record. Assign an independent random 32-byte challenge per approval. Do not reuse the challenge across bindings.

The pilot accepts RS256 from the GitHub Actions issuer, a single exact discovery audience, whole-second time claims, string IDs and the protected branch claim. Both the dispatch window and assertion lifetime are capped at ten minutes. Supply a trusted, expiring issuer key snapshot. Reject unknown keys. Never use assertion-supplied key endpoints. A production key source must independently authenticate the issuer, refresh its keys, handle rotation and stop on stale or uncertain trust.

The [PostgreSQL replay adapter](postgres/README.md) consumes the challenge and issuer-scoped assertion identifier before confirmation. The native policy authority must independently resolve the protected record by digest and confirm current native GitHub App federation for that caller, policy, run and attempt. A job identity alone cannot do this. The domain authorization checks consent and current bindings again. The adapter returns only the outcome. Trusted dispatch, issuer refresh, job identity acquisition and native App confirmation are still separate runtime dependencies.

### Human consent before collection

Delivery [#42](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/42) adds the internal `ConsentGate`. Its caller supplies the canonical human actor and effective scope from an authenticated inbound boundary. The gate validates the request against that scope before consulting the authority. Its lookup carries the actor, organization, project and consent reference. The authority reads current membership, policy, selected source permissions and the approved request under the same scope.

A decision applies to the exact approved request, including source order, Git revisions, bindings and limits. Source bindings and policy references need immutable revisions in the authority adapter. Authorization covers a window that starts at `ValidFrom` and ends at `ExpiresAt`. The gate samples server time after the authority lookup and requires the entire collection duration to fit in the remaining window. Wrong-scope inputs are rejected before lookup. Missing, revoked, expired and mismatched consent share a typed denial, and authority errors return a safe dependency outcome.

The gate checks permission to start collection at the time of each call. Wiring is pending for authenticated identity, authoritative persistence, workload token exchange, and enforcement between source reads and across revocation. Each future adapter must bound its lookup using the request context. A successful decision belongs to collection only. Proposal publication, admission to Maya and exercise execution each require their own authorization.

The caller supplies expected scope separately. Validation does not authenticate that caller, resolve or verify a human consent/policy reference, authorize a source or grant IAM access. The logical request ID is correlation, not approved-plan identity, replay resistance or idempotency. Actual identity, revocation, source selection, approval consumption and durable evidence need authoritative ports and their own acceptance.

All records remain on the protected customer control plane. They contain no raw source/state, arbitrary provider payload, secret value or free-form metadata slot, but identifiers and topology can still be sensitive. Neither structural validity nor alias substitution proves non-sensitivity/anonymization. These records must never be passed directly to Maya. Its independent pre-admission policy rejects sensitive/uncertain data before any model, tools, RAG, memory or logs, even in local models; human consent cannot waive it. The reviewed eligible projection/Maya mapping remains a later contract and consumer delivery. No proprietary Maya source, corpus or private client dependency is incorporated here.

Go violations expose stable code, module, category and localization key only. They never echo supplied identifiers, resource paths or canary values. Presentation/transport mapping remains an outer adapter responsibility.

## Validation and integration order

`make check-go` performs formatting/static checks, one combined race/statement-coverage execution, existing CLI executable acceptance, build and module integrity. The discovery scenarios cover scoped/foreign requests, immutable references, limits, source completeness/provenance, contradictory/unknown facts, relationship/gap reference integrity, safe errors and concurrent expected scopes. Independent branch/line coverage remains unmeasured.

After manual source review/integration and versioned compatibility decisions, later owning deliveries implement trusted App/consent/private bindings, pinned collection jobs/temporary identity, read-only Git/GCP adapters and actual limit/cancellation/evidence enforcement. Separately qualify data admission, the proprietary Maya API mapping, human proposal review/private PR writing and exact-plan execution approval. No passing contract test proves those runtimes, a provider connection, AI safety or recovery readiness.
