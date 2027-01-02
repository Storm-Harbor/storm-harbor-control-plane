# Exercises, governance and incident recovery

**Product decision, 22 December 2026.** The free, open-source edition ends at isolated disaster recovery exercises. An organization can practise recovery and keep its existing incident response process. Operational recovery assistance and execution belong exclusively to the private commercial offering.

**Exercise scope, 27 December 2026.** The plan includes continuity and DR, a standalone [cyber resilience review](../SPECS-CYBER-RESILIENCE.md) and an [integrated exercise](../SPECS-INTEGRATED-RECOVERY.md). Each mode preserves the same isolation, human approval and evidence boundaries. A simulated recommendation grants no authority to reopen a live service.

The released CLI validates configurations offline. The current simulations and Lens preview use synthetic scenarios. Live discovery, sandbox execution, managed governance, commercial recovery and trials still require implementation and acceptance. See the [control plane checklist](../SPECS-CONTROL-PLANE.md).

## What belongs where

| Need | Free and open source | Private commercial offering |
| --- | --- | --- |
| Prepare | Describe services, dependencies, impact, objectives, policies and exercise journeys in one or several private repositories | Coordinate ownership, risk decisions and priorities across departments |
| Govern | Publish a shared policy baseline in customer Git, pin a reviewed revision and check each exercise locally or in CI | Distribute policy updates, track adoption and drift, manage time-limited exceptions and consolidate authorized evidence |
| Practise | Review a plan, run a tabletop or technical exercise in isolation, verify outcomes and remove only exercise-owned resources | Coordinate a program across teams, suppliers and calendars with independent sign-offs |
| Improve | Export a scoped report, assign gaps, track corrective actions and repeat the exercise | Review trends, overdue actions, supplier performance, management decisions and audit evidence across authorized scopes |
| Respond to a real incident | No incident assistance, operational runbook generation or recovery actions | Assist responders, prepare a retained restore, execute approved recovery, switch live traffic, verify service, roll back and return to normal operations |

The commercial offering separates **managed governance** from **operational recovery**. Buying governance alone must convey no incident authority. A trial is planned. The proposed trial uses synthetic exercises in isolated targets and cannot authorize live operations. Pricing, packaging and trial duration remain open.

### Monthly allowance for managed exercises

The planned managed service includes **1,000 free DR exercise minutes per organization per month**. All departments, projects, journeys and recovery repositories in that organization share the same allowance. Using more minutes in the same month requires a paid plan. The free allowance renews monthly.

The three exercise modes share that allowance. Selecting both tracks in one exercise does not create another pool of minutes.

For example, Marketing uses 600 minutes and Finance uses 350. Webshop can use the remaining 50 minutes for free. Creating another recovery repository adds no minutes. Once the organization reaches 1,000 minutes, it can wait until renewal or choose a paid plan to continue using the managed service.

This allowance does not limit self-hosted open-source exercises, offline CLI validation or local simulations. It is separate from the proposed governance trial. Neither free minutes nor a paid exercise plan grant permission to recover a live environment.

### The boundary is the actual effect

Restoring synthetic orders into a disposable database to verify a checkout flow is an exercise. Restoring customer orders to a retained system during an outage is commercial recovery, even before a traffic switch. A drill that writes to a live endpoint or changes production DNS must be refused by the exercise executor, even if its YAML says `exercise`.

- Verify the real account, resource, network reachability, data policy, traffic destination, lifetime, budget and cleanup ownership before the first effect and after a resume. Reject an unknown or conflicting target.
- Keep production credentials and incident actions out of public executors, plugins, generated callers, images and browser bundles. A mode switch, extension, paid token or renamed workflow cannot turn an exercise binary into the commercial executor.
- Existing formats may describe or validate restore intent. Parsing a declaration grants no authority. The edition boundary defines which capabilities Storm Harbor ships. Existing source and releases retain their licenses.
- Require [verified workload identity](github-execution.md#mandatory-workload-identity), least privilege, tenant isolation, independent human approval and revocation checks in every edition. A subscription, AI suggestion or sponsor relationship cannot replace them. Offline validation needs no account or credential.

## One organization, several recovery repositories

Start with `harbor-disaster-recovery` when teams share readers and ownership. Put each service's journeys under `projects/<project>/journeys/<journey>/`. When audiences differ, use separate private repositories. A directory or review rule cannot isolate readers. With departmental repositories the unsuffixed repository is optional and can hold only common exercise policy.

| Example private repository | What its owners maintain |
| --- | --- |
| `harbor-disaster-recovery` | Common rules, review history and baseline releases |
| `harbor-disaster-recovery-finance` | Settlement and reconciliation exercises |
| `harbor-disaster-recovery-marketing` | Campaign and publication exercises |
| `harbor-disaster-recovery-webshop` | Checkout, inventory and order exercises |
| `harbor-disaster-recovery-platform` | Shared identity, network and infrastructure exercises |

These names are conventions. Register each repository by verified installation, owner and repository IDs. Authorize the project, journey, environment, revision, sources, target, approvers and evidence audience separately. Each caller requires a [native federation policy](github-execution.md#mandatory-workload-identity). Separate private Apps when permissions or repository audiences differ. Never grant organization-wide access because an installation can see many repositories.

A department can strengthen a mandatory baseline. For example, a 24-hour recovery time ceiling allows Finance to require 30 minutes. A 48-hour override fails. An unresolved baseline, incompatible placement rules or an invalid signature blocks the affected run. Record the baseline revision and effective policy digest with the approval. Reapprove material changes. No commercial exception can disable identity, privacy, isolation or human decision controls.

If Webshop depends on Finance, Webshop can request a scoped readiness result from Finance. Finance owns its checks, grants and evidence. A missing result stays unknown. It never gives Webshop access to the Finance repository. Coordinate shared targets through exclusive ownership and bounded leases. Each department can keep working when another department is unavailable, except for steps that require that dependency.

Use the same pinned reusable workflows with small approved callers. The App may propose exercise YAML and sandbox-only Terraform from reviewed templates. Keep copied application code, Terraform state, raw source inventory, secrets, backups and private knowledge out of recovery Git. Store signed evidence separately in customer-controlled storage. [Assisted onboarding](../getting-started/assisted-onboarding.md) remains opt-in. Maya is proprietary and receives no customer code or sensitive information.

## An exercise that measures the business outcome

A synthetic webshop needs at least 80 successful test checkouts per minute, with no duplicate orders. Its owner says that disruption becomes unacceptable after two hours. The exercise targets service recovery within 30 minutes and at most five minutes of lost data.

| Observation | Evaluation |
| --- | --- |
| Exercise starts at 09:00 UTC. The database responds at 09:08. | Record the infrastructure milestone. Checkout is still unavailable. |
| The latest verified consistent record represents 08:53. | The seven-minute data gap misses the five-minute recovery point objective (RPO). |
| At 09:24 the service sustains the required rate and passes reconciliation. | The 24-minute recovery time meets the recovery time objective (RTO). |
| The team confirms safe cleanup. | Record cleanup separately. The exercise still misses its data objective. |

Open a corrective action with an owner, deadline and retest. Keep the failed result and link the later evidence. If the recovery point cannot be verified, report it as unknown. Follow the [worked RTA and RPA example](../SPECS-RECOVERY-METRICS.md#one-run) or run a [guided tabletop](../getting-started/guided-exercise.md). A discussion cannot prove actual recovery capability.

## Continuity practices behind the split

These are product choices informed by the [BCI Good Practice Guidelines, Edition 7.0](https://www.thebci.org/certification-training/good-practice-guidelines.html) and the [NQA ISO 22301:2019 implementation guide](https://www.nqa.com/en-gb/resources/knowledge-hub/A-Guide-to-Implementing-ISO-22301). The NQA guide explains implementation. Consult the [ISO standard](https://www.iso.org/standard/75106.html) for requirements. Exercise results alone cannot establish conformity or certification.

| Practice and reading | Exercise deliverable | Commercial extension |
| --- | --- | --- |
| Scope, accountability and skills. BCI pp. 16–37, NQA pp. 16–23 | Name a service owner, participants, alternates, observers and training objective | Delegate responsibilities across units, review competence and manage policy adoption |
| Business impact and risk. BCI pp. 38–51, NQA pp. 15, 24 | Record impact over time, maximum tolerable disruption, minimum service level, recovery objectives and dependencies | Compare impact across services, identify concentrated risks and approve investment priorities |
| Strategy and response. BCI pp. 52–90, NQA pp. 24–25 | Compare alternate strategies, test single points of failure and rehearse communications with simulated recipients | Coordinate actual incident communications, restore, cutover, rollback and return to service |
| Exercises and learning. BCI pp. 91–105, NQA pp. 9, 25 | Define scenarios, success and stop conditions, observations, debrief and repeat tests after changes | Manage exercise schedules, dependencies, escalation and participation across departments |
| Assurance and improvement. BCI pp. 106–117, NQA pp. 26–27 | Keep versioned findings, root causes, assigned fixes and proof of retest | Consolidate authorized audit evidence, supplier reviews, post-incident findings and management decisions |

## Scale and acceptance

A portfolio of more than 5,000 repositories is a design target. It has not been qualified. Separate the count of repositories from the count of services and journeys. A single service can depend on many repositories.

- Inventory only explicitly selected sources. Use [webhook events and bounded reconciliation](https://docs.github.com/en/rest/using-the-rest-api/best-practices-for-using-the-rest-api), scoped cursors, backoff, per-department quotas and resumable queues. Reauthorize each batch and each source. Do not scan the organization on every change.
- The current discovery request accepts at most 32 sources, including cloud and Kubernetes sources. For 5,001 selected Git sources this implies at least 157 requests. Group by authorization boundary before batching. GitHub's [500-repository limit](https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/generating-an-installation-access-token-for-a-github-app) concerns explicitly listing repositories for one installation token. Never widen access to avoid batching.
- Test 5,001 synthetic repositories across departments with identical aliases and overlapping source references. Replay events, revoke one department mid-batch, exhaust its quota and restart a worker. Verify zero unauthorized reads, duplicate effects or foreign evidence. Record queue delay, API usage, recovery time and completeness. Measure partial and stale results separately.
- Exercise reports remain available per authorized repository. A managed Lens view must apply permissions **before** calculating counts or graphs. Show the eligible service count, tested count, unmet objectives and unknowns for the selected period. A hidden department must contribute no names, counts or inferred results.
