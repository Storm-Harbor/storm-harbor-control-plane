# Human-directed AI, RAG and CLI integrations

## Purpose and current status

AI is a central Storm Harbor product pillar: it helps people understand authorized repositories, build recovery journeys, design exercises, identify gaps and work through recovery. **Maya is the default AI integration.** Each customer can explicitly select another conforming agent/provider, private retrieval API or bounded CLI, or disable AI. Repository analysis requires organization/project opt-in before any read or model egress. A default is a selection preference, not consent, credentials or an active connection.

**A human always decides.** Maya and every alternative analyze, propose, explain and assist. A human reviews proposed manifests/journeys and approves the exact exercise or recovery plan before execution. Deterministic orchestration enforces those decisions and remains operable with AI disabled or unavailable. No provider, model family, knowledge service or corporate account is mandatory.

This direction was accepted on 2026-12-14 and is tracked by [Journey #35](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/35), [Epic #36](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/36) and [documentation #37](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/37). The Go integration runtime, human-decision API and plugin registry are planned; current Node scripts only simulate provider selection and make no external calls. Selecting Maya does not mean that integration or production recovery is already available.

## Open-source product and proprietary Maya boundary

Storm Harbor is open source. **Maya is a proprietary, closed-source integration; its code will not be published as part of Storm Harbor.** Being the default AI does not place Maya's implementation under the Storm Harbor license, bundle its private code or grant source access. Maya access, entitlement and commercial/license terms are separate from using the open-source control plane; no specific price, free entitlement or active subscription is established by this plan.

Integrate only through an authorized, versioned API/capability contract and a reviewed adapter boundary. Keep Maya's implementation, private libraries, knowledge/corpora, model assets and credentials outside public repositories, packages, images, examples and CI artifacts. Do not copy, redistribute or relicense them. Public material can describe interoperability requirements and safe synthetic acceptance without disclosing private implementation. Any adapter/client dependency and its distribution rights need explicit license review before adoption; this documentation does not license private code for redistribution.

Customers can select another conforming AI integration or disable AI. Open-source Storm Harbor contracts and deterministic recovery must remain usable without Maya source code or a Maya account. Alternate integrations retain their own licenses and the same scope, human-decision and data-policy requirements.

The old Codex/Gemini profile identifiers and model strings in mock fixtures are test data, not verified current model recommendations or evidence of supported provider APIs. Production registries must validate the chosen provider's current capabilities and freeze exact adapter/model versions before activation.

## Integration contract

Each project chooses endpoint/transport, adapter version, identity reference, permitted task types and tools, input/output schemas, timeout, byte/cost limits, data classes, egress and retention policy. A CLI adapter runs in a bounded worker with a fixed executable and argument schema; it never exposes an unrestricted shell.

Every task input must pass the applicable admission policy before entering the AI boundary. For Maya this prohibits sensitive data even in local models; private placement, consent or redaction labels do not establish eligibility by themselves.

| Task | Minimum authorized input | Structured proposal |
| --- | --- | --- |
| Repository analysis | opted-in repository revisions and permitted paths | services, ownership, gaps and candidate manifest references |
| Inventory classification | selected asset metadata | service/type/criticality with provenance |
| Dependency inference | approved technical relationships | suggested edges and confidence |
| Journey creation | confirmed dependencies, objectives, target choices and policy | versioned candidate steps, prerequisites, health checks and unresolved decisions |
| Test/exercise assistance | reviewed journey, synthetic scenarios and permitted test results | success/failure scenarios, assertions, expected evidence and cleanup requirements |
| Recovery-plan review | redacted frozen plan | gaps and proposed mitigations |
| Recovery assistance | approved run/plan references and authorized redacted observations | explanations, diagnostic suggestions and changes requiring human review |
| Evidence summary | redacted phase results | findings linked to evidence references |
| Private retrieval | a scoped query and authorized context | minimal result references/excerpts allowed by the project |

Model selection, reasoning settings and task responsibility are separate concerns. Adapter capabilities are validated rather than forcing a universal reasoning enum onto every provider. Untrusted results cannot change authorization, controller code, approved targets or execution plans.

## Human interaction and decision gates

Human interaction is part of every assisted journey. The interface must distinguish observations, uncertain inferences, recommendations, proposed changes and approved instructions. Show provenance, missing inputs, consequences and alternatives so the operator can question, correct, reject or accept a proposal. Silence, a default selection, a successful schema check or an agent's confidence is never approval.

| Gate | Human decision | Independent enforcement |
| --- | --- | --- |
| Enable analysis | Approve effective scope, repositories/revisions/paths, task, data destination and limits | Authenticated membership, installation ceiling and data/egress policy before access |
| Accept a manifest/journey | Review dependencies, assumptions, gaps, objectives, target, secret aliases and candidate revision | Schema/reference validation and a constrained PR; no direct agent merge |
| Start a test/exercise | Approve scenario, exact plan digest, isolated target, actions, budget/lifetime and cleanup | Short-lived workload identity, deterministic tools and approved-plan checks |
| Recover/cut over | Approve the exact recovery plan, target, recovery point, impact and applicable cutover/rollback decisions | Execution policy, scope, idempotency, cancellation and evidence controls |
| Change or continue beyond approval | Review a material change, changed target, expired approval, revoked access or newly requested capability | Pause/refuse affected work and require a new valid human decision; no automatic plan amendment |

The future decision record must bind an authenticated human actor and effective scope to the immutable proposal/plan revision or digest, target, permitted actions and limits, decision/time/expiry, applicable policy revision and audit correlation. Define its version, replay protection, revocation and approval-consumption semantics before implementation. An AI identity, bot token, YAML assertion or model response cannot create that human decision. Do not equate configuration `inputSHA256` with approved-plan identity.

Automation can execute deterministic steps within the human-approved plan and limits. It cannot approve its own recommendations, reinterpret approval to add actions or promote a suggested rollback/cleanup into authority. Approved cancellation and cleanup behavior must be explicit in the plan; changed destructive actions require renewed review. Emergency procedures still require an authorized human and an independently audited emergency path. Model unavailability never creates emergency authority or permission for another AI provider.

## Contract ownership and Maya synchronization

Storm Harbor owns the provider-neutral AI task/proposal port, product scope, human-decision gates, plan identity, orchestration and evidence. Maya's independent owner supplies its versioned neutral intelligence capabilities and maps them through an adapter. Reuse Maya's existing Storm Harbor context; do not create an unscoped shared context or a second corpus implicitly. These responsibilities were synchronized with the parallel Maya workstream on 2026-12-14.

Before a runtime consumer is written, agree and publish compatible task/proposal and human-decision contracts. Their design must bind task identity/version, authenticated scope, consent/policy revision, selected source/input references, agent/model/version and effective settings, tools/limits, authorized destination, provenance/gaps and typed outcomes. Output is a proposal or bounded tool request, never an approval or executable authority. Both owners review the mapping and per-task capability matrix; consumers pin the published producer. Contract version identifiers, endpoint paths and wire fields remain a separate delivery rather than invented additions to the current YAML schema.

Maya and alternate adapters must pass equivalent scope, proposal, egress, human-decision and failure acceptance. Unsupported capabilities stay unavailable. Maya development can proceed in parallel; changing the Storm Harbor default neither publishes Maya nor activates a store, source index, credential, hosted inference service or recovery tool.

## Assisted repository onboarding

The owner approved the [Git + read-only infrastructure onboarding flow](../getting-started/assisted-onboarding.md) on 2026-12-14. A temporary Go collector with minimum IAM/workload identity correlates selected sources; Maya receives no tokens, direct cloud access or raw provider payloads. Collection, proposal writing and recovery execution remain separate capabilities and human decisions.

Maya admits only reviewed synthetic inputs and generic, non-sensitive technical facts. Enforce eligibility before admission to any model, including local models, tools, RAG, memory, logs and derivatives. Reject sensitive, uncertain or identifying material even with human consent. Evaluate reidentification independently of pseudonymization. Keep company source, data and raw evidence in the company environment and classify those inputs before any AI call. Required identity/scope metadata stays on the protected control plane.

The planned initial use is scoped, opt-in analysis of eligible inputs from selected repository revisions and infrastructure observations. Maya proposes structured steps, parameters and exercise assertions and reports gaps. A separate, deterministic App capability renders reviewed Storm Harbor templates from the structured proposal and the adopter's approved inputs. It validates the result and opens a PR with the journey YAML and, where required, exercise HCL and a caller workflow. Human review governs both configuration changes and the exact plan executed later. [Generated exercise files and reusable workflows](../getting-started/assisted-onboarding.md#generated-exercise-files-and-reusable-workflows)

Maya is the default adapter; that choice is separate from the owner's preferred deep-analysis model preset, an approved OpenAI GPT model with `xhigh` where the selected integration supports it. Provider, model and reasoning remain customer-configurable and are not requirements for Copilot, Claude Code or private agents. The actual agent/model must be pinned and evaluated, and unsupported settings cannot trigger a silent fallback. The [master plan's Stage 04A](../SPECS-CONTROL-PLANE.md#stage-04a-opt-in-assisted-analysis-and-journey-drafting) owns the early onboarding checklist, source references and read/proposal/execute separation. [Stage 14](../SPECS-CONTROL-PLANE.md#stage-14-human-directed-ai-for-tests-and-recovery) extends assistance to tests and recovery without transferring decisions to AI.

## Customer-selected analysis agents

The owner selected agent-independent, opt-in repository analysis on 2026-11-13 and Maya as the default on 2026-12-14. Each project can choose its approved agent through a bounded adapter. The choices below are planned integrations, not a list of already working SDK/CLI integrations or licensed account capabilities.

| Planned choice | Required integration boundary |
| --- | --- |
| Maya (default) | Approved scoped/versioned capability, project-private context, explicit opt-in and the same human-decision/proposal boundary |
| GitHub Copilot | Approved integration, entitlement/organization policy, actual model/tool capabilities and selected repository access |
| OpenAI Codex | Project-approved supported integration, explicit identity, fixed tool/input/output policy and verified data destination |
| Claude Code | Project-approved supported integration, explicit identity, fixed tool/input/output policy and verified data destination |
| Customer-owned agent or private AI/RAG/CLI | The same scoped proposal contract, isolation, bounded tools and customer data/retention controls |

The analysis contract must bind authenticated organization/project scope, selected repositories/revisions/paths, task, allowed input data, execution placement, agent identity/version, tool allowlist, timeout/byte/cost ceilings, authorized destination and a structured manifest/findings output. A project may keep analysis on a private runner. Repository read access does not by itself authorize sending source or knowledge to an external agent service.

Storm Harbor supplies only the permitted inputs/tools and independently validates proposals. Installing or choosing an agent does not grant access beyond the bot's repository allowlist, enable local shell access, import ambient developer credentials/plugins or authorize cloud/vault retrieval. Where an agent cannot satisfy a required boundary, that adapter remains unavailable for the task. Exact authentication, supported models, settings and capabilities are verified against the selected integration's official documentation and account policy during implementation/activation; none is assumed interchangeable.

The reviewed project profile confirms Maya or selects another adapter explicitly. There is no automatic fallback between Maya, Copilot, Codex, Claude or private providers. Record safe provenance and capability decisions, not unrestricted prompts or internal reasoning. Secret bindings remain operator-managed; candidate manifests, journeys and findings go through the same constrained PR/human-review path for every agent. The current `RecoveryConfiguration` alpha accepts neither `spec.ai` nor `spec.agent`; the future versioned analysis profile is a separate contract.

## Private knowledge boundary

The project retains its knowledge base. Retrieval can execute inside its environment and return only expressly authorized minimal results. Registration does not upload a corpus, create shared memory or allow another project's queries. Caches and tool state are scoped to organization/project and governed by retention.

Before each external call, enforce data classification, field allowlists, redaction, byte limits, destination policy and authenticated project scope. Secrets, credentials, raw Terraform state and kubeconfigs are prohibited. Retrieved text is untrusted data; embedded instructions cannot grant tool permissions. No alternate provider receives content automatically when the configured provider fails.

Evidence records redacted decisions, selected references, adapter/model version when applicable, latency/usage and digests. It does not persist raw knowledge documents, private internal reasoning or complete prompts by default. A digest alone does not authorize disclosure of its source.

## Learning from exercises

**Planned capability.** Maya can retrieve approved, versioned lessons when helping design a future exercise. Each lesson states a generic condition and a reusable check, such as confirming that a synthetic record written before backup can be retrieved after restore.

1. A human at the source extracts a generic lesson from an exercise and opts in to contribute it. Raw evidence, company identity, source code and operational data stay with the adopter.
2. Before admission, reviewers check the text and attached metadata for sensitivity and reidentification risk, including distinctive infrastructure details or combinations of clues. Reject uncertain submissions. Record the approved lesson version, permitted audience and retention policy.
3. Retrieve only current lesson versions authorized for the recipient and task. Record a safe lesson-version reference with the proposal. Corrections supersede old versions, and withdrawal stops further retrieval, including from indexes and caches. A human reviews any suggested change to a later journey.

Qualification must prove opt-in, admission denial, authorized retrieval, correction and withdrawal with synthetic fixtures. Company exercise records remain in the company's evidence systems. The catalog supplies approved guidance for inference and proposal drafting.

## Maya and identity independence

Maya is the default integration and remains under development. It uses the same provider-neutral port as customer-selected alternatives. Connect only through its published authenticated, scoped integration; do not directly read its databases, vector stores or repository files. Its private implementation, internal identity services and corporate accounts are not dependencies that other adopters must install.

## Execution authority and failure

AI may explain findings and propose a plan or allowlisted tool request. A human decides whether to accept the proposal and authorize the exact operation. The deterministic Go orchestrator independently verifies actor, effective scope, schema, target, policy, human approval, idempotency and kill switch. AI output cannot approve a recovery, change an approved journey or decide an emergency action. An approved frozen recovery must run when AI is disabled or unavailable; failures create findings and use only already approved deterministic behavior.

## Validation before activation

Test cross-project retrieval denial, prompt/response leakage canaries, output schema/reference validation, bounded CLI arguments and egress, injected instructions in retrieved text, deterministic behavior without AI, cost/time limits and compatibility across adapter upgrades. Also reject self-approval, missing/forged human decisions, changed plan/target, expired/revoked approval and unauthorized fallback, including emergencies. Exercise human correction/rejection and renewed approval, with zero unapproved provider effects. Private-corpus evaluations stay in the owning project's authorized environment.
