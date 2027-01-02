# Epic 36 — Maya default and customer-selected AI contract

Parent: [Journey #35](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/35). Native lifecycle: [Epic #36](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/36). GitHub holds live status and estimates. Initial focused-hour rollup is fourteen: six for expanded documentation child [#37](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/37) and eight for discovery producer [#39](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/39). The umbrella has no independent effort; further runtime work is separately estimated.

## Accepted scope

- Make AI central across opted-in analysis, manifest/journey proposals, tests, gap analysis and recovery assistance.
- Default to Maya while allowing a conforming customer-selected agent/provider or disabled AI. Separate adapter, provider, model and reasoning selection.
- Keep Maya proprietary and closed source: authorized versioned API integration, separate access/entitlement/license terms, reviewed adapter distribution rights and no private source/assets in open-source repositories or releases.
- Preserve human interaction and attributed decisions at consent, proposal review and exact-plan execution gates. Human rejection/correction, renewal after material change and emergency approval are explicit behaviors.
- Define the provider-neutral versioned task/proposal and human-decision contracts before implementing consumers; pin compatible published producers and preserve independent Maya ownership/context.
- Keep knowledge, repository access, egress, tools, evidence and secret bindings private and scoped. AI cannot self-approve, broaden permissions, silently switch providers or acquire unrestricted tools.
- Generate reviewable onboarding proposals from selected Git declarations plus explicitly authorized infrastructure metadata. Temporary read-only collection, proposal writing and recovery execution have separate capabilities.
- Bind [federated discovery #89](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/89) to one explicitly enrolled environment and a matching native GitHub App workload policy. Start with development only. No supplied credentials or inherited approvals. A human reviews the first exercise draft before any separate execution decision.
- Verify [one use per approved attempt #91](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/91) with an audience specific to discovery and shared replay protection. Require independent native App proof. Preserve the separation between job identity, human consent and later permissions.
- Enforce Maya's no-sensitive-data admission policy before any model/tool/RAG/memory/log boundary, including local models. Human consent cannot waive it; uncertain eligibility denies and pseudonyms alone are not anonymity.

## Initial delivery and acceptance

Documentation #37 aligns SPECS, the assisted onboarding guide, architecture, accepted decisions and entry points, records cross-owner coordination, and passes strict MkDocs/source checks. Producer #39 implements only bounded structural discovery/evidence semantics in the core Go owner, with meaningful contract/race/coverage checks. Neither delivery installs an App, runs inference, ingests real repositories, activates Maya or calls cloud/vault/execution tools.

Later owning deliveries qualify the task/decision schemas, trusted scope and capability mapping, per-adapter isolation, human-decision consumption, egress/retention/cost policy, durable evidence and real execution controls. No passing documentation check substitutes for those gates. Use the [AI contract](../../docs/architecture/ai-providers.md) and [stage checklists](../../docs/SPECS-CONTROL-PLANE.md) for accepted semantics.
