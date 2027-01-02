# Assisted onboarding from Git and infrastructure

**Owner-approved direction: 2026-12-14. Implementation is staged, not an available cloud connection or recovery command.** The customer authorizes sources; Storm Harbor correlates reviewed Git declarations with explicitly permitted infrastructure observations; Maya proposes manifests, journeys and tests for a human to review. Customers can choose another conforming AI or disable AI. Maya remains proprietary and closed source.

This extends [Stage 04A and Stage 07](../SPECS-CONTROL-PLANE.md) under [Journey #35](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/35) / [Epic #36](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/36). The first bounded producer is [delivery #39](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/39); no collector, credential exchange or Maya consumer is activated by that contract delivery.

## Customer journey

1. **Choose one environment and its Git sources.** Select the project and journey, then choose the App installation, permitted repositories, immutable revisions and path classes. Terraform, deployment manifests, workflows and runbooks help identify declared services and dependencies. Read permission does not authorize model egress, shell execution or access to every repository.
2. **Approve a discovery session.** Resolve any permitted cloud accounts, regions and Kubernetes namespaces through private bindings for this environment. Inspect read permissions, data classes, destination, runner placement, collection window, byte and resource limits and retention before an authenticated human consents.
3. **Run an isolated temporary collector.** A pinned Go job uses a dedicated read-only identity in an allowed runner or customer environment. It parses selected files as data and queries only admitted provider metadata. It does not execute repository scripts, initialize Terraform providers, apply state, read secret values, download backups or change resources.
4. **Inspect evidence and gaps.** Correlate desired Git state, authoritative managed-state references where permitted, observed resources and backup metadata. Keep source revision, observation time, completeness and provenance. Distinguish declared, observed, inferred and unknown; a failed/denied/partial query never proves a resource absent or healthy.
5. **Discuss a proposal with Maya.** Admit only eligible technical inputs before any Maya model, retrieval, memory or logs. Maya explains dependencies, drafts a journey and asks about missing recovery objectives, target, region, lifetime, budget and policy. Do not invent these decisions or assume a backup can be restored.
6. **Review and version the result.** A human corrects, rejects or accepts the diagram, proposed manifests, steps, success/failure scenarios and unresolved questions. The App renders supported proposals from approved Storm Harbor templates and opens a PR in the private DR repository using a separate proposal identity. Source application repositories remain read-only. Merge and execution remain human decisions with separate scopes.

The outcome is a reviewable starting journey, not a promise of complete automatic discovery. A Git-only onboarding remains useful and labels unobserved infrastructure unknown. Without eligible AI input, local deterministic collection and human/manual authoring remain available; there is no unapproved provider fallback.

## Start with one environment

Take an existing service with a database. Define the journey once, for example `isolated-restore`. Enroll only its development environment. The team can stop there indefinitely. No inventory of the other environments is needed.

| Environment | Initial decision | What changes on enrollment |
| --- | --- | --- |
| Development | Eligible for read-only planning after approval | Pin the approved discovery intent, source revisions, path policy and caller. Propose a disposable sandbox with synthetic data. |
| QA | No discovery or execution | Review its own dependencies, objectives, access and evidence rules before selecting it. |
| Production | No discovery or execution | Require separate review and explicit enrollment. An exercise would need an isolated destination with no production writes or traffic changes. |

These are example names. A trusted registry classifies the environment. The first implementation accepts only an explicitly enrolled development binding. It never infers authority from a folder, label, branch, YAML override or missing value. If only a manifest exists, mark its contents as declared and leave runtime observations unknown.

Each decision binds one project, journey revision and source environment. When creating a new journey, pin the initial reviewed discovery intent before drafting its steps. Keep the exercise destination separate. Reassess identities, state, limits, RTO, RPO, dependencies, evidence access and retention for each environment. Sharing a journey template transfers no grants or approvals. Changing the environment or an approved binding requires a new decision.

The first planned result is a draft PR. For example, propose a preventive check of backup integrity and access isolation, a synthetic database restore, a business check, evidence and cleanup. Ask for missing objectives. The collector keeps the company's files, code, observations and identifiable derivatives inside its protected boundary. Only approved original declarations and logical references belong in the DR repository. Review and execution remain separate.

## How a selected repository is checked

Imagine two projects that both use the alias `app-source`. They can even point to the same commit in two different repositories. Approval for the first project covers only its own repository. The second project needs its own approval.

The internal [GitHub authorization check](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/66) verifies the actor's current project membership and the exact human-approved request. A separate authority must resolve the approved host, App, installation, owner, repository and commit. If the repository changes hands, the installation loses access or the consent window becomes too short, the check denies collection. Each attempt starts with a fresh decision.

The [development policy check](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/89) compares the verified workload's binding against both the human-approved binding and the current policy. A DEV approval cannot authorize QA on the same commit. The [single-use check](../architecture/github-execution.md#one-use-per-approved-attempt) also prevents a second worker from reusing that attempt. These checks use synthetic inputs and a disposable database. Connecting a live GitHub App still requires trusted issuer keys, an authenticated job, current private bindings, native federation, path restrictions and a read-only collector.

## Temporary access and independent identities

Use [GitHub App workload federation with a policy](../architecture/github-execution.md#first-discovery-policy). For this pilot, the organization owns and installs a private read-only App on selected repositories. Its policy trusts a specific caller on a protected branch, the approved event and the protected development environment. Supply no tokens or keys. If the policy cannot be verified, stop. A cloud or vault requires separate recipient-specific OIDC trust and consent.

IAM defines permitted operations/resources. Workload identity authenticates the collector; a supported federation/token exchange supplies temporary credentials. Establish the initial trust and minimal roles through the customer's administrator and reviewed infrastructure owner. Generating bootstrap instructions does not apply them or grant permissions automatically.

| Source | Proposed mechanism | Boundary |
| --- | --- | --- |
| GitHub | App installation token narrowed to selected repositories and read permissions | Tokens expire after one hour; path selection is an additional collector policy, not a GitHub per-path permission |
| GCP | Workload Identity Federation, with direct access or scoped service-account impersonation as supported | Restrict issuer/audience/subject attributes and approved workflow/environment; grant only required read operations |
| AWS | OIDC federation and a narrowly scoped STS role | Restrict trusted identity and repository/workflow context, role actions/resources and session limits |
| Azure | Managed identity or Microsoft Entra workload identity federation | Restrict trusted issuer/subject/audience and scoped resource permissions |
| Kubernetes | Dedicated workload identity and read-only RBAC for selected resources/namespaces | No Secrets, exec, write or cluster-administrator access; metadata/spec fields can still contain sensitive values |
| Other providers | Adapter-qualified native identity, supported temporary broker session or narrowly scoped expiring credential | Never assume every provider supports identical federation, TTL or revocation; keep unavoidable credential material in a customer-controlled vault |

See [GitHub installation tokens](https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/generating-an-installation-access-token-for-a-github-app), [GitHub OIDC](https://docs.github.com/en/actions/concepts/security/openid-connect), [GCP federation](https://docs.cloud.google.com/iam/docs/workload-identity-federation-with-deployment-pipelines), [AWS OIDC roles](https://docs.aws.amazon.com/IAM/latest/UserGuide/id_roles_create_for-idp_oidc.html) and [Entra federation](https://learn.microsoft.com/en-us/entra/workload-id/workload-identity-federation).

Collection, proposal publication and recovery execution use separate identities/capabilities. A read-only session cannot create a target, retrieve vault credentials, run a test against infrastructure or start recovery. The collector does not receive IAM administration or permission to broaden its own access. Run only trusted, pinned collector code with credentials; never combine privileged collection with executing arbitrary PR/repository content or an unrestricted agent shell.

Bound both the consent window and new credential issuance. Check current consent/access before each bounded phase; stop affected work after expiry, cancellation or revocation. Cloud token lifetime follows actual provider capabilities and is distinct from job duration. Removing trust can prevent new sessions without instantly invalidating every already issued credential; document the provider's effective revocation/propagation behavior and expire credentials conservatively. Do not persist tokens in manifests, prompts, logs, caches or artifacts.

## Data admission before Maya

The collector operates inside the customer's controlled boundary. It can encounter private or sensitive metadata while parsing permitted sources; read-only access does not make that metadata safe for AI. Use field allowlists and bounded deterministic parsing, suppress raw SDK/parser diagnostics, and keep sensitive source material and binding maps in authorized customer systems.

**Maya must not accept sensitive data**, including in local models, prompts, attachments, tool results, KB/RAG, memory, logs or derivatives. Human consent cannot waive this admission rule. Classify and validate eligibility before any Maya admission; never send prohibited content to Maya/model tools for sanitization. Unknown eligibility denies admission. Tokenized/pseudonymous aliases alone do not establish anonymization; topology and relationships can remain identifying.

Admit reviewed synthetic inputs and generic, non-sensitive technical facts. An extract from discovery is eligible only after review confirms it is generic and carries no company source, data or identifying details. Keep required authentication/scope metadata on the protected control plane and out of AI context. The company-controlled renderer uses approved private references after human review. Data admission requires a separate eligibility decision for structurally valid input. A future adapter must enforce both platform policy and any stricter provider policy.

The authoritative collection evidence stays in customer-controlled storage under an explicit retention/deletion policy. Keep secrets, raw Terraform state, kubeconfigs, private knowledge, backups and raw provider payloads out of Git and model input. Public examples and tests use synthetic data only.

## Proposed outputs and human decisions

| Output | Required contents |
| --- | --- |
| Inventory and dependency view | Source/revision/time, declared versus observed relationships, inference/unknown markers and completeness |
| Candidate journey | Prerequisites, dependency order, proposed target choices, health/verification gates, bounded cancellation/cleanup and unresolved decisions |
| Candidate manifests | Only fields supported by their released schema; missing inputs remain explicit, non-executable proposals |
| Exercise/test outline | Synthetic success, failure, partial outcome and cancellation cases; expected evidence and assertions |
| Gap report | Evidence references, unknown backup recoverability, missing objectives/bindings/permissions and human confirmation questions |

For example, selected Git plus permitted GCP metadata might identify an application, Kubernetes workloads, a Cloud SQL database and object storage. The proposal can suggest preparing an isolated target through its infrastructure owner, verifying a recovery point, restoring data through compatible adapters, deploying a pinned application and checking service behavior. The customer decides objectives, placement, recovery point, impact and lifecycle; a list of backups alone does not establish integrity or restore compatibility.

AI output is a proposal. A human always decides whether to accept it. Approving discovery, merging the proposal and approving the exact exercise/recovery plan are separate decisions. Execution later binds the authenticated human, immutable plan/target/actions/limits, policy and expiry; material changes or revoked/expired approval require renewed review, including emergencies. Maya cannot approve itself or alter the frozen plan.

The current offline CLI accepts `RecoveryConfiguration` only. It has no import/discover/journey-generation command, and `spec.ai`, `spec.agent` and `spec.journey` are not new accepted fields. Journey outlines and analysis profiles remain separate planned contracts until their producers and consumers are qualified.

## Generated exercise files and reusable workflows

**Planned repository layout.** The private `harbor-disaster-recovery` repository stores reviewed configuration for each project and journey. This synthetic example shows where the App places files when an exercise needs Terraform and a dedicated caller.

```text
harbor-disaster-recovery/
  .github/workflows/exercise-example-service.yml
  projects/example-service/configurations/dev/restore-check.yaml
  projects/example-service/journeys/isolated-restore/
    journey.yaml
    environments/dev.yaml
    terraform/main.tf
    terraform/variables.tf
```

Only the configuration file uses the released `RecoveryConfiguration` contract. The proposed journey and environment files hold reusable steps and logical references respectively. Do not add `spec.environment` or `spec.journey` to the current alpha schema.

- The **control plane** owns the versioned reusable workflows and Go execution code for authorized discovery, planning, approval verification, exercise execution, evidence and cleanup. Application repositories supply deployable artifacts, interfaces and business acceptance criteria. One criterion could check that a synthetic record written before backup can be retrieved after restore.
- The **App** turns a structured proposal and reviewed inputs into YAML and, for supported Terraform exercises, HCL under the journey directory. It renders and validates approved templates with bounded inputs and refers to authorized infrastructure modules at immutable revisions. If a separate caller is needed, the App generates it under `.github/workflows/` and pins the shared workflow to a full commit SHA. A journey with an approved existing target can refer to it directly. [GitHub workflow reuse](https://docs.github.com/en/actions/how-tos/reuse-automations/reuse-workflows)
- The **adopter** reviews the PR and confirms the target, bindings and test criteria. The execution workflow plans against an isolated target and dedicated Terraform state. A human approves the exact plan, target and execution limits before apply. State, sensitive plan contents, credentials and raw evidence stay in the adopter's protected systems. Keep logical references in Git and resolve private values in the authorized execution environment.

The pilot supports offline validation of the released configuration schema. Authenticated discovery, template rendering, generated callers and end-to-end exercises require their own qualification. The [AI architecture](../architecture/ai-providers.md#learning-from-exercises) defines how a separately approved generic lesson can inform later proposals.

### Reusable modules and tests

**Planned capability.** Storm Harbor will maintain a catalog of exercise modules and test suites. An adopter can also approve an existing private module in place. The App will propose pinned references and the minimum inputs for each journey. Reviewers can see which versions, permissions and targets the exercise will use before approving it.

| Reusable component | What the journey supplies | What to verify |
| --- | --- | --- |
| Terraform module for an isolated database | Approved target alias, region, engine version, limits and expiry | A mock plan stays inside the approved scope and cannot attach production state. |
| Restore and verification suite | Backup reference, synthetic record and recovery objectives | The restored service returns the expected record. Measure elapsed time and the age of the recovered data separately. |
| Cleanup checks | Run identity and ownership evidence | Resources created by the run are removed. Pre-existing resources survive cancellation and cleanup. |

For example, two projects can select the same PostgreSQL test suite. A synthetic recovery point eight minutes before the incident meets a 15-minute RPO and misses a five-minute RPO. Each project keeps its own workspace, state, access grants, evidence and human decision. A mock plan proves neither outcome.

The control plane owns the shared test logic and workflows. Application teams define business expectations. Keep private implementations at their source and store only approved references and generated journey configuration in the DR repository. A module or test revision change requires a new plan and human approval. Public exercise components cannot switch live traffic or start operational recovery.

## Incremental delivery and acceptance

1. **Bounded contracts:** scoped collection requests, immutable Git references, limits and provenance/observation/gap records. The initial Go producer validates structure only; it does not authenticate consent, classify content or call a provider.
2. **Trusted collection boundary:** App membership, authoritative consent, private source bindings, pinned jobs and temporary identities. Prove denial before calls for wrong/revoked/expired scope, untrusted workflows and excessive capabilities.
3. **Git + GCP discovery:** deterministic repository parsing and read-only provider metadata with limits, pagination, cancellation, staleness/partial-result handling and durable evidence. Add other providers through separately tested adapters.
4. **Admitted proposal generation:** reviewed projection/admission mapping to Maya or an approved alternative, typed outputs, missing-input questions and constrained private PR publication. Qualify per-task accuracy, human correction/rejection, injection resistance and zero unapproved effects.

Before a pilot, test cross-project denial, credential expiry/revocation, source access removal, mixed/partial evidence, conflicting desired/observed state, byte/resource ceilings, sensitive-data canaries and uncertain classification. Prove canaries never reach the model, RAG, memory, logs or artifacts. Approving a plan never authorizes prohibited data admission. Live integration needs actual sandbox evidence; contract tests are not proof that any cloud or Maya connection works.
