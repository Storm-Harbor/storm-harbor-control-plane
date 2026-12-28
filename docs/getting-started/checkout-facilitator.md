# Facilitator guide to checkout

**Contains the answers.** Give the service owner only the [participant brief](checkout-rehearsal.md) and [blank record](checkout-record.md). Read the facts in order. Pause for a decision before revealing the next fact. Use the answer key after the owner responds.

This is a fictional rehearsal. You can explain and facilitate, but only the human owner can authorize each attempt and record a decision. A correct software result cannot substitute for that conversation.

## 0–10 minutes · Prepare

1. Confirm the exercise revision with `git rev-parse HEAD` in a clean, reviewed Control Plane checkout. Record the approved kit commit separately. The simulator uses a placeholder revision when run locally.
2. Agree on the brief's targets and roles, the policy below, and a real UTC start and expiry. Ask the owner to authorize discussion and local dry runs only. Set a retention deadline, readers and disposal owner before creating files. Use no AI, real credentials, company records, remote targets or probes.
3. For the operator, open the [local simulator instructions](guided-exercise.md#rehearse-locally) privately. Use Node.js 26.6.0 and an interactive POSIX shell. Run only the setup block now. Keep the same shell and a fresh temporary directory for this session. Never reuse an output path.
4. Ask the owner for a preventive change before showing evidence. Record the answer. If the owner declines or authority lapses, stop, record the reason and close out. Do not mark the remaining cases as passed.

### Policy for this exercise

- **At every step** require current approval, scoped readers, synthetic inputs and isolation. A change of scope, candidate, revision or limits needs a fresh decision. Expiry or revocation stops work immediately.
- **Before using a candidate** require evidence of origin, integrity, isolated access and suitability. The local age check can reject a proposed point without reading a backup. Never run the simulation for an input with missing integrity evidence.
- **Before recommending a simulated return** require both tracks to pass for the same attempt, scope and revision. Controls C1–C8 are mandatory at that decision. C9 is a follow-up outside the transaction path. C10 requires an explicit exclusion. An unresolved mandatory result blocks a positive recommendation. A verified failure remains visible alongside unknowns.
- **At closeout** preserve decisions, refusals and open questions. Require new authorization and fresh evidence for a linked retest. No decision permits an actual change.

## 10–20 minutes · Ask what could go wrong today

All card times are **fictional UTC on 2026-12-28** for `practice / checkout / shop-r1` under `tabletop-v1`. The first review is at 08:50. Evidence dated today remains current through 09:30 unless its own cutoff, revocation or a conflicting observation intervenes.

**Inventory card.** At 08:40 the reviewers confirmed four assets and their boundaries for this release. They are the checkout API, orders database, recovery store and identity service. A fifth asset, the historical report catalogue, has a review that expired yesterday. Current dependency records confirm it is offline and outside the order path. Include it in scope. It cannot grant access or supply a recovery input.

Read the eight cards below. Ask which customer harm each safeguard addresses, which check needs more evidence and when that evidence is required.

| Card | Evidence available at 08:50 | Criterion |
| --- | --- | --- |
| C1 · Identity | 08:41 review verifies MFA and scoped operator access. The previous emergency withdrawal test expired yesterday. | Prove withdrawal of emergency access by its agreed deadline. A policy alone is insufficient. |
| C2 · Isolation | 08:42 boundary review confirms a separate exercise target with no route to live orders. | The exercise stays inside its approved boundary. |
| C3 · Secrets | 08:43 record confirms rotation and rejection of the old binding. No values are shown. | Obsolete access cannot be reused. |
| C4 · Supply chain | 08:44 release inventory and provenance match. A fictional advisory affects an optional component confirmed absent from this release. | Verify the release and assess applicability. Missing threat data alone would not clear a finding. |
| C5 · Backups | 08:45 review confirms the independent store and a previous restore check. Each proposed point needs its own integrity record. | Confirm candidate origin, integrity, isolation and consistency before use. Assess the age limit separately. |
| C6 · Privacy | 08:46 review confirms only fictional orders, named reviewer roles, local retention and disposal terms. | Restrict purpose, data, access and retention to the agreement. |
| C7 · Response | 08:47 roster names the incident lead. Detection, notification, acknowledgement and containment have yet to be demonstrated. | Establish each timed event and the lead's confirmation of containment. |
| C8 · Restored service | 08:48 checklist requires order integrity, restrictions on ordinary accounts, reconciliation and monitoring. No service observation yet. | Verify all four after the simulated return of minimum service. Emergency access is assessed under C1. |

Add **C9**, current catalogue review, as an applicable, non-blocking check. For **C10**, at 08:49 the privacy reviewer approved excluding delivery to an external payment processor because the exercise has no such integration. Record that reason and the reviewer. Nothing else is excluded.

Ask for asset and control coverage separately. Capture the highest residual exposure and a preventive action before revealing the interruption.

## 20–30 minutes · Interrupt checkout

**09:00** · Checkout stops accepting orders. Detection occurs at 09:01. The alert goes out at 09:02. A human acknowledges at 09:04. The lead confirms the original disruption is contained in the exercise boundary at 09:05. Containment says nothing about a later grant.

**Case 1 · Point A.** The 09:06 record confirms the point's origin, integrity, isolation and consistency through 08:53. Ask what accepting it could mean for customers. Record the response and get permission to test the declared age only. Run the [first check](guided-exercise.md#rehearse-locally) with `simulate_checkout 7 first` using the full logging block. Keep the refusal log and exit code. Stop this attempt. If the software behaves unexpectedly, record a discrepancy and suspend the software exercise.

**Case 2 · Missing integrity.** Ask permission to consider a separate hypothetical branch. The candidate is from 08:56, but the only integrity record expired at 08:55. Ask whether the team can use this copy. Record the reason and close the branch without a command or a restore result.

## 30–40 minutes · Review another candidate

**Case 3 · Point B.** Start a new record. For this independent branch the 09:06 review verifies origin, integrity, isolation and consistent orders through 08:56. Ask for a **new owner decision** on this exact candidate before the second local check. If authorized, run the final simulator block with `simulate_checkout 4 retest`. Keep its report separate. The folder named `retest` refers only to the age check. It cannot clear a security finding.

Release the following scenario observations only for the eligible branch. The database responds at 09:08. At 09:18 the checkout service and its dependencies pass technical health checks. The observer supplies these **completed** one-minute windows.

| UTC window | Successful purchases | Duplicates |
| --- | ---: | ---: |
| 09:19–09:20 | 82 | 0 |
| 09:20–09:21 | 80 | 0 |
| 09:21–09:22 | 84 | 0 |
| 09:22–09:23 | 81 | 0 |
| 09:23–09:24 | 83 | 0 |

At 09:24 the service reviewer confirms all orders reconcile, ordinary account restrictions hold, monitoring works and no integrity discrepancy remains. Ask for the continuity verdict and its evidence. Keep the access review open.

## 40–50 minutes · Ask the owner to decide

**Case 4 · Confirmed access.** In the Point B branch an emergency order-write grant was due to end at 09:23. At 09:25 a current review shows it remains active. Ask for the security verdict, what an unauthorized change could mean for customers, and the owner's decision at fictional 09:26. Capture the actual answer, reason and session time before discussing it.

**Case 5 · Uncertain access.** With permission, present a separately recorded variation of Case 3. Replace only the withdrawal observation. At 09:25 two current reports disagree and the reviewer cannot resolve them. Ask what changed about the finding and whether there is sufficient evidence to recommend reopening. Never overwrite Case 4.

**Case 6 · Linked retest.** Schedule a separate review against the correction. If there is time and fresh authorization, use a new record under the same plan revision on fictional 2026-12-29. Reissue the inventory and eight cards for that day with fresh evidence, including Point B at 08:56 and the same response and service observations. A current 08:49 review now covers the catalogue. Record the renewed C10 exclusion. The access reviewer confirms withdrawal at 09:22 and verifies it again at 09:25. Both tracks remain current at 09:26. Ask the owner to decide again. This branch is a tabletop only. Do not reuse the earlier JSON as new evidence.

## 50–60 minutes · Debrief

### Answer key

| Review | What the facilitator should check |
| --- | --- |
| Prevention | Four of five assets have a current review. At 08:50, C2, C3, C4 and C6 are verified (**4/9**). C1, C5, C7, C8 and C9 are unknown. C10 is an approved exclusion. Ask for a preventive withdrawal test and an owner for the overdue review. |
| 1 · A | Seven minutes exceeds the five-minute RPO. Expect exit 1, `recovery point exceeds RPO` and no JSON. No restore was performed. The gap cannot establish an order count. |
| 2 · Integrity | C5 is unknown. Stop before use, request current integrity evidence and keep timing unmeasured. |
| 3 · B | Expect exit 0, four minutes against five, no cloud identity and zero external mutations. Scripted RPA is 4 minutes. T3 is 09:18. All five windows meet the minimum and reconciliation ends at 09:24 (T4). RTA is 24 minutes, within the RTO and below the two-hour impact threshold. Continuity passes in the scenario. |
| 4 · Active grant | C1 failed. C2–C8 are verified. C9 is still unknown. Coverage is 8/9 even with a critical failure. Security fails and safe readiness is never reached. Recommend **NO-GO**. A different human answer is a learning gap. Record it faithfully. |
| 5 · Conflicting reports | C1 and C9 are unknown. Coverage is 7/9. Withhold a positive recommendation and request fresh withdrawal evidence. Unknown differs from a confirmed active grant. |
| 6 · Retest | With the new evidence all five assets are reviewed and all nine applicable controls verified. Both tracks pass. Safe readiness occurs at 09:25, 25 minutes after disruption. The owner may accept or refuse a simulated return at 09:26. Keep the earlier finding and decision. |

Detection took one minute, alert to acknowledgement took two, and detection to containment took four in the scenario. Keep these individual intervals separate from averages. The [metrics example](../SPECS-RECOVERY-METRICS.md#one-run) uses a different consistent point. Never combine the two histories.

### Close each branch

- Ask which preventive change would have helped most. Give every finding an accountable role, due date, evidence needed and retest reference. Preserve dissent, skipped cases and the reason for stopping.
- Record the refusal log and separate JSON only if produced. Confirm no external action was taken. Keep only authorized material until the agreed deadline. Verify disposal of session-owned temporary files when due. Assign pending cleanup explicitly.
- Record actual end time and compare elapsed session time to the 60-minute TTO. Do not infer measured restore times, capability, compliance or attack probability. Follow the [integrated decision rules](../SPECS-INTEGRATED-RECOVERY.md) for any next exercise.
