# RTO, RPO, and evidence

This is the target evidence design; the current offline alpha does not execute recovery or produce live evidence bundles. The optional [repository dashboard](../getting-started/recovery-dashboard.md) will publish approved historical summaries and diagrams from these records while complete evidence stays in the customer's independent store.

## Measurement

Use the [recovery metrics specification](../SPECS-RECOVERY-METRICS.md). Record the disruption onset separately from detection and declaration. Mark T0 as synthetic for an exercise. An uncertain start must never be replaced with a later declaration to shorten elapsed time.

```joint
flowchart LR
  I[Disruption starts<br/>T0]
  S[Recovery starts<br/>T1]
  D[Dependencies restored<br/>T2]
  H[Service health gate passes<br/>T3]
  B[Business validation passes<br/>T4]

  I --> S --> D --> H --> B

  classDef event fill:#f4f4f4,stroke:#c0000d,color:#1d1d1b,stroke-width:2px;
  classDef technical fill:#fbe6e8,stroke:#e30613,color:#1d1d1b,stroke-width:2px;
  classDef business fill:#f7d7da,stroke:#e30613,color:#1d1d1b,stroke-width:2px;
  class I,S event;
  class D,H technical;
  class B business;
```

- Technical health takes `T3 - T0`. Execution through the technical gate takes `T3 - T1`.
- Business RTA is `T4 - T0`. Compare it with RTO after demonstrating MBCO for the required interval.
- RPA is T0 minus the last verified consistent point at or before T0. Compare it with RPO.
- Compare total exercise time (TTA) with its separate budget (TTO). Include cleanup when agreed.

Approval or diagnostic pauses must not disappear from the metric. Record intervals separately and present both total time and a breakdown.

## Evidence bundle

Each run produces a manifest and phase documents:

```text
evidence/<run-id>/
├── manifest.json
├── effective-plan.redacted.json
├── policy-decisions.json
├── inventory-snapshot.json
├── phases/
│   ├── foundation.json
│   ├── database.json
│   └── kubernetes.json
├── validations/
│   ├── service-health.json
│   └── data-integrity.json
└── signatures/
    └── manifest.sig
```

The manifest records the schema version, tenant, run, mode, scenario, source revisions, execution-plan digest, timestamps, objectives, actuals, result, artifact digests, and executor version. Secret values and personal data are redacted before persistence.

## Integrity and retention

1. normalize documents with deterministic serialization;
2. calculate the SHA-256 digest of each artifact;
3. build the manifest with those digests;
4. sign the manifest with a KMS key outside the target;
5. write it to a versioned bucket with retention;
6. validate signature and completeness when querying or auditing.

Logs help diagnosis, but are not sufficient evidence on their own. Evidence must link the input, policy decision, actor/identity, action, target, timestamps, and outcome.

## Exercise outcome

| Status | Condition |
| --- | --- |
| `PASSED` | health/business gates pass, RTO/RPO are met, and the bundle is intact |
| `PASSED_WITH_FINDINGS` | service recovered within objectives, with nonblocking gaps |
| `FAILED` | recovery or validation fails, or an objective is exceeded |
| `ABORTED` | kill switch, cancellation, or revoked approval |
| `INCONCLUSIVE` | evidence or a critical source is unavailable; never equivalent to success |
