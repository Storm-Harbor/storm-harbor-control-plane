# GitHub App and executor architecture

**Accepted design; execution components planned.** GitHub holds reviewed desired state. A customer installs the Storm Harbor GitHub App in its organization and grants access only to selected repositories. [One or several private recovery repositories](editions-and-governance.md#one-organization-several-recovery-repositories) declare intent and reference authorized application and infrastructure repositories. Installation does not copy those repositories into Storm Harbor or expose them publicly.

## Execution flow

1. A reviewed commit, manual request, approved event or bounded schedule identifies the configuration repository and immutable commit.
2. The integration validates the event, installation and repository access. Future webhook handling must verify signatures, deduplicate deliveries and resist replay; event payloads do not establish product authorization.
3. A GitHub Actions workflow runs an immutable Go executor release with minimum job permissions. A dedicated job authenticates as an App through a matching GitHub workload federation policy. Stop if the policy or exchange is unavailable.
4. An identity adapter establishes organization/project scope from authenticated installation membership and policy. The executor validates YAML against that independently established context.
5. The run reads authorized provider/backup state, plans, obtains independent approval, requests scoped temporary credentials, executes bounded phases and stores sanitized evidence.

An installation token for reading a repository, a GitHub Actions `GITHUB_TOKEN`, a workflow OIDC identity and a cloud/vault authorization are different credentials and trust decisions. Never use one as implicit proof of the others.

## Mandatory workload identity

**Required design for Stages 04–06, updated 2 January 2027.** Every workflow acting as a GitHub App requires native [GitHub App workload federation](https://docs.github.com/en/actions/how-tos/secure-your-work/security-harden-deployments/workload-federation-in-github-apps) and an explicit matching policy. Start with one organization's private read-only App and one [development environment](../getting-started/assisted-onboarding.md#start-with-one-environment). The internal verifier uses signed synthetic inputs. Connecting a real job, refreshing issuer keys and confirming the native policy still require separate qualification.

| Access path | Required proof and limit |
| --- | --- |
| Discovery App | The organization owns and installs a private App with only the required read permissions on selected repositories. Verify its federation policy, current installation, scope and human consent independently. |
| Proposal or execution App | A separate identity and policy must be qualified for each different privilege. The discovery App cannot publish a draft or run an exercise. |
| Shared cross-organization App | Ineligible for this workflow. A service, broker or key cannot substitute for the native App policy. |
| Cloud or vault | The job obtains a separate OIDC token for the exact recipient. The provider or a customer-approved broker verifies it and grants only the authorized step's temporary permissions. An installation token cannot authorize cloud access. |

GitHub currently limits native App federation to organization-owned private Apps installed only on the owning account. The feature is in public preview. Its [trust policy](https://docs.github.com/en/apps/creating-github-apps/registering-a-github-app/creating-a-workload-federation-policy-for-a-github-app) matches the **top-level caller**. For example, trust the reviewed dispatch workflow in the customer's recovery repository on one protected branch, with an explicit event and protected environment. Pin the reusable Storm Harbor workflow by full commit SHA. A different caller using that same reusable workflow must be denied.

The operator supplies **no token or key**. GitHub Actions produces a short-lived OIDC assertion for the GitHub audience. GitHub evaluates the App policy and can issue [temporary installation access](https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/generating-an-installation-access-token-for-a-github-app) for repository APIs. Keep exchange material in memory in the trusted adapter. Never accept a supplied token, use an ambient runner credential, store a private key or fall back to another authentication method. A policy can authorize the full permissions of the App. Limit the installation itself and review **all** its policies for alternate access paths.

### First discovery policy

| Check | Required match |
| --- | --- |
| GitHub policy | One top-level workflow in the private DR repository on one protected branch. Require `workflow_dispatch` and the protected development environment. Restrict changes to the caller and require independent environment approval. |
| Verified job | Trusted GitHub Actions issuer, exact audience for the recipient, valid time window and replay protection. Match immutable owner and repository IDs, caller and pinned reusable workflow identities and revisions. |
| Current enrollment | Same host, App, installation and account as the selected source. Separate caller and source repositories. One authorized project, journey revision, environment and path policy. Verify that the entire App is read-only. |
| Decision | Compare the verified workload with both the original human decision and current policy. Deny missing or changed bindings, including a different environment on the same commit. Recheck before each read. |

GitHub policies trust callers. They do not enforce a particular folder, business purpose or human decision. Apply the narrower restrictions in the collector. Keep development sources separate if the installation would otherwise expose disallowed data.

### One use per approved attempt

The [development verifier](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/91) checks a job requesting permission to start discovery for a single source. The operator supplies no credential. The protected control plane assigns a fresh random challenge to the approved attempt. Only an opaque value goes into the audience. Customer identifiers and source paths stay inside the protected boundary.

1. Verify the signed [GitHub Actions identity](https://docs.github.com/en/actions/reference/security/oidc) against the trusted issuer keys and the exact audience for this discovery attempt. Check the actor, private caller repository, protected branch, event, environment, both workflow revisions, run and attempt. The verification window is at most ten minutes.
2. Record one use in a single database operation. Two workers racing on the same dispatch cannot both proceed. A second assertion for the same dispatch is also refused. A cancelled request, lost response or later denial requires a new approved attempt.
3. Confirm the native App federation policy independently. The assertion for Storm Harbor cannot be used to authenticate to GitHub as the App. The GitHub exchange has its own recipient. Recheck project membership, consent, development enrollment, installation and the selected repository before a decision.

The result is a decision for this attempt only. It cannot grant an exercise, issue a credential or transfer information to an AI service. A real integration still needs the protected enrollment service, trusted job and key sources, current App policy evidence and an isolated read adapter.

### One App across organizations

**Future compatibility case only.** Organizations A and B can install the [same public GitHub App](https://docs.github.com/en/apps/creating-github-apps/registering-a-github-app/making-a-github-app-public-or-private) on selected private repositories. This installation model cannot meet the native workflow federation requirement today. Keep it disabled for privileged jobs until support and isolation are independently proven.

Suppose both organizations have a private `harbor-disaster-recovery` repository and a journey called `restore-db`. For A, resolve the installation from trusted owner and repository IDs and check A's workload, current membership, consent and scope. A caller-supplied installation ID, shared workflow, matching alias or membership in both organizations cannot select B.

If a drill involves both organizations, require a separately authorized job in each, with its own approval, installation, provider trust and evidence boundary. Never relay tokens, private source or customer data between them. Deny missing or conflicting bindings before issuing a token or reading a repository. Test that removing A's installation stops new access for A while B remains isolated and operational.

### Conditions for a privileged job

1. Grant `id-token: write` only to a dedicated job that needs the exchange. Keep offline checks credential-free. Protect workflow edits with independent review. Pin every action and never run untrusted source, pull request code or generated scripts in the credentialed job. Use isolated, disposable runners for private access.
2. Verify signed identity against the policy above. For [reusable workflows](https://docs.github.com/en/actions/how-tos/secure-your-work/security-harden-deployments/oidc-with-reusable-workflows), verify both the caller (`workflow_ref`) and the pinned implementation (`job_workflow_ref`). A trusted broker may enforce separate cloud or vault policy only. Deny access if trust is incomplete.
3. Recheck installation access, membership and consent before each grant. Separate read-only discovery, proposal publication and execution. A workflow trusted as a private App can exercise all its permissions. Use separate private Apps when permissions differ. Never let a discovery job mint a write token.
4. Require a human decision bound to the actor, plan digest, target, actions, limits, policy and expiry before execution. Recheck before each effect. Stop on revocation, expiry or material change until a new decision. AI receives no tokens or signing material and cannot authorize a grant.
5. Test denial for the wrong caller, organization, project, audience or target, reused tokens, expired approval and cancelled jobs. Verify that no unauthorized read or change occurred. Keep sanitized outcomes only. Test the [independent emergency path](external-secrets.md#survive-the-modeled-failure) separately when GitHub is unavailable.

## Runner and hosting choices

| Execution choice | Intended use and boundary |
| --- | --- |
| GitHub-hosted runner | Bounded jobs where customer policy permits code/data/network access from GitHub infrastructure; available OS/architecture must match the executor release |
| Customer self-hosted runner | Private networks, local vaults or restrictions on where sensitive work may execute; isolate trusted jobs and use disposable runners where practical |
| Optional customer-hosted persistent controller | Future continuous reconciliation and operation when GitHub job scheduling is unavailable; not required for the initial bounded workflow model |

Self-hosting is not automatic isolation: separate runner groups/identities, do not execute untrusted pull-request code with privileged access, prevent workspace/credential reuse and reauthorize every operation. Use a compatible published Go binary for each supported OS/architecture; GitHub runner availability alone does not prove an adapter is portable.

The GitHub App integration itself needs an explicitly operated webhook/token service, whether hosted by the project or customer. Using Actions for execution reduces required persistent agents but does not remove App hosting, key management or audit responsibilities. The public Pages website is static documentation/presentation, not that service.

## GitOps and continuity

The model follows GitOps: compare declared intent with actual state and reconcile through deterministic controllers. A workflow performs bounded reconciliation on events/schedules; it is not a continuously running Flux controller. Kubernetes/Flux can be downstream adapters without becoming mandatory for every installation.

GitHub is authoritative for desired state and source revisions. Cloud APIs own observed resources; Terraform's backend owns managed state; backup stores own recovery points; vaults own secret values; the evidence store owns results. [Federated authority](federated-source-of-truth.md) prevents the control plane becoming an unreviewed copy of all those systems.

Freeze and retain signed plans, required artifacts and emergency runbooks outside GitHub and the modeled failure domain. A future emergency local/self-hosted executor must verify provenance, current policy and independent emergency identity before using that bundle. Do not turn GitHub unavailability into a permission bypass.

See [GitHub OIDC](https://docs.github.com/en/actions/concepts/security/openid-connect) for the workload-identity mechanism and [external secrets](external-secrets.md) for its trust constraints.
