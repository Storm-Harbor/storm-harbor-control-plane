# Continuity and cyber resilience exercises

**Design decision · 27 December 2026.** A service can meet its recovery targets and still be unsafe to reopen. Storm Harbor will let teams assess continuity and cybersecurity independently or combine them in the same rehearsal. The three modes below are design choices for future exercises. They introduce no new YAML values or CLI commands.

The [60-minute checkout rehearsal](getting-started/checkout-rehearsal.md) puts this design into practice as a human-led tabletop. The [facilitator guide](getting-started/checkout-facilitator.md) separates fictional evidence from the two local simulator checks. Use the [decision record](getting-started/checkout-record.md) to track each attempt.

## Choose a question

| Exercise | Question | Required result |
| --- | --- | --- |
| IT service continuity management (ITSCM) and disaster recovery (DR) | Can people use the service within the agreed time and data-loss limits? | [Recovery objectives and observations](SPECS-RECOVERY-METRICS.md), dependency checks and remaining gaps. Full cyber resilience is unassessed |
| Cyber resilience | How exposed are the service and its recovery path to the selected threat? | [Exposure assessment](SPECS-CYBER-RESILIENCE.md) with evidence quality, control outcomes, business consequences and corrections. No recovery time is inferred |
| Integrated exercise | Where is the service exposed before disruption, and what would allow a safe return? | Preventive findings, independent continuity and security verdicts for the same scope and revision, followed by a recorded human decision |

In every mode, require authorization, isolation, privacy, integrity of inputs and cleanup restricted to exercise-owned resources. Omitting a track never disables these safeguards. An assessment can use a tabletop scenario, a simulation or a verified isolated drill. Record which one supplied each observation. A discussion cannot prove a restore time.

## Run the review

1. **Agree on the decision.** The business owner sets impact limits and minimum service. Operations defines dependencies and recovery checks. Security selects the scenario and mandatory safeguards. The risk or privacy reviewer confirms evidence use, retention and explicit exclusions.
2. **Authorize a bounded exercise.** Bind the human approver to the organization, project, immutable plan, target, actions, limits, policy and expiry. A material change, revocation or expiry requires a fresh human decision, even in emergencies. Automation executes only approved deterministic steps. No assistant may approve a run.
3. **Check the recovery inputs.** Before using a backup, verify its origin, integrity, isolation and suitability for the agreed recovery point. If a mandatory check fails or remains unknown, stop before use. Preserve the reason. Do not assign a successful restore or a zero duration.
4. **Verify the result in isolation.** Operations checks consistent data, dependencies and sustained business service. Security independently checks the restored revision, access, integrity, logging and containment. A healthy endpoint alone satisfies neither track.
5. **Record the decision.** Show each verdict and its evidence alongside the proposed outcome. The service owner records a simulated go or no-go with reasons. There is no live traffic switch, retained restore or permission to operate production.
6. **Close the exercise.** Verify cleanup, assign every gap to an owner with a due date and schedule a separately approved retest. Link the new evidence to the original run without overwriting it.

For a cyber-only review, evaluate existing evidence for steps 3 and 4 when relevant. Leave all unperformed recovery checks explicitly unassessed. For a continuity-only review, apply the baseline safeguards and limit the conclusion to the agreed continuity objectives.

## Worked example · Reopening checkout

This fictional scenario extends the [guided exercise](getting-started/guided-exercise.md) with a security decision. The times are scripted. The current simulation covers the data-loss decision only.

| UTC | Evidence in the exercise | Consequence |
| --- | --- | --- |
| 08:56 | Latest verified consistent order data | Four minutes before disruption |
| 09:00 | Simulated disruption starts (T0) | The recovery clock starts |
| 09:06 | The backup passes provenance and integrity checks | The team can rehearse the isolated restore |
| 09:19–09:24 | At least 80 successful checkouts per minute for five consecutive minutes, no duplicates, reconciliation complete (T4) | Minimum service passes. RTA is 24 minutes against a 30-minute RTO. RPA is four minutes against a five-minute RPO |
| 09:25 | The security reviewer confirms that emergency access remains active past its agreed expiry | Mandatory access control fails. Reopening would leave unauthorized access to orders |
| 09:26 | The owner reviews both verdicts | **Continuity passed · Security failed · Human decision NO-GO** |

The security lead owns the correction before the next drill. A retest needs current evidence of revoked access and a new authorization. The original decision remains in the history. If the reviewer had no current evidence of withdrawal, the result would be **unknown** and would still block reopening.

## Decide and measure

| Evidence for the integrated exercise | Allowed conclusion |
| --- | --- |
| Any mandatory check failed | Record a no-go and the blocking finding. Preserve other unknowns |
| No known failure, but a mandatory result is missing, stale or conflicting | Withhold a positive recommendation and request fresh evidence |
| Both tracks passed for the same revision and approval remains valid | The owner may accept or decline the simulated return to service. A pass never opens traffic automatically |

Keep T0, technical health, minimum business service, security verification and the human decision as separate events. Measure time to verified safe readiness from T0 until **both** minimum service and mandatory security checks have passed and remain valid together. Record decision time separately. In this example safe readiness is **not reached**, even though RTA is 24 minutes.

For one run, record time from disruption to detection, alert to human acknowledgement and detection to verified containment when observed. Use MTTD, MTTA and MTTC only for means over comparable events with stated denominators. Keep MTTR for business recovery using the [existing definitions](SPECS-RECOVERY-METRICS.md#operational-trends). Report unresolved cases separately. An absent observation never becomes zero.

## Oversight and scope

A cross-functional review group can bring together the service owner, continuity lead, security lead, operations and risk or privacy representatives. It reviews unresolved critical gaps, exceptions and retest evidence. Record dissent and the accountable decision maker. A committee review cannot grant production authority.

All three modes stay within the [exercise boundary](architecture/editions-and-governance.md). The open-source console is Harbor Lens. A public preview may show synthetic scenarios only. Organization-wide managed governance, incident assistance and operational recovery belong to separate private commercial implementations.

## Reference points

- [ISO/TC 292](https://www.iso.org/committee/5259148.html) covers security and resilience. [ISO 22301](https://www.iso.org/standard/22301) informs business continuity management and [ISO 22398](https://committee.iso.org/sites/tc292/home/projects/published/ongoing-1/iso-22398-at-a-glance.html) informs exercise planning and evaluation.
- [ISO/IEC 27031:2025](https://www.iso.org/standard/27031) connects ICT readiness to business continuity. The [cyber resilience design](SPECS-CYBER-RESILIENCE.md#guidance-and-oversight) covers incident response and security management.
- [NIST CSF 2.0](https://nvlpubs.nist.gov/nistpubs/CSWP/NIST.CSWP.29.pdf#page=28) distinguishes checking backups and restoration assets before use (RC.RP-03) from checking restored assets and service status (RC.RP-05). Keep separate evidence for these two decisions.

These mappings guide exercise design. Storm Harbor defines the modes, timing conventions and decision rules above.
