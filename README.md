# Storm Harbor Control Plane

**Checkout is back in 24 minutes. Would you reopen it?** Storm Harbor helps teams rehearse recovery, check business objectives and record the evidence behind that decision.

**Try a 60-minute tabletop.** [Start with the participant brief](docs/getting-started/checkout-rehearsal.md). Review checkout exposure before a disruption, inspect synthetic evidence and decide whether to reopen. The [facilitator guide](docs/getting-started/checkout-facilitator.md) includes the case cards and answers. The [shorter exercise](docs/getting-started/guided-exercise.md) covers the recovery point alone.

**Available tools.** [Validate YAML offline](docs/getting-started/offline-cli.md) or explore the [Harbor Lens demo](https://lens.stormharbor.io/). The local simulator checks the declared recovery point age. People assess the other evidence. Automated evaluation of continuity, [cyber resilience](docs/SPECS-CYBER-RESILIENCE.md) and [integrated exercises](docs/SPECS-INTEGRATED-RECOVERY.md) is planned.

The [open-source edition](docs/architecture/editions-and-governance.md) covers isolated exercises, including shared exercise policies and departmental repositories. Managed corporate governance, real incident assistance and operational recovery belong to separate private commercial implementations.

[![DR simulation](https://github.com/Storm-Harbor/storm-harbor-control-plane/actions/workflows/disaster-recovery-simulation.yml/badge.svg)](https://github.com/Storm-Harbor/storm-harbor-control-plane/actions/workflows/disaster-recovery-simulation.yml)
[![Documentation](https://img.shields.io/badge/docs-MkDocs-526CFE)](docs/index.md)
[![Status](https://img.shields.io/badge/status-safe%20simulation-0B7285)](#project-status)

This repository owns the **open-source exercise core**, including the offline Go CLI, future GitHub App, discovery/orchestration/adapters, technical documentation, configuration contracts and safe simulations. Storm Harbor is an organization-independent, declarative recovery control plane designed for private projects and multicloud environments spanning AWS, Azure, DigitalOcean, Oracle Cloud and Google Cloud through versioned adapters.

The [platform contract](docs/architecture/platform-contract.md) defines YAML journeys, Go 1.26.x components, extensible resources/controllers and human-directed AI. **The immutable offline CLI alpha validates configuration; it does not execute recovery.** Legacy Node simulations remain synthetic. Live App, discovery, cloud/vault, Maya and recovery integrations are under construction.

[Assisted onboarding](docs/getting-started/assisted-onboarding.md) combines selected Git declarations and explicitly authorized read-only infrastructure discovery to propose manifests, journeys and tests. Maya is the default AI and remains proprietary/closed source, outside Storm Harbor's open-source distribution; customers can choose a conforming alternative or disable AI. A human always decides. Sensitive data and credentials never enter Maya; data admission happens before the AI boundary, including local models.

The product website stays in `storm-harbor-app`. The public Go exercise implementation belongs here. **[Harbor Lens](https://github.com/Storm-Harbor/harbor-lens)** is the open-source console. Its [plan and checklist](docs/SPECS-HARBOR-LENS.md) distinguish the synthetic preview from future integrations.

The product applies a **Federated Source of Truth (FSoT)**: each system remains authoritative in its domain, while the control plane discovers, normalizes, correlates, and reconciles those sources into a unified view of readiness, RTO, RPO, plans, runs, and evidence.

## The problem it solves

DR plans are often disconnected from the actual infrastructure. Repositories describe intent, APIs expose observed state, backups live in another domain, and test evidence is scattered. The result is a difficult question to answer: **can this service be recovered now, within the agreed RTO and RPO?**

The Disaster Recovery Control Plane connects this information without replacing its original sources:

| Domain | Authoritative source | Control plane responsibility |
| --- | --- | --- |
| DR policy and plan | DR repository | validate, version, and approve |
| Desired infrastructure | Terraform repository | correlate modules, plans, and revisions |
| Terraform state | remote backend | verify availability, lineage, and drift |
| Kubernetes desired state | GitOps repository | resolve the immutable recovery revision |
| Actual cloud state | GCP APIs / Cloud Asset Inventory | discover assets and relationships |
| Actual Kubernetes state | Kubernetes API | reconcile CRDs, workloads, and health |
| Secrets | Secret Manager + KMS | store references only and use ephemeral identity |
| Evidence | external immutable storage | sign, retain, and query |
| Operational index | PostgreSQL | materialize inventory, graph, runs, and metrics |

## Architecture in one sentence

The **control plane outside the recoverable cluster** coordinates discovery, inventory, policies, and recovery; the **Operator inside Kubernetes** reconciles only Kubernetes resources through CRDs.

```text
Federated Sources          DR Control Plane              Recovery targets
GitHub / TF Backend  ───►  Discover + Correlate   ───►  GCP foundation
GCP / Kubernetes API ───►  Policy + ITSCM         ───►  Terraform
Vault / Evidence      ───►  Orchestrate + Prove   ───►  GKE + DR Operator
```

This separation avoids the paradox of hosting the recovery brain inside the cluster it must rebuild.

## Product capabilities

- GitHub App onboarding with explicitly authorized repositories;
- inventory of services, owners, environments, assets, and dependencies;
- mapping of criticality, RTO, RPO, recovery tier, and plan per service;
- provider-specific discovery through versioned cloud adapters;
- read-only Terraform drift detection and remote backend correlation;
- GitOps integration to restore FluxCD and workloads at an immutable revision;
- CRDs for Kubernetes plans, targets, and runs;
- Kubernetes Operator with idempotent control loops and observable status;
- isolated simulations with guardrails, health gates, and mandatory cleanup;
- structured evidence for each phase and a recovery-readiness score;
- adapter architecture ready for AWS, Azure, and other GitOps engines;
- human-directed AI assistance for opt-in analysis, manifest/journey proposals, tests, gaps and recovery; Maya default or a customer-selected integration, with pre-AI admission and mandatory human decisions.

The capability list describes the target product. The offline Go CLI is published; production cloud adapters, recovery execution and installable CRDs remain planned. [Resource extensibility](docs/architecture/extensibility.md), [assisted onboarding](docs/getting-started/assisted-onboarding.md) and the [roadmap](docs/roadmap.md) define the remaining deliveries.

## Recovery flow

```text
preflight → foundation → IAM → Terraform → database → GKE
          → Operator/CRDs → FluxCD → workloads → validation → evidence
```

Each transition depends on a health gate. A failure, timeout, policy violation, or kill switch stops new mutations; cleanup and evidence collection continue.

## Project status

The repository publishes an **offline validation CLI alpha and technical documentation**, alongside safe simulations. It does not expose a production recovery backend or live onboarding connection. The simulation pipelines:

- run only through manual dispatch with the literal confirmation `SIMULATE`;
- retain `contents: read` and do not request a cloud OIDC token;
- validate disposable targets, RPO, and supplied paths;
- run a deterministic phase-based mock engine;
- produce JSON evidence and a Job Summary;
- simulate AI provider/model selection without reading credentials or calling APIs;
- do not authenticate to GCP, run Terraform, or modify Kubernetes.

This makes it possible to evolve contracts, guardrails, and observability before enabling real operations.

## Run locally

The legacy simulations use **Node.js 26.6.0**. New runtime components target Go 1.26.x.

```bash
nvm install
nvm use
node --run check:runtime
node --run test:disaster-recovery
```

To simulate locally without external access:

```bash
DR_CONFIRMATION=SIMULATE \
DR_DRY_RUN=true \
DR_SCENARIO=terraform-drift \
DR_PHASES=immutable-source,backend-init,refresh-only-plan,classify,policy-evaluation \
DR_TERRAFORM_SCENARIO=resource-deleted \
node scripts/simulate-recovery.mjs
```

## Offline Go CLI alpha

Download the immutable [Storm CLI v0.1.0-alpha.2](https://github.com/Storm-Harbor/storm-harbor-control-plane/releases/tag/v0.1.0-alpha.2) for Linux amd64, macOS arm64 or Windows amd64. [Verify the package](docs/operations/releases.md#verify-before-use) before running it. To build from source instead, use Go 1.26.12.

```sh
go build -trimpath -o storm ./cmd/storm
./storm validate --file examples/exercise.yaml --organization org-example --project project-example --output json
./storm digest --file examples/exercise.yaml --organization org-example --project project-example --output json
```

See the [CLI guide and exit codes](docs/getting-started/offline-cli.md). Validation checks an explicit local expectation. The digest compares declared intent across formatting changes. Both operations run offline and grant no authority to recover an environment. Use `make check-go` to check a source build.

## Customer documentation

Follow the [complete control-plane plan and stage checklists](docs/SPECS-CONTROL-PLANE.md) for delivered foundations, prerequisites, acceptance gates and the path from offline validation to private-adopter exercises and retained recovery.

The accepted [per-repository dashboard design](docs/getting-started/recovery-dashboard.md) covers exercise/restore history, gap-analysis checklists, phase outcomes and diagrams, with approved private publication and independent evidence retention. Its generator and reusable workflow are planned.

The MkDocs portal contains an executive overview, diagrams, architecture, the federated model, inventory, ITSCM, security, CRDs/Operator, pipelines, and roadmap.

```bash
./scripts/serve-docs.sh
```

The script validates Node.js, installs locked browser build tools, creates or reuses
`.venv-docs`, installs the pinned MkDocs versions, and starts the server. Additional arguments are forwarded to `mkdocs serve`.

Open `http://127.0.0.1:8000`. The sidebar has collapsible sections and a persistent menu button on desktop as well.

To build and validate the documentation, select Node.js 26.6.0, run
`npm ci --ignore-scripts`, a strict MkDocs build, `npx playwright install chromium`
and `npm run test:docs-browser`. The MkDocs hook bundles pinned browser dependencies
locally using build-only tooling; it does not contact any recovery provider. The pinned
browser suite reads the real `site/` artifact at its configured Pages origin to
exercise instant navigation, mobile submenus, keyboard access and storage failure.

- [Documentation home](docs/index.md)
- [Interactive diagram guide](docs/product/diagrams.md): readable scale, component inspection, zoom, expanded viewing and complete textual alternatives. All 16 diagrams use the free JointJS Community/Core edition; no JointJS+ component or visitor-side diagram CDN is required.
- [Control plane architecture](docs/architecture/control-plane.md)
- [Editable draw.io XML](docs/assets/diagrams/control-plane.drawio.xml)
- [CRDs and Operator](docs/kubernetes/crds-and-operator.md)
- [Simulation pipelines](docs/operations/pipelines.md)
- [Configuration plan](config/dr.config.example.yaml)

### Publish the technical documentation

Pushes and pull requests validate the site. The current site stays online while
maintainers review a new revision. Only the canonical repository can publish.

1. Check the current protected `master` commit. Verify its successful **Go CLI**
   and **Documentation** push runs and the independent quality decision for
   that same revision. Keep the evidence with the reviewer.
2. After approval, a repository administrator records only the full lowercase
   40-character commit SHA in the repository Actions variable `PAGES_QUALIFIED_SHA`.
   This is a maintainer attestation. The workflow does not query the external
   review system. Never put reports, credentials or private links in the variable.
3. In **Actions → Documentation → Run workflow**, select `master`, enable
   **Publish** and start a fresh run. The default manual run only validates.
   The workflow checks the protected branch tip again before deployment.
4. Verify the published site and deployment record. Clear the variable after
   use or revocation and cancel any pending publication if approval is withdrawn.
   A changed tip requires a new review. A failed publication requires a fresh
   dispatch after checking the cause and confirming approval is still valid.

## Container images

The planned public registry is `ghcr.io/storm-harbor`. The [local CLI image guide](docs/operations/releases.md#public-container-images) packages the verified Linux amd64 release for offline use. Use the existing native release until a verified public image digest is available.

## Essential guardrails

- [GitHub App workload federation with a matching policy](docs/architecture/github-execution.md#mandatory-workload-identity) for every workflow acting as an App, with no supplied token or signing key
- [one environment per discovery decision](docs/getting-started/assisted-onboarding.md#start-with-one-environment), starting with development only
- no private keys in snapshots, repositories, or evidence;
- real targets subject to an approval environment and organizational policy;
- immutable source, allowlist, disposable labels, and cost/change limits;
- database restoration always targets a new instance;
- control plane and evidence store outside the recovered failure domain;
- a feature flag never replaces authorization or policy;
- every mutation must be idempotent, auditable, and interruptible.

## Next milestones

1. Publish the website, English technical documentation and community foundations.
2. Version the provider-neutral YAML/resource contracts and Go 1.26.x SDK/CLI.
3. Deliver tenant-isolated onboarding, inventory and private-source discovery.
4. Introduce cloud and optional AI/RAG/CLI adapters with explicit capability matrices.
5. Implement extensible resources/controllers, native Kubernetes CRDs and a Go Operator.
6. Prove isolated recovery, cleanup and evidence, including supported multicloud mappings.
7. Enable approved real recovery only after the published readiness gates pass.

See [sponsorship](docs/community/sponsorship.md) and [CNCF readiness](docs/community/cncf-readiness.md) for sustainability and community preparation. Storm Harbor has no CNCF affiliation at this stage.

## Contributing

Changes that introduce real operations must document the threat model, minimum permissions, idempotency, rollback, kill switch, expected evidence, and a test plan for a disposable environment.
