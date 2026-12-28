# Checkout decision record

Use alongside the [participant brief](checkout-rehearsal.md). Copy the blocks into a private, approved exercise record. Keep the template blank in Git. Use only synthetic references here. Store human attribution, approvals and any restricted evidence with the authorized owner. Do not upload completed sheets, logs or reports to the public project.

## Session and authority

Record the **actual** session clock in UTC. Make a separate entry before every candidate, alternate branch and retest. Check that authority is still valid at every decision. A blank entry confers no permission.

```text
Session ID / prior session or attempt:
Organization / project / service / release / target:
Kit commit / exercise plan revision / policy revision:
Owner / facilitator / operator / reviewers / observer (roles):
Combined roles and review limitations:
Purpose / eligible inputs / dependencies / excluded assets:
RTO / RPO / MBCO / MTPD / TTO and overrun rule:
Permitted readers / retention deadline / disposal owner:
Session start UTC / planned expiry UTC:

Attempt ID / branch / candidate / predecessor:
Authorized actions / limits / stop conditions:
Human authorization reference / role / UTC / expiry:
Decision to proceed, decline or stop / rationale:
Current authority rechecked at / change or revocation:
```

## Preventive review

Use one row per asset and one per control. Repeat the review at decision time with new evidence. Classify controls as **verified**, **failed**, **unknown**, **not applicable** with an approved reason, or **not assessed** for an omitted check. Missing, stale, contradictory or mismatched evidence is unknown. An unperformed mandatory check cannot clear a decision.

```text
Assessment ID / attempt / as-of UTC / reviewer:
Proposed prevention before first card / evidence needed:
Asset / dependency / review reference / valid through / current?:
Control / asset / applicable? / mandatory at which step?:
Criterion / source type / evidence ID / revision / time / expiry:
Result / reason / approved exclusion reference if applicable:
Affected function / advisory applicability / known threat evidence:
Confidentiality, integrity and availability impact:
Verified compensating controls / residual concern / uncertainty:
Preventive change / priority / accountable role:

Reviewed assets with current records ____ / scoped assets ____
Verified ____ + failed ____ / all applicable controls ____
Unknown ____ / approved exclusions ____ / not assessed ____
Highest remaining exposure / missing critical dependency:
```

Count each asset and control once per snapshot. Keep unknowns in the applicable denominator. An empty or unreliable denominator yields **unknown**. A complete review can reveal serious failures. Never report coverage as a safety score.

## Attempt and human decision

Keep a separate copy for each branch. Label facts as **scenario**, **simulator**, **human observation** or **technical measurement**. This tabletop produces no technical restore measurements. For a stopped attempt, record the last step and mark later steps unperformed. Never fill missing elapsed times with zero.

```text
Attempt / authorized scope and revision / evidence references:
Input origin, integrity, isolation and suitability / stop reason:
Local check status and output reference, or reason skipped:
Fictional UTC events and sources
  Disruption / latest consistent point / technical health:
  Detection / alert / human acknowledgement / containment:
  Five one-minute counts / duplicates / reconciliation time:
  Minimum service reached / security verified / safe readiness:
Data gap vs RPO / business time vs RTO / MBCO / MTPD:
Detection, acknowledgement and containment intervals:
Continuity verdict / rationale / remaining unknowns:
Security verdict / blockers / remaining unknowns:
Recommendation / dissent / missing evidence:
Owner decision / reason / fictional UTC / actual decision UTC:
Decision reference / any learning gap:
```

## Corrections and closeout

```text
Finding ID / original attempt / effect on customers:
Correction / owner role / due date / evidence required:
Retest ID / new authorization / superseding evidence / outcome:
Local files created / retained evidence / readers / expiry:
Verified cleanup or authorized retention / observer / UTC:
Unresolved cleanup / next owner and deadline:
Actual end UTC / elapsed session time vs TTO / unanswered cases:
Preventive change after debrief / reason:
```

Preserve the original decision. Append a linked retest record only after fresh approval. Scheduling a retest provides no evidence that it passed.
