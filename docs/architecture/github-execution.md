# GitHub App and executor architecture

**Accepted design; execution components planned.** GitHub holds reviewed desired state. A customer installs the Storm Harbor GitHub App in its organization and grants access only to selected repositories. [One or several private recovery repositories](editions-and-governance.md#one-organization-several-recovery-repositories) declare intent and reference authorized application and infrastructure repositories. Installation does not copy those repositories into Storm Harbor or expose them publicly.

## Execution flow

1. A reviewed commit, manual request, approved event or bounded schedule identifies the configuration repository and immutable commit.
2. The integration validates the event, installation and repository access. Future webhook handling must verify signatures, deduplicate deliveries and resist replay; event payloads do not establish product authorization.
3. A GitHub Actions workflow runs an immutable Go executor release with minimum job permissions. The integration uses short-lived installation tokens. Only the protected signing service can use and rotate the shared App key.
4. An identity adapter establishes organization/project scope from authenticated installation membership and policy. The executor validates YAML against that independently established context.
5. The run reads authorized provider/backup state, plans, obtains independent approval, requests scoped temporary credentials, executes bounded phases and stores sanitized evidence.

An installation token for reading a repository, a GitHub Actions `GITHUB_TOKEN`, a workflow OIDC identity and a cloud/vault authorization are different credentials and trust decisions. Never use one as implicit proof of the others.

## Mandatory workload identity

**Required design for Stages 04–06. Implementation and live verification are pending.** Each organization installs the same Storm Harbor GitHub App once and selects its repositories. Each authorized recovery repository can contain many projects and journeys. A sibling department needs its own grant even under the same installation. Each request still needs an independent check of the installation, organization, project, repository and approved revision. The repository name alone grants no access.

| Access path | Required proof and limit |
| --- | --- |
| Shared App, the default | The integration service authenticates as the App and issues a [short-lived installation token](https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/generating-an-installation-access-token-for-a-github-app) restricted to the authorized repository IDs and permissions. A job requesting access must first prove its identity to that service with OIDC. No customer registers a second App for this path. |
| Customer-owned private App, optional | A workflow acting as this App must use [native GitHub App federation](https://docs.github.com/en/actions/how-tos/secure-your-work/security-harden-deployments/workload-federation-in-github-apps). Require a matching policy before obtaining an installation token. Disable this path if the exchange is unavailable. |
| Cloud or vault | The job obtains a separate OIDC token for the exact recipient. The provider or a customer-approved broker verifies it and grants only the authorized step's temporary permissions. An installation token cannot authorize cloud access. |

GitHub currently limits native App federation to organization-owned private Apps installed only on the owning account. The feature is in public preview. Its [trust policy](https://docs.github.com/en/apps/creating-github-apps/registering-a-github-app/creating-a-workload-federation-policy-for-a-github-app) matches the **top-level caller**. For example, trust the reviewed dispatch workflow in the customer's recovery repository on one protected branch, with an explicit event and protected environment. Pin the reusable Storm Harbor workflow by full commit SHA. A different caller using that same reusable workflow must be denied.

### One App across organizations

Organizations A and B can install the [same public GitHub App](https://docs.github.com/en/apps/creating-github-apps/registering-a-github-app/making-a-github-app-public-or-private) on selected private repositories. Public visibility applies to App registration. Each installation has its own permissions and repository selection.

Suppose both organizations have a private `harbor-disaster-recovery` repository and a journey called `restore-db`. When A starts its journey, the service must verify A's job identity, resolve the installation from trusted owner and repository IDs, and check current membership, consent and scope. Only then may it request an [installation token](https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/authenticating-as-a-github-app-installation) for A's permitted repositories and operations. A caller-supplied installation ID, shared workflow, matching alias or membership in both organizations cannot select B.

If a drill involves both organizations, require a separately authorized job in each, with its own approval, installation, provider trust and evidence boundary. Never relay tokens, private source or customer data between them. Deny missing or conflicting bindings before issuing a token or reading a repository. Test that removing A's installation stops new access for A while B remains isolated and operational.

### Conditions for a privileged job

1. Grant `id-token: write` only to a dedicated job that needs the exchange. Keep offline checks credential-free. Protect workflow edits with independent review. Pin every action and never run untrusted source, pull request code or generated scripts in the credentialed job. Use isolated, disposable runners for private access.
2. Verify the signed token using trusted issuer keys, exact issuer and audience, validity interval and replay controls. Match immutable repository and owner IDs, approved event, protected ref, environment and caller against customer policy. For [reusable workflows](https://docs.github.com/en/actions/how-tos/secure-your-work/security-harden-deployments/oidc-with-reusable-workflows), verify both the caller (`workflow_ref`) and the pinned implementation (`job_workflow_ref`). Require a trusted broker for provider checks that cannot be enforced directly. Deny access if trust is incomplete. Never fall back to personal tokens, signing keys or credentials already on a runner.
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
