# Cyber resilience and exposure to attack

**Design decision · 27 December 2026.** A team should be able to answer three questions about a specific service. What could interrupt it or compromise its data? Which safeguards have actually been verified? What would prevent a safe recovery?

This is a planned exercise capability. The current CLI validates configuration offline. Harbor Lens displays synthetic examples. Neither has measured the security of an operator's environment.

## Choose the assessment boundary

The owner can assess a service, its recovery path or a deployment of Storm Harbor itself. Treat each as a separate subject with its own scope and evidence. A review of checkout cannot establish the security of its deployment pipeline or of the control plane unless each is explicitly included.

For example, a control plane review would check isolation between organizations, least privilege for each App installation, workflow identity, approval expiry and evidence integrity. A service review would include the dependencies that could prevent people from using that service safely.

Run the review independently or as part of an [integrated recovery exercise](SPECS-INTEGRATED-RECOVERY.md). Define the scenario, business impact, authorized inventory, critical dependencies, review time, evidence validity windows and mandatory controls before collecting results. Examples include loss of trust in a backup, misuse of emergency access and an unverified software update.

## Evidence to request

Use existing, approved defensive records. The review does not probe systems, perform attacks or request credentials. A declared policy establishes intent. A dated observation or exercise result shows whether a control worked in the assessed scope.

| Area | Question for the reviewer | Example of sufficient evidence for that check |
| --- | --- | --- |
| Identity and privileges | Can the right people recover the service and can temporary access be withdrawn? | Reviewed MFA, workload identity, privilege and revocation results for the approved role |
| Infrastructure and isolation | Could a failure cross an approved boundary? | Current configuration review and previously verified isolation results for the target |
| Secrets | Would restoring a service also restore obsolete access? | Dated vault policy, rotation and revocation outcomes without any secret values |
| Software supply chain | Is the intended release trusted and affected by a known issue? | Verified artifact provenance, matching software inventory and an authorized applicability review for that release |
| Backups | Is the recovery copy independent, intact and fit to use? | Separate evidence of access isolation, integrity and the latest verified restore |
| Privacy | Does the exercise respect its approved purpose and retention period? | Review of data classification, residency, restricted readers and disposal |
| Incident response | Can people detect, acknowledge and contain the scenario? | Timed exercise observations and confirmation by the incident lead |
| Restored service | Do safeguards still work after recovery? | Fresh verification of data integrity, access restrictions, monitoring and business reconciliation |

## Describe exposure without inventing a probability

For each finding record the affected function, relevant revision, evidence source and date, impact on confidentiality, integrity and availability, known exposure, verified compensating controls, residual concern and uncertainty. Use the organization's approved risk criteria and record their version. Keep critical dependencies visible even when the average coverage is high.

1. **Check applicability.** Match an existing advisory or finding to the approved inventory, deployed revision and use of the component. A confirmed match, a reviewed exclusion and an unresolved match need different treatment.
2. **Separate severity from threat context.** [CVSS](https://www.first.org/cvss/v4.0/user-guide) describes vulnerability severity. [CISA KEV](https://www.cisa.gov/known-exploited-vulnerabilities-catalog) records evidence of exploitation in the wild. [FIRST EPSS](https://www.first.org/epss/faq) estimates the chance of observing exploitation of a published vulnerability in the wild over the next 30 days. None establishes a breach or the probability of compromise for this service.
3. **Judge the business consequence.** Consider whether an affected component is in use, what it can affect and whether a compensating safeguard was verified in this exact scope. A reviewer assigns the residual priority and explains the decision. Missing threat data never clears an exposure.
4. **Report two dimensions.** Show the most consequential confirmed gap and the completeness of evidence separately. A mandatory failure blocks a positive recommendation even if other checks pass. Incomplete evidence must remain visible alongside that failure.

| Result per check | Meaning |
| --- | --- |
| Verified | Current, relevant evidence meets the agreed criterion |
| Failed | Evidence demonstrates a gap. It remains open until an authorized retest verifies the correction |
| Unknown | Evidence is absent, stale, conflicting or insufficient for the current scope |
| Not applicable | A reviewer documented and approved the exclusion and its scope |
| Not assessed | The track or check was outside the selected exercise. It confers no assurance |

Report asset coverage as assets with a current review divided by all in-scope assets. Report control coverage separately as verified plus failed checks divided by all applicable checks, including unknowns. Count exclusions explicitly. An empty or unreliable denominator yields **unknown**. Identify omitted critical dependencies and never convert coverage or a count of findings into a percentage of safety.

### Example of an executive summary

> **Checkout · Critical exposure remains · Evidence incomplete.** Eight of ten assets have a current review. One review expired and one is missing. Two of the eight reviewed assets have unresolved high-priority findings. One affects emergency access to the order service and blocks reopening. The security lead owns access withdrawal and a fresh verification before the next exercise.

The 80% describes review coverage. The critical rating comes from a pre-agreed business rule for an active, unapproved privilege on the order service. **The chance of an attack succeeding remains unknown.** Keep an owner, deadline, correction and retest reference for every open finding, including missing reviews.

## Protect the evidence

Resolve membership and authorization independently of YAML. Limit collection to the approved organization, project, purpose and time window. Use read-only, short-lived federated identity for protected workflows. Stop on revocation or uncertainty. Keep raw reports, private inventories, asset mappings and audit records with the organization. Reauthorize every view and export.

The private DR repository holds its own policies, journeys and logical references. Never copy company source, repository contents, secrets or raw findings into it. Public examples use synthetic data. Maya is optional and proprietary. Only reviewed synthetic examples or independently reviewed generic lessons without identifying details may reach an assistant. Reject company data, code and identifiable derivatives before any model, tool, log or memory. Human approval cannot waive that boundary.

## Guidance and oversight

Use [ISO/IEC 27001](https://www.iso.org/standard/27001) for information security management and [ISO/IEC 27035-2](https://www.iso.org/standard/78974.html) for incident response preparation. [ISO/IEC JTC 1/SC 27](https://www.iso.org/committee/45306.html) is the relevant security standards committee. [NIST SP 800-61 Rev. 3](https://csrc.nist.gov/pubs/sp/800/61/r3/final) connects incident response to risk management.

These references guide the review. The proposed verdicts are Storm Harbor design choices. No result grants certification or establishes regulatory compliance.
