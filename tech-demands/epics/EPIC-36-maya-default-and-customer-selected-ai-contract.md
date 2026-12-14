# Epic 36 — Maya default and customer-selected AI contract

Parent: [Journey #35](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/35). Native lifecycle: [Epic #36](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/36). GitHub holds live status and estimates. The initial four focused hours roll up documentation child [#37](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/37); future runtime work is separately estimated.

## Accepted scope

- Make AI central across opted-in analysis, manifest/journey proposals, tests, gap analysis and recovery assistance.
- Default to Maya while allowing a conforming customer-selected agent/provider or disabled AI. Separate adapter, provider, model and reasoning selection.
- Keep Maya proprietary and closed source: authorized versioned API integration, separate access/entitlement/license terms, reviewed adapter distribution rights and no private source/assets in open-source repositories or releases.
- Preserve human interaction and attributed decisions at consent, proposal review and exact-plan execution gates. Human rejection/correction, renewal after material change and emergency approval are explicit behaviors.
- Define the provider-neutral versioned task/proposal and human-decision contracts before implementing consumers; pin compatible published producers and preserve independent Maya ownership/context.
- Keep knowledge, repository access, egress, tools, evidence and secret bindings private and scoped. AI cannot self-approve, broaden permissions, silently switch providers or acquire unrestricted tools.

## Initial delivery and acceptance

Documentation #37 aligns SPECS, architecture, accepted decisions and entry points, records cross-owner coordination, and passes strict MkDocs/source checks. Implementation remains planned. This delivery does not install an App, run inference, ingest repositories, activate Maya or call cloud/vault/execution tools.

Later owning deliveries qualify the task/decision schemas, trusted scope and capability mapping, per-adapter isolation, human-decision consumption, egress/retention/cost policy, durable evidence and real execution controls. No passing documentation check substitutes for those gates. Use the [AI contract](../../docs/architecture/ai-providers.md) and [stage checklists](../../docs/SPECS-CONTROL-PLANE.md) for accepted semantics.
