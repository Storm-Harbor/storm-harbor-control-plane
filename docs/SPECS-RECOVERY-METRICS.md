# Recovery metrics and acceptance

**Design decision · 22 December 2026.** A database can respond in eight minutes while checkout is still down. The service owner defines what must work, by when and how much data may be lost. Each exercise records a separate result for each objective.

This is a measurement specification. The offline CLI, simulation JSON and YAML schema remain unchanged. The [guided pilot](getting-started/guided-exercise.md) can test decisions with synthetic observations today. Live measurement, aggregation and automatic remediation tracking remain planned.

## Business limits and targets

Agree these values before starting an exercise. Record the service, owner, scenario, failure boundary, affected users, data sets, critical dependencies and approved revision. Changing a target after the run creates a new assessment and preserves the original verdict.

| Term | Decision before the exercise | Synthetic checkout example |
| --- | --- | --- |
| MTPD · Maximum Tolerable Period of Disruption | When does disruption cause unacceptable business impact? | Two hours from disruption |
| MTD · Maximum Tolerable Downtime | How long can the named business process be unavailable without significant harm? | Record a separate downtime limit only when the owner defines one |
| MBCO · Minimum Business Continuity Objective | What level of service must continue or resume, and how will it be verified? | At least 80 successful checkouts per minute for five consecutive minutes, with no duplicates and successful reconciliation |
| RTO · Recovery Time Objective | By when must the service meet the agreed recovery criteria? | Within 30 minutes from disruption |
| RPO · Recovery Point Objective | How far back can the last consistent recoverable data point be relative to disruption? | At most five minutes for orders |
| TTO · Test Time Objective | How much elapsed time is allocated to the test, including verification and agreed cleanup? | 60 minutes |

Keep the RTO below the applicable impact threshold. An MTD imported from another framework needs an explicit scope and mapping. Do not silently substitute MTD for MTPD, add them, or compare a technical component target with a business process limit. A temporary workaround can satisfy a business objective while full restoration is still pending.

## One run

Use the [evidence timeline](operations/evidence.md#measurement). T0 is the onset of disruption or the recorded synthetic injection. Preserve detection, declaration, authorization, waiting and retry time. T3 is technical health. T4 is the first point at which the full business acceptance window has been demonstrated. Capture the point of data consistency separately from the time at which the restore job finishes.

| Observation | Measurement | Decision |
| --- | --- | --- |
| RTA · Recovery Time Actual | T4 minus T0 for the business service | Pass when RTA ≤ RTO. Report T3 minus T0 separately |
| RPA · Recovery Point Actual | T0 minus the latest verified consistent recovery point at or before T0 | Pass when RPA ≤ RPO for every required data set |
| TTA · Test Time Actual | Test end minus test start, using the TTO boundaries | Pass when TTA ≤ TTO. Declare in advance whether a miss blocks the exercise |
| Minimum service | Throughput, duration, integrity checks and any other required business conditions | All MBCO criteria must hold during the specified interval |
| Impact limit | Compare actual disruption with the approved threshold | Reaching the MTPD is a breach even when a later recovery succeeds |

**Worked example.** The test starts at 08:55 UTC. Disruption starts at 09:00. The verified order history ends at 08:53. The database responds at 09:08. Checkout meets its minimum rate throughout 09:19–09:24 and reconciliation completes at 09:24. Test cleanup finishes at 09:43.

| Check | Result | Verdict |
| --- | --- | --- |
| RTA vs RTO | 24 min ≤ 30 min | Pass |
| RPA vs RPO | 7 min > 5 min | Fail by 2 min |
| TTA vs TTO | 48 min ≤ 60 min | Pass |
| MBCO | Required rate and integrity confirmed for five minutes | Pass |
| MTPD | 24 min < 120 min | Below the impact threshold |

**Overall result for these synthetic facts — FAILED.** Keep the seven-minute gap. Assign an owner and deadline, investigate the missing interval and link a separate retest. A seven-minute exposure does not establish how many orders were lost. Report counts only when reconciliation proves them.

## Demonstrated capability

RTC (Recovery Time Capability) and RPC (Recovery Point Capability) describe what comparable recovery evidence demonstrates. Storm Harbor retains each RTA and RPA as observations and presents capability with its history.

- For each eligible run show the demonstrated recovery time and the verified restored timestamp. For RPC include the age relative to that run's T0. Never average timestamps across runs.
- For a conservative historical view show the worst verified RTA and greatest verified data gap in the selected window, alongside the underlying points, sample size, misses, incomplete runs and last verification date. This is a product reporting choice. A single observation is no guarantee.
- Compare only matching service boundaries, objectives, target classes, recovery strategies and evidence types. Invalidate current applicability after material drift. Failed runs with verified measurements remain visible. Missing measurements prevent an unqualified capability claim.
- Keep tabletop results, mock outputs, technical exercises and actual incidents separate. A mock phase duration or declared snapshot age cannot establish RTC or RPC.

## Operational trends

Define the observation window, inclusion rule, unit, count and exclusions beside each value. The following meanings are fixed for this product.

| Term | Calculation for comparable events |
| --- | --- |
| MTTD · Mean Time to Detect | Mean of detection time minus disruption start |
| MTTA · Mean Time to Acknowledge | Mean of human acknowledgement time minus the corresponding alert notification |
| MTTR · Mean Time to Recover | Mean of business recovery time minus disruption start for recovered events |
| MTBF · Mean Time Between Failures | Total observed operating time divided by the number of qualifying failures of a repairable service |

Report open incidents and unacknowledged alerts separately. Never silently omit them from the population. A zero denominator yields unknown. Keep repair, resolution and response times distinct from MTTR. Do not guess what an external system means by TRA or MTR. Require an explicit definition, unit and time boundaries before mapping either label.

## Evidence and delivery checklist

- [ ] Store UTC timestamps with explicit offsets, source precision, clock uncertainty, event provenance and the approved objective revision. Normalize elapsed durations to integer milliseconds. Compare before rounding for display.
- [ ] Bind each result to authorized service, journey, run, attempt and target. Record measurement method and proof of consistency. Reconcile dependent stores against the same business boundary. A backup filename, restore completion time or newest row alone cannot prove a recovery point.
- [ ] Treat future points, reversed intervals, inaccessible evidence and clock uncertainty crossing a decision boundary as unknown. Do not clamp to zero. A zero RPO requires proven continuity through T0. Missing mandatory evidence blocks a pass. A proven miss remains visible alongside unknowns.
- [ ] Test equality at RTO/RPO/TTO, a one-millisecond miss, a threshold breach, interrupted recovery, overdue service, duplicates, late approval, missing observations, empty populations and a linked retest. A verified continuing outage past its deadline can fail the objective before final RTA is known.
- [ ] Preserve the [exercise result rules](operations/evidence.md#exercise-outcome). Report cleanup and evidence integrity independently. Retain the original failed run after a successful retry.
- [ ] Offer scoped exercise history, gap reports and retests in the open edition. Keep cross-department views and real incident metrics in [separate private services](architecture/editions-and-governance.md). Apply current authorization before computing any counts or averages. Do not send customer records to an AI system. Forecasts must never replace measured evidence or human decisions.

## Terminology references

The [BCI Good Practice Guidelines 7.0](https://www.thebci.org/static/bde7607e-da2d-4654-85e844c23c3f7929/Good-Practice-Guidelines-Edition-7-0.pdf#page=39) and the NQA ISO 22301:2019 implementation guide (pp. 15, 24) inform the business objectives. [NIST defines MTD](https://csrc.nist.gov/glossary/term/maximum_tolerable_downtime). The [BCI/DRJ glossary](https://www.thebci.org/static/uploaded/74837075-9921-4558-9ec35e228bdd04cd.pdf#page=58) describes RPC and RTC. The [PlateSpin Protect guide](https://www.netiq.com/documentation/platespin-protect-11-3/pdfdoc/protect_user/protect_user.pdf#page=28) illustrates test and actual terminology. [Incident metrics](https://www.atlassian.com/incident-management/kpis/common-metrics) vary by organization. These reporting conventions do not imply certification.
