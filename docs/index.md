---
title: Storm Harbor Control Plane
description: Know what will recover before an incident.
hide:
  - navigation
  - toc
---

<section class="home-hero" aria-labelledby="home-title">
  <img class="home-hero__logo" src="assets/storm-harbor-logo.png" alt="">
  <div class="home-hero__content">
    <p class="home-hero__eyebrow">Declarative multicloud recovery</p>
    <h1 id="home-title">Storm Harbor <span>Control Plane</span></h1>
    <p class="home-hero__lead">Know what will recover before an incident.</p>
    <p class="home-hero__summary">A cloud-independent recovery control plane for private projects: versioned YAML journeys, Go controllers, human-directed AI and auditable recovery. Maya is the default AI, with customer-selected alternatives; people always decide. Explore the public synthetic Lens demo, validate manifests with the offline CLI alpha, and follow the planned architecture. AI integration and production recovery are still in development.</p>
    <div class="home-hero__actions">
      <a href="getting-started/" class="md-button md-button--primary">Get started</a>
      <a href="https://lens.stormharbor.io" class="md-button" target="_blank" rel="noreferrer">Explore Lens demo ↗</a>
    </div>
    <p class="home-hero__integrations">GitHub <span aria-hidden="true">·</span> Terraform <span aria-hidden="true">·</span> AWS · Azure · DigitalOcean · Oracle Cloud · GCP <span aria-hidden="true">·</span> Kubernetes</p>
  </div>
</section>

<div class="home-value-grid">
  <article class="home-value-card">
    <p class="home-value-card__number" aria-hidden="true">01</p>
    <h2>See readiness now</h2>
    <p>Turn live infrastructure, dependencies, recovery targets, and test history into one clear answer.</p>
  </article>
  <article class="home-value-card">
    <p class="home-value-card__number" aria-hidden="true">02</p>
    <h2>Find blockers early</h2>
    <p>Surface stale backups, drift, broken dependencies, and policy gaps before recovery is urgent.</p>
  </article>
  <article class="home-value-card">
    <p class="home-value-card__number" aria-hidden="true">03</p>
    <h2>Prove every exercise</h2>
    <p>Capture decisions, timings, health checks, and artifacts as auditable recovery evidence.</p>
  </article>
</div>

## One operational view. No new source of truth.

Storm Harbor reads each system where it is authoritative, maps the relationships, and continuously evaluates whether services can meet their recovery objectives. Every team keeps ownership of its domain; the control plane provides the shared view.

```joint
flowchart LR
  subgraph S[AUTHORITATIVE SOURCES]
    GH[GitHub<br/>plans and desired state]
    TF[Terraform backend<br/>runtime state]
    GC[Cloud adapters<br/>actual state]
    KA[Kubernetes API<br/>cluster actual state]
    ES[Evidence store<br/>immutable proof]
  end

  subgraph C[DR CONTROL PLANE]
    D[Discover]
    N[Normalize]
    X[Correlate]
    P[Evaluate policy]
    O[Orchestrate]
    V[Validate and prove]
    D --> N --> X --> P --> O --> V
  end

  GH --> D
  TF --> D
  GC --> D
  KA --> D
  V --> ES

  classDef source fill:#f4f4f4,stroke:#c0000d,color:#1d1d1b,stroke-width:2px;
  classDef core fill:#fbe6e8,stroke:#e30613,color:#1d1d1b,stroke-width:2px;
  class GH,TF,GC,KA,ES source;
  class D,N,X,P,O,V core;
```

!!! tip "Explore the map at a readable scale"
    Select any component to inspect its connections. Scroll the canvas, use **Fit** for an overview or **100%** for readable text, and **Expand** for a larger workspace. Every map includes a textual connection table and its source. [Read the diagram guide](product/diagrams.md).

## From signal to recovery proof

1. **Observe:** discover authorized repositories, cloud assets, clusters, backups, and policies.
2. **Assess:** connect dependencies and compare current state with criticality, RTO, and RPO.
3. **Exercise:** build an immutable recovery plan and run it through approvals, guardrails, and health gates.
4. **Prove:** preserve signed results outside the recovered failure domain.

!!! info "Built for safe validation first"
    This repository owns the technical documentation site and a safe simulation scaffold. It validates contracts, ordering, metrics, guardrails, and evidence without credentials or changes to external resources. The product website stays in `storm-harbor-app`. [Harbor Lens](SPECS-HARBOR-LENS.md) is the separate operational frontend, starting with a synthetic sandbox.

## Explore by goal

| If you want to… | Start here |
| --- | --- |
| follow the build and prepare private recovery YAML | [Getting Started](getting-started/index.md) |
| understand the product and its boundaries | [Product overview](product/overview.md) |
| understand repository and runtime ownership | [Product and repository boundaries](architecture/repository-boundaries.md) |
| see why ownership stays distributed | [Federated Source of Truth](architecture/federated-source-of-truth.md) |
| follow assets from inventory to dependency graph | [Inventory and dependencies](architecture/inventory.md) |
| understand Kubernetes recovery orchestration | [CRDs and Operator](kubernetes/crds-and-operator.md) |
| inspect safe recovery exercises | [Simulation pipelines](operations/pipelines.md) |
| compare targets and actuals | [Recovery metrics](SPECS-RECOVERY-METRICS.md) and [evidence](operations/evidence.md) |

## Platform direction

Read the [platform contract](architecture/platform-contract.md), [custom resource/controller model](architecture/extensibility.md), [private AI integration](architecture/ai-providers.md), [YAML configuration journey](configuration.md) and [delivery roadmap](roadmap.md). Technical documentation is maintained in English.
