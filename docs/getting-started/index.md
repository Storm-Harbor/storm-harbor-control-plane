# Getting started

Start here to follow Storm Harbor while it is being built. The intended experience is a private configuration repository, an organization-installed GitHub App and versioned Go executors running in GitHub Actions or customer-owned runners. The configuration describes intent; independent identity, policy and provider checks authorize each operation.

Use the [complete plan and checklists](../SPECS-CONTROL-PLANE.md) to follow every implementation/adoption stage, its dependencies and its acceptance gates.

The accepted [assisted onboarding](assisted-onboarding.md) combines authorized Git sources and temporary, read-only infrastructure discovery to propose manifests, journeys and tests. The customer reviews and decides; the integration is under construction, not a live import command.

## What you can use today

**Start with the [integrated checkout rehearsal](checkout-rehearsal.md).** In 60 minutes, identify what could expose orders before an incident, assess recovery options and record the service owner's decision. Give participants the [blank record](checkout-record.md). The facilitator uses a [separate guide with answers](checkout-facilitator.md).

For a narrower exercise, allow 45–60 minutes for the [recovery point walkthrough](guided-exercise.md). Both exercises use fictional observations and the same local simulator. Neither requires a cloud account.

See [Exercises, governance and incident recovery](../architecture/editions-and-governance.md) to choose between one private repository and separate departmental repositories. The free edition covers exercise preparation, rehearsal and review. Live incident support and execution are commercial capabilities under development.

| Capability | Availability |
| --- | --- |
| Public website and English documentation | Published |
| Credential-free GCP-shaped simulations | Available in this repository; see [simulation pipelines](../operations/pipelines.md) |
| Go configuration contracts | [Recovery contracts v0.1.0-alpha.2](https://github.com/Storm-Harbor/storm-lib-recovery-contracts/releases/tag/v0.1.0-alpha.2) validate and normalize declarations offline |
| Offline Go CLI | [Storm CLI v0.1.0-alpha.2](https://github.com/Storm-Harbor/storm-harbor-control-plane/releases/tag/v0.1.0-alpha.2) ships `storm validate` and `storm digest`. [Verify and run the CLI](offline-cli.md) |
| GitHub App installation, published executor binaries, vault resolution, project provisioning and real recovery | Planned; no installation link or production recovery command is available yet |
| Continuous controller, custom resource registry, Kubernetes CRDs and private AI adapters | Planned |
| Human-directed AI assistance: Maya default or a customer-selected integration | Accepted central product direction; opt-in analysis, manifest/journey proposals, test and recovery assistance are planned, with mandatory human decisions |
| Per-repository recovery dashboard, historical reports, gap checklist and diagrams | Accepted design; [adoption/publication guide](recovery-dashboard.md), not implemented |

The [Journey #3](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/3) and [Epic #4](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/4) own this foundation. GitHub issues and linked PRs carry current delivery status; this guide describes the capability boundary. Configuration validation is not proof that recovery works.

## Follow the adoption journey

1. **Choose your boundary.** Identify the organization and project authorized to manage recovery. These product identifiers are separate from a cloud project, account, subscription or region.
2. **Choose private recovery repositories.** Use one for a shared audience, or one per department if read access differs. Keep reviewed declarations and policies there. Reference only explicitly authorized application and infrastructure repositories.
3. **Describe a safe target.** Start with an exercise. Choose a new target or an existing isolated sandbox and a logical placement alias. Set an expiry and restrict cleanup to resources proven to belong to the run.
4. **Prepare external bindings.** Keep credentials, sensitive provider identifiers and vault paths in customer-controlled systems. YAML uses scoped aliases only. Decide whether execution must stay on an isolated private runner.
5. **Review the declaration.** Use the [YAML guide](yaml.md), [policy and journey guide](policies-and-journey.md) and [GCP walkthrough](gcp-targets.md). The Go producer validates structure and scope; future adapters must validate actual identities and capabilities too.
6. **Adopt execution when delivered.** Install the future App for selected repositories, pin the executor release/digest, validate and approve an immutable plan, then run an isolated exercise and inspect evidence. These execution steps are the accepted design, not available automation today.
7. **Publish an optional private dashboard.** Choose approved hosting and audience controls, then generate run history, gaps and diagrams from safe evidence projections. Repository visibility and website visibility require separate verification; see the [dashboard guide](recovery-dashboard.md).

AI is a central product workstream. When its integration is delivered, explicitly opt in to Maya or select another conforming adapter, and approve repositories, data destination and limits. The human operator reviews proposals and approves the exact exercise/recovery plan; AI never decides or approves for them. Disabling AI preserves manual onboarding and deterministic recovery. See [AI tasks and human-decision gates](../architecture/ai-providers.md).

Maya is proprietary and closed source. Its API access and license/entitlement terms are separate from the open-source Storm Harbor control plane; Maya code is not included in the repository or release. Alternative AI and disabled-AI paths remain available design choices.

No mandatory Kubernetes cluster or Storm Harbor hosted service is required by the design. The customer chooses cloud adapters, identity, evidence storage and the permitted AI/RAG/CLI integration.

## Suggested repository layout

This is an adoption convention, not a directory discovery feature implemented by the validator:

```text
private-recovery-config/
  recovery/
    configurations/
      service-exercise.yaml
      service-restore.yaml
    policies/              # reviewed requirements; policy engine is planned
    journeys/              # recovery order/runbooks; journey resource is planned
  docs/
    ownership.md
    emergency-access.md    # procedures and aliases only; never recovery keys
  .github/
    CODEOWNERS
    workflows/             # future pinned executor integration
```

Store operational evidence in the customer's approved evidence store, outside the modeled failure domain. Do not commit evidence, state files, backups, credentials or private knowledge to a public Storm Harbor repository. Even a private configuration repository is not a credential store.

## Reading order

- [YAML structure and examples](yaml.md): the exact initial contract and its limits.
- [Offline Go CLI](offline-cli.md): reviewed source builds, local validation, output/exit behavior and publication gates.
- [Policies and recovery journey](policies-and-journey.md): what must happen before and after validation.
- [GCP targets](gcp-targets.md): creating a new project versus restoring into an existing target.
- [Recovery repository dashboard](recovery-dashboard.md): history, gap-analysis checklists, diagrams and private publication.
- [GitHub App and executor architecture](../architecture/github-execution.md): events, runners and ownership.
- [External secrets and recovery identity](../architecture/external-secrets.md): vaults, temporary access and emergency operation.
- [Accepted decisions](../architecture/accepted-decisions.md) and [roadmap](../roadmap.md): why the design looks this way and the next delivery boundaries.
