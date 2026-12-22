# Platform contract

This contract describes the wider product. The [edition boundary](editions-and-governance.md) limits the public implementation to exercises. Operational recovery assistance and execution require separate private implementations. Describing a restore target in a shared contract does not authorize an operator or enable incident execution.

This is the accepted product direction. The repository currently contains documentation, a GCP-specific configuration example and safe Node.js simulations. It does not yet implement the Go runtime, multicloud adapters, extension registry or Kubernetes CRDs described here.

The first provider-neutral Go configuration producer is published as immutable [v0.1.0-alpha.1](https://github.com/Storm-Harbor/storm-lib-recovery-contracts/releases/tag/v0.1.0-alpha.1), with evidence in [storm-lib-recovery-contracts #1](https://github.com/Storm-Harbor/storm-lib-recovery-contracts/issues/1). It validates intent offline; App/executor integration and recovery remain planned. Follow [Getting Started](../getting-started/index.md), the [full plan/checklists](../SPECS-CONTROL-PLANE.md), [GitHub execution](github-execution.md), [external secrets](external-secrets.md) and the [accepted decisions](accepted-decisions.md).

## Independent organizations and private projects

Storm Harbor is a reusable, organization-independent recovery control plane. No specific identity provider, cloud account, source repository or knowledge service is required.

An organization can authorize selected private repositories without making their contents public or transferring them to the Storm Harbor GitHub organization. Every installation, resource, query, task, cache entry, credential reference and evidence bundle must carry an effective organization/project scope. Cross-scope access requires an explicit policy decision and independent authorization checks.

The public project contains source code, schemas and synthetic examples. Customer repositories, resource inventories, prompts, knowledge bases, secrets and operational evidence are private by default. Public telemetry and demonstration artifacts must use synthetic or expressly approved data.

## Cloud-independent and multicloud recovery

The domain models services, environments, resources, dependency edges, recovery points, objectives, policies, plans, runs and evidence independently of a cloud vendor. Provider identifiers remain namespaced opaque references; the core must not require a GCP project ID or another vendor's account structure.

| Adapter target | Provider-specific boundary | Current implementation |
| --- | --- | --- |
| AWS | accounts, regions, identities and service APIs | planned |
| Azure | tenants, subscriptions, regions and service APIs | planned |
| DigitalOcean | teams, projects, regions and service APIs | planned |
| Oracle Cloud Infrastructure | tenancies, compartments, regions and service APIs | planned |
| Google Cloud | organizations, folders, projects, regions and service APIs | GCP-shaped mock contracts only |

One journey may span multiple providers. Recovery from one provider to another is allowed only when the selected adapter versions declare compatible export/import, data, networking, identity and validation capabilities. A generic resource kind does not make managed services interchangeable. Unsupported mappings fail during planning, before approval or mutation.

The control plane and evidence store must survive the selected failure domains. A different project or region is insufficient for an explicitly modeled provider-wide outage; that scenario needs an independently available control plane, identity, backups and evidence path.

## Declarative YAML journey

The versioned YAML contract drives both CLI and guided UI. The UI edits and explains that contract instead of maintaining a second workflow definition.

1. Declare organization/project scope and authorized sources.
2. Connect provider and identity adapters using secret references. For AI assistance, explicitly opt in to Maya (the default) or a customer-selected conforming adapter and approve its scope/data policy.
3. Discover inventory and confirm ownership and dependencies.
4. Define recovery objectives, targets, policies and permitted resource kinds.
5. Validate schemas and capabilities; resolve all sources and plugins to immutable revisions.
6. Build a dependency-ordered plan and exercise it in an isolated target.
7. Obtain an authenticated human decision approving the exact plan digest, target, action scope and expiration. Changed material inputs, expiry or revocation require a new human decision.
8. Reconcile recovery phases with bounded retries, health gates and cancellation.
9. Verify service behavior and [RTA/RPA against RTO/RPO](../SPECS-RECOVERY-METRICS.md), retain evidence, then continue discovery.

Configuration describes intent; status records observation. Reconciliation must be idempotent and may not repeat an external mutation merely because a status write failed. Credentials are never embedded in YAML. Configuration grants no permission by itself.

The current `dr.config.example.yaml` and schema remain the legacy GCP simulation contract. The provider-neutral resource API requires a new version, migration tooling and compatibility fixtures; changing a provider enum alone would misrepresent support.

## Go runtime baseline

Go **1.26.x** is the official language/release line for new applications, APIs, the control plane, controllers/operators, agents, CLI tools and SDKs. Go repositories must validate formatting, vet, build, OpenAPI where applicable, and meaningful tests with race/coverage collected in one equivalent execution.

Existing Node.js simulation scripts and the Next.js authentication/BFF scaffold are transitional implementations. Their replacement needs behavior and contract parity before retirement. Static website HTML/CSS/JavaScript and frontend build tools do not introduce a Node.js production runtime. Technical documentation remains in English; the public product website supports 25 locales.

## Human-directed AI as a product pillar

AI is a central product capability for opt-in repository analysis, recovery manifest/journey proposals, test/exercise design, gap analysis and recovery assistance. Maya is the default integration; each customer can explicitly select another conforming AI, RAG API or bounded CLI, or disable AI. The project controls endpoint, identity, permitted tools, data classes, retention and egress. Its knowledge base can stay inside its own environment, returning only authorized minimal results. Selecting a default neither enables analysis nor authorizes data export.

No complete knowledge-base replication, cross-tenant retrieval, unrestricted shell, background provider fallback or unapproved external prompt export is allowed. Outputs remain untrusted proposals until schema/reference validation and the applicable review pass. Evidence keeps redacted decisions and provenance, not raw retrieved documents by default.

Human interaction and validation always remain part of the assisted journey. A human accepts, corrects or rejects proposals and approves the exact exercise/recovery plan, target and limits. AI cannot approve itself, change an approved plan or decide an emergency action. Deterministic steps execute only within a valid human approval; material changes, expiry or revocation require renewed review.

Maya's integration remains under development. Storm Harbor owns the provider-neutral AI port, product scope, approval, orchestration and evidence; Maya's independent owner supplies its versioned capability and reuses the existing Storm Harbor context. Neither its private implementation nor an internal identity service is a prerequisite for other adopters. Deterministic recovery and an already approved frozen plan must operate when AI is disabled or unavailable. See the [AI tasks, human-decision gates and ownership](ai-providers.md).

The exercise core is open source. Maya is proprietary and closed source. Its code remains outside the open-source distribution. The integration uses an authorized versioned API/contract, with separate access/entitlement/license terms and reviewed adapter distribution rights. The Storm Harbor license does not relicense Maya code or grant access to its implementation.

## Custom resources and controllers

Organizations can extend the declarative model with versioned resource definitions and Go controllers. See [Resource extensibility](extensibility.md). Native Kubernetes CRDs belong to the Kubernetes adapter; the external control plane does not require Kubernetes as its persistence or API substrate.
